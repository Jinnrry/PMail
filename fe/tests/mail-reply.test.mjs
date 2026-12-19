/* eslint-env node, browser */
import assert from 'node:assert/strict'
import {existsSync} from 'node:fs'
import {after, before, test} from 'node:test'
import {fileURLToPath} from 'node:url'
import vue from '@vitejs/plugin-vue'
import AutoImport from 'unplugin-auto-import/vite'
import Components from 'unplugin-vue-components/vite'
import {ElementPlusResolver} from 'unplugin-vue-components/resolvers'
import puppeteer from 'puppeteer-core'
import {createServer} from 'vite'

let server
let browser
let origin

function findChromeExecutable() {
  return process.env.CHROME_BIN || [
    '/usr/bin/google-chrome',
    '/usr/bin/chromium',
    '/usr/bin/chromium-browser',
    '/Applications/Google Chrome.app/Contents/MacOS/Google Chrome',
    'C:/Program Files/Google/Chrome/Application/chrome.exe',
    'C:/Program Files (x86)/Google/Chrome/Application/chrome.exe',
    'C:/Program Files (x86)/Microsoft/Edge/Application/msedge.exe',
  ].find(existsSync)
}

before(async () => {
  const executablePath = findChromeExecutable()
  assert.ok(executablePath, 'Install Chrome/Chromium or set CHROME_BIN to its executable')

  server = await createServer({
    root: fileURLToPath(new URL('../', import.meta.url)),
    configFile: false,
    plugins: [
      vue(),
      AutoImport({resolvers: [ElementPlusResolver()], dts: false}),
      Components({resolvers: [ElementPlusResolver()], dts: false}),
    ],
    resolve: {alias: {'@': fileURLToPath(new URL('../src', import.meta.url))}},
    cacheDir: 'node_modules/.vite-mail-reply',
    optimizeDeps: {entries: ['index.html']},
    server: {host: '127.0.0.1', port: 0},
    logLevel: 'error',
  })
  await server.listen()
  origin = `http://127.0.0.1:${server.httpServer.address().port}`

  browser = await puppeteer.launch({
    executablePath,
    headless: true,
    args: process.getuid?.() === 0 ? ['--no-sandbox'] : [],
  })
})

after(async () => {
  await browser?.close()
  await server?.close()
})

async function setupMockPage(t, detailsById) {
  const page = await browser.newPage()
  t.after(() => page.close())
  await page.setViewport({width: 1440, height: 900})

  const sentPayloads = []
  await page.setRequestInterception(true)
  page.on('request', req => {
    const url = new URL(req.url())
    if (url.origin !== origin) return req.abort()
    if (!url.pathname.startsWith('/api/')) return req.continue()

    const body = req.postData() ? JSON.parse(req.postData()) : {}
    let data = []
    if (url.pathname === '/api/user/info') {
      data = {account: 'admin', name: 'Admin', is_admin: true, domains: ['example.com']}
    } else if (url.pathname === '/api/group') {
      data = [{label: 'Inbox', tag: '{"type":0,"status":-1,"group_id":0}'}]
    } else if (url.pathname === '/api/group/list') {
      data = []
    } else if (url.pathname === '/api/email/list') {
      data = {total_page: 1, list: []}
    } else if (url.pathname === '/api/email/detail') {
      data = detailsById[body.id] || null
    } else if (url.pathname === '/api/email/send') {
      sentPayloads.push(body)
      data = 'Success!'
    }

    return req.respond({
      contentType: 'application/json',
      body: JSON.stringify({errorNo: 0, errorMsg: '', data}),
    })
  })

  return {page, sentPayloads}
}

