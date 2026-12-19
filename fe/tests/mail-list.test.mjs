/* eslint-env node, browser */
import assert from 'node:assert/strict'
import { existsSync } from 'node:fs'
import { test } from 'node:test'
import { fileURLToPath } from 'node:url'
import vue from '@vitejs/plugin-vue'
import puppeteer from 'puppeteer-core'
import { createServer } from 'vite'

test('search resets pagination and mailbox actions keep the current search and page', async (t) => {
  const executablePath =
    process.env.CHROME_BIN ||
    [
      '/usr/bin/google-chrome',
      '/usr/bin/chromium',
      '/usr/bin/chromium-browser',
      '/Applications/Google Chrome.app/Contents/MacOS/Google Chrome',
    ].find(existsSync)
  assert.ok(executablePath, 'Install Chrome/Chromium or set CHROME_BIN to its executable')
  const server = await createServer({
    root: fileURLToPath(new URL('../', import.meta.url)),
    configFile: false,
    plugins: [vue()],
    resolve: { alias: { '@': fileURLToPath(new URL('../src', import.meta.url)) } },
    cacheDir: 'node_modules/.vite-mail-list',
    optimizeDeps: { entries: ['index.html'] },
    server: { host: '127.0.0.1', port: 0 },
    logLevel: 'error',
  })
  t.after(() => server.close())
  await server.listen()
  const origin = `http://127.0.0.1:${server.httpServer.address().port}`
  const browser = await puppeteer.launch({
    executablePath,
    headless: true,
    args: process.getuid?.() === 0 ? ['--no-sandbox'] : [],
  })
  t.after(() => browser.close())
  const page = await browser.newPage()
  const browserErrors = []
  page.on('pageerror', (e) => browserErrors.push(e.message))
  await page.setViewport({ width: 1440, height: 900 })

  let read = false
  let pages = 2
  let lastTag, starred, detailRequest
  await page.setRequestInterception(true)
  page.on('request', (req) => {
    const url = new URL(req.url())
    if (url.origin !== origin) return req.abort()
    if (!url.pathname.startsWith('/api/')) return req.continue()
    let data = []
    if (url.pathname === '/api/user/info') data = { account: 'lin', domains: ['example.test'] }
    if (url.pathname === '/api/email/read') read = true
    if (url.pathname === '/api/email/del') pages = 1
    if (url.pathname === '/api/email/detail') {
      detailRequest = JSON.parse(req.postData())
      data = {
        id: detailRequest.id,
        subject: 'Preview',
        from_address: 'team@example.test',
        text: 'Body',
      }
    }
    if (url.pathname === '/api/email/star') starred = JSON.parse(req.postData())
    if (url.pathname === '/api/email/list') {
      lastTag = JSON.parse(JSON.parse(req.postData()).tag)
      const { keyword = '', current_page = 1 } = JSON.parse(req.postData())
      const row = {
        id: current_page,
        title: `${keyword || 'All'} ${current_page}`,
        is_read: read,
        sender: { Name: 'Team' },
        error: '',
      }
      data = { total_page: pages, list: current_page > pages ? [] : [row] }
    }
    return req.respond({ contentType: 'application/json', body: JSON.stringify({ errorNo: 0, data }) })
  })

  async function expectPage(title, number) {
    await page.waitForFunction(
      (text, n) =>
        document.querySelector('.mail-subject')?.innerText.trim() === text &&
        document.querySelector('.el-pager .is-active')?.innerText.trim() === String(n),
      {},
      title,
      number,
    )
  }
  await page.goto(origin + '/#/list')
  await expectPage('All 1', 1)
  await page.click('.el-pagination .btn-next')
  await expectPage('All 2', 2)
  await page.type('.search input', 'Invoice')
  await page.keyboard.press('Enter')
  await expectPage('Invoice 1', 1)
  await page.click('.el-pagination .btn-next')
  await expectPage('Invoice 2', 2)

  await page.click('.bulk-toggle')
  await page.click('.row .open-mail')
  await page.click('.bulk-read')
  await page.waitForSelector('.row:not(.unread)')
  await expectPage('Invoice 2', 2)
  await page.click('.bulk-toggle')
  await page.click('.row .open-mail')
  await page.click('.bulk-delete')
  await page.waitForSelector('.undo-bar')
  await page.waitForFunction(
    () => document.querySelector('.mail-subject')?.innerText.trim() === 'Invoice 1',
  )
  pages = 2
  await page.focus('.search input')
  await page.keyboard.press('Escape')
  await expectPage('All 1', 1)
  await page.waitForSelector('.heading .ib')
  assert.equal(detailRequest.preview, true)
  await page.click('.heading .ib')
  await page.waitForSelector('.row .lit')
  assert.deepEqual(starred, { ids: [1], starred: true })
  await page.click('.filters button:nth-child(3)')
  await page.waitForSelector('.rows[aria-busy="false"]')
  assert.equal(lastTag.has_attachments, true)
  await page.emulateMediaFeatures([{ name: 'prefers-color-scheme', value: 'dark' }])
  await page.waitForSelector('html.dark')
  await page.setViewport({ width: 390, height: 844 })
  await page.waitForSelector('.reader', { hidden: true })
  await page.click('.row .open-mail')
  await page.waitForSelector('.letter', { visible: true })
  assert.equal(detailRequest.preview, false)
  assert.equal(await page.$eval('.sender-meta b', (el) => el.textContent), 'team@example.test')
  assert.equal(await page.$('.sender img, .row img'), null)
  await page.click('.back')
  await page.waitForSelector('.messages', { visible: true })

  // A folder change can leave the URL at /list. The brand must also reset the list state.
  await page.click('.drawer-btn')
  await page.click('.rail .folder:nth-of-type(4)')
  await page.waitForSelector('.rows[aria-busy="false"]')
  assert.equal(lastTag.type, 1)
  await page.click('.drawer-btn')
  await page.click('.rail .brand img')
  await page.waitForSelector('.rail', { hidden: true })
  await page.waitForSelector('.rows[aria-busy="false"]')
  assert.deepEqual(lastTag, { type: 0, status: -1, group_id: 0 })

  await page.setViewport({ width: 1440, height: 900 })
  await page.click('.filters button:nth-child(2)')
  await page.click('.filters .ib')
  await page.type('.search input', 'Test')
  await page.keyboard.press('Enter')
  await expectPage('Test 1', 1)
  await page.click('.el-pagination .btn-next')
  await expectPage('Test 2', 2)
  await page.click('.row .open-mail')
  await page.waitForFunction(() => location.hash === '#/detail/2')
  await page.click('.settings-btn')
  await page.waitForSelector('.settings-nav a.brand', { visible: true })
  await page.focus('.settings-nav .brand')
  await page.keyboard.press('Enter')
  await page.waitForFunction(() => location.hash === '#/list' && !document.querySelector('.settings-drawer'))
  await expectPage('All 1', 1)
  assert.equal(await page.$eval('.search input', (input) => input.value), '')
  assert.deepEqual(lastTag, { type: 0, status: -1, group_id: 0 })
  await page.click('.bulk-toggle')
  await page.click('.row .open-mail')
  await page.click('.rail a.brand')
  await page.waitForSelector('.box-check', { hidden: true })
  assert.deepEqual(browserErrors, [])
})
