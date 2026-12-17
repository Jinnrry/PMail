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
    cacheDir: 'node_modules/.vite-multi-domain',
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

test('domain-scoped login scopes composer sender and domains without duplicating @domain', async t => {
  const page = await browser.newPage()
  t.after(() => page.close())
  await page.setViewport({width: 1440, height: 900})

  let loggedIn = false
  const loginPayloads = []
  const sentPayloads = []

  await page.setRequestInterception(true)
  page.on('request', req => {
    const url = new URL(req.url())
    if (url.origin !== origin) return req.abort()
    if (!url.pathname.startsWith('/api/')) return req.continue()

    const body = req.postData() ? JSON.parse(req.postData()) : {}

    if (url.pathname === '/api/user/info') {
      if (!loggedIn) {
        return req.respond({
          contentType: 'application/json',
          body: JSON.stringify({errorNo: 403, errorMsg: 'login required', data: ''}),
        })
      }
      return req.respond({
        contentType: 'application/json',
        body: JSON.stringify({
          errorNo: 0,
          errorMsg: '',
          data: {
            account: 'admin@pansoo.net',
            name: 'Pansoo Admin',
            is_admin: true,
            domains: ['pansoo.net'],
          },
        }),
      })
    }

    if (url.pathname === '/api/login') {
      loginPayloads.push(body)
      loggedIn = true
      return req.respond({
        contentType: 'application/json',
        body: JSON.stringify({
          errorNo: 0,
          errorMsg: '',
          data: {
            account: 'admin@pansoo.net',
            name: 'Pansoo Admin',
            is_admin: true,
            domains: ['pansoo.net'],
          },
        }),
      })
    }

    let data = []
    if (url.pathname === '/api/group') {
      data = [{label: 'Inbox', tag: '{"type":0,"status":-1,"group_id":0}'}]
    } else if (url.pathname === '/api/group/list') {
      data = []
    } else if (url.pathname === '/api/email/list') {
      data = {
        total_page: 1,
        list: [{id: 1, title: 'Pansoo Only Mail', is_read: 0, sender: {Name: 'Alice'}, error: ''}],
      }
    } else if (url.pathname === '/api/email/send') {
      sentPayloads.push(body)
      data = 'Success!'
    }

    return req.respond({
      contentType: 'application/json',
      body: JSON.stringify({errorNo: 0, errorMsg: '', data}),
    })
  })

  await page.goto(origin + '/#/login')
  await page.waitForSelector('.login-btn', {visible: true})

  const loginInputs = await page.$$('.auth-form input')
  assert.equal(loginInputs.length, 2)
  await loginInputs[0].type('admin@pansoo.net')
  await loginInputs[1].type('secret-pass')
  await page.click('.login-btn')

  await page.waitForSelector('.compose-btn', {visible: true})
  assert.equal(loginPayloads.length, 1)
  assert.equal(loginPayloads[0].account, 'admin@pansoo.net')

  const visibleTitle = await page.$eval('.mail-subject', el => el.innerText.trim())
  assert.equal(visibleTitle, 'Pansoo Only Mail')

  await page.click('.compose-btn')
  await page.waitForSelector('.sender-email', {visible: true})
  await page.waitForFunction(() => {
    const el = document.querySelector('.sender-email')
    return el && el.textContent.includes('admin@pansoo.net')
  })

  const senderEmailText = await page.$eval('.sender-email', el => el.textContent.trim())
  assert.equal(senderEmailText, '<admin@pansoo.net>')

  await page.click('.sender-selector')
  await page.waitForSelector('.sender-edit-card', {visible: true})
  const prefixValue = await page.$eval('.sender-edit-card input', el => el.value)
  assert.equal(prefixValue, 'admin')

  // Open domain dropdown and ensure only pansoo.net is listed (never mail.echocode.pro)
  await page.click('.sender-edit-card .el-select')
  await page.waitForSelector('.el-select-dropdown__item', {visible: true})
  const domainOptions = await page.$$eval('.el-select-dropdown__item', els =>
    els.map(e => e.textContent.trim()).filter(Boolean)
  )
  assert.deepEqual(domainOptions, ['pansoo.net'])

  // Close popover & fill recipient, subject, and send
  await page.click('.composer-title')
  await page.waitForSelector('.sender-edit-card', {hidden: true})
  await page.click('.compose-row:nth-of-type(2) .el-select')
  const recipientInput = await page.waitForSelector('.compose-row:nth-of-type(2) .el-select__input', {visible: true})
  await recipientInput.type('bob@example.org')
  await page.waitForFunction(() =>
    Array.from(document.querySelectorAll('.el-select-dropdown__item')).some(el => el.textContent.trim() === 'bob@example.org')
  )
  await page.evaluate(() => {
    const items = Array.from(document.querySelectorAll('.el-select-dropdown__item'))
    const target = items.find(el => el.textContent.trim() === 'bob@example.org')
    target?.click()
  })
  await page.waitForFunction(() =>
    document.querySelector('.compose-row:nth-of-type(2)')?.textContent?.includes('bob@example.org')
  )

  const subjectInput = await page.$('.subject-row input')
  await subjectInput.type('Domain Scoped Test')

  await page.waitForSelector('.w-e-text-container', {visible: true})
  await page.evaluate(() => {
    document.querySelector('.send-btn')?.click()
  })
  await page.waitForFunction(() => window.location.hash.includes('/list'))

  assert.equal(sentPayloads.length, 1)
  assert.equal(sentPayloads[0].from.email, 'admin@pansoo.net')
  assert.equal(sentPayloads[0].subject, 'Domain Scoped Test')
})