test('admin reply-all to multi-recipient email uses own sender, keeps other recipient in cc, and submits reply headers', async t => {
  const {page, sentPayloads} = await setupMockPage(t, {
    101: {
      id: 101,
      type: 0,
      subject: 'Project Update',
      from_name: 'Alice',
      from_address: 'alice@test.com',
      to: JSON.stringify([
        {Name: 'User', EmailAddress: 'user@example.com'},
        {Name: 'Admin', EmailAddress: 'admin@example.com'},
      ]),
      cc: '[]',
      bcc: '[]',
      reply_to: '[]',
      send_date: '2026-12-12 10:00:00',
      msg_id: 'msg-101@test.com',
      in_reply_to: '<parent@test.com>',
      references: '<root@test.com> <parent@test.com>',
      text: '',
      html: '<script>window.__xss = true</script><p>Original message body</p>',
      attachments: [],
    },
  })

  await page.goto(`${origin}/#/detail/101`)
  await page.waitForSelector('.action-buttons .reply-btn')

  const replyButtons = await page.$$('.action-buttons .reply-btn')
  assert.equal(replyButtons.length, 2, 'Expected both Reply and Reply All buttons')

  await replyButtons[1].click()
  await page.waitForFunction(() => location.hash.includes('/editer?replyId=101&mode=replyAll'))
  await page.waitForFunction(() => {
    const sender = document.querySelector('.sender-email')?.textContent?.trim()
    const quote = document.querySelector('.w-e-text-container blockquote')?.textContent || ''
    return sender === '<admin@example.com>' && quote.includes('Original message body')
  })

  const state = await page.evaluate(() => {
    const rows = Array.from(document.querySelectorAll('.compose-row'))
    const tagTexts = rowIdx => Array.from(rows[rowIdx]?.querySelectorAll('.el-select__tags-text') || [])
      .map(el => el.textContent.trim())
    const subjectInput = document.querySelector('.subject-row input')?.value || ''
    const senderEmail = document.querySelector('.sender-email')?.textContent?.trim() || ''
    const quoteText = document.querySelector('.w-e-text-container blockquote')?.textContent || ''
    return {senderEmail, toTags: tagTexts(1), ccTags: tagTexts(2), subjectInput, quoteText, xss: window.__xss}
  })

  assert.equal(state.senderEmail, '<admin@example.com>')
  assert.deepEqual(state.toTags, ['alice@test.com'])
  assert.deepEqual(state.ccTags, ['user@example.com'])
  assert.equal(state.subjectInput, 'Re: Project Update')
  assert.match(state.quoteText, /Original message body/)
  assert.equal(state.xss, undefined)

  await page.click('.w-e-text-container [contenteditable="true"]')
  await page.keyboard.type('Confirmed, thanks!')
  await page.click('.send-btn')
  await page.waitForFunction(() => location.hash.includes('/list'))

  assert.equal(sentPayloads.length, 1)
  assert.equal(sentPayloads[0].from.email, 'admin@example.com')
  assert.deepEqual(sentPayloads[0].to, [{name: '', email: 'alice@test.com'}])
  assert.deepEqual(sentPayloads[0].cc, [{name: '', email: 'user@example.com'}])
  assert.equal(sentPayloads[0].subject, 'Re: Project Update')
  assert.equal(sentPayloads[0].in_reply_to, 'msg-101@test.com')
  assert.deepEqual(sentPayloads[0].references, ['root@test.com', 'parent@test.com', 'msg-101@test.com'])
  assert.match(sentPayloads[0].text, /Confirmed, thanks!/)
  assert.match(sentPayloads[0].text, /Original message body/)
})

test('admin replying to sent email keeps own sender and resets draft on direct compose navigation', async t => {
  const {page, sentPayloads} = await setupMockPage(t, {
    102: {
      id: 102,
      type: 1,
      subject: 'Re: Followup',
      from_name: 'Admin',
      from_address: 'admin@example.com',
      to: JSON.stringify([{Name: 'User', EmailAddress: 'user@example.com'}]),
      cc: '[]',
      bcc: '[]',
      reply_to: '[]',
      send_date: '2026-12-12 11:00:00',
      msg_id: 'msg-102@example.com',
      text: 'First message',
      html: '',
      attachments: [],
    },
  })

  await page.goto(`${origin}/#/detail/102`)
  await page.waitForSelector('.action-buttons .reply-btn')

  const replyButtons = await page.$$('.action-buttons .reply-btn')
  assert.equal(replyButtons.length, 1, 'Expected only Reply button for single-recipient sent mail')

  await replyButtons[0].click()
  await page.waitForFunction(() => location.hash.includes('/editer?replyId=102&mode=reply'))
  await page.waitForFunction(() => {
    const sender = document.querySelector('.sender-email')?.textContent?.trim()
    const quote = document.querySelector('.w-e-text-container blockquote')?.textContent || ''
    return sender === '<admin@example.com>' && quote.includes('First message')
  })

  await page.evaluate(() => { location.hash = '#/editer' })
  await page.waitForFunction(() => {
    const subject = document.querySelector('.subject-row input')?.value ?? 'non-empty'
    const quote = document.querySelector('.w-e-text-container blockquote')
    const toTags = document.querySelectorAll('.compose-row .el-select__tags-text').length
    return subject === '' && quote === null && toTags === 0
  })

  await page.evaluate(() => { location.hash = '#/editer?replyId=102&mode=reply' })
  await page.waitForFunction(() =>
    document.querySelector('.w-e-text-container blockquote')?.textContent?.includes('First message')
  )
  await page.click('.send-btn')
  await page.waitForFunction(() => location.hash.includes('/list'))

  assert.equal(sentPayloads.length, 1)
  assert.equal(sentPayloads[0].from.email, 'admin@example.com')
  assert.deepEqual(sentPayloads[0].to, [{name: '', email: 'user@example.com'}])
  assert.equal(sentPayloads[0].subject, 'Re: Followup')
  assert.equal(sentPayloads[0].in_reply_to, 'msg-102@example.com')
})