test('user management creates domain-scoped account and displays domain validation errors', async t => {
  const page = await browser.newPage()
  t.after(() => page.close())
  await page.setViewport({width: 1440, height: 900})

  const createdPayloads = []
  const users = [
    {ID: 1, Account: 'admin@pansoo.net', Name: 'Pansoo Admin', Disabled: 0},
  ]

  await page.setRequestInterception(true)
  page.on('request', req => {
    const url = new URL(req.url())
    if (url.origin !== origin) return req.abort()
    if (!url.pathname.startsWith('/api/')) return req.continue()

    const body = req.postData() ? JSON.parse(req.postData()) : {}

    if (url.pathname === '/api/user/info') {
      return req.respond({
        contentType: 'application/json',
        body: JSON.stringify({
          errorNo: 0,
          errorMsg: '',
          data: {
            account: 'admin@pansoo.net',
            name: 'Pansoo Admin',
            is_admin: true,
            domains: ['pansoo.net'],
          },
        }),
      })
    }

    if (url.pathname === '/api/user/list') {
      return req.respond({
        contentType: 'application/json',
        body: JSON.stringify({errorNo: 0, errorMsg: '', data: {total_page: 1, list: users}}),
      })
    }

    if (url.pathname === '/api/user/create') {
      createdPayloads.push(body)
      if (String(body.account || '').endsWith('@unknown.example')) {
        return req.respond({
          contentType: 'application/json',
          body: JSON.stringify({errorNo: 4001, errorMsg: 'domain is not managed', data: ''}),
        })
      }
      users.push({ID: users.length + 1, Account: body.account, Name: body.username, Disabled: 0})
      return req.respond({
        contentType: 'application/json',
        body: JSON.stringify({errorNo: 0, errorMsg: '', data: users[users.length - 1]}),
      })
    }

    let data = []
    if (url.pathname === '/api/group') {
      data = [{label: 'Inbox', tag: '{"type":0,"status":-1,"group_id":0}'}]
    } else if (url.pathname === '/api/email/list') {
      data = {total_page: 1, list: []}
    }

    return req.respond({
      contentType: 'application/json',
      body: JSON.stringify({errorNo: 0, errorMsg: '', data}),
    })
  })

  await page.goto(origin + '/#/list')
  await page.waitForSelector('.settings-btn', {visible: true})
  await page.click('.settings-btn')

  await page.waitForSelector('.settings-drawer .el-tabs__item', {visible: true})
  const tabClicked = await page.evaluate(() => {
    const tabs = Array.from(document.querySelectorAll('.settings-drawer .el-tabs__item'))
    const target = tabs.find(el => /user management|用户管理/i.test(el.textContent || ''))
    if (!target) return false
    target.click()
    return true
  })
  assert.equal(tabClicked, true)

  await page.waitForSelector('.new-btn', {visible: true})
  await page.click('.new-btn')
  await page.waitForSelector('.premium-dialog', {visible: true})

  const inputs = await page.$$('.premium-dialog input')
  assert.ok(inputs.length >= 3)
  await inputs[0].type('support@unknown.example')
  await inputs[1].type('Support')
  await inputs[2].type('pass1234')

  await page.click('.premium-dialog .dialog-footer .el-button--primary')
  await page.waitForSelector('.el-notification__content', {visible: true})
  const errText = await page.$eval('.el-notification__content', el => el.textContent.trim())
  assert.equal(errText, 'domain is not managed')

  // Replace account with managed domain and submit successfully
  await inputs[0].focus()
  await page.keyboard.down('Control')
  await page.keyboard.press('KeyA')
  await page.keyboard.up('Control')
  await page.keyboard.press('Backspace')
  await inputs[0].type('support@pansoo.net')
  await page.evaluate(() => {
    document.querySelector('.premium-dialog .dialog-footer .el-button--primary')?.click()
  })

  await page.waitForFunction(() =>
    Array.from(document.querySelectorAll('.modern-table')).some(el => el.textContent?.includes('support@pansoo.net'))
  )

  assert.equal(createdPayloads.length, 2)
  assert.equal(createdPayloads[1].account, 'support@pansoo.net')

  const hasCreatedRow = await page.evaluate(() =>
    Array.from(document.querySelectorAll('.modern-table')).some(el => el.textContent?.includes('support@pansoo.net'))
  )
  assert.equal(hasCreatedRow, true)
})
