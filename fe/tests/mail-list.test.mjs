/* eslint-env node, browser */
import assert from 'node:assert/strict'
import {existsSync} from 'node:fs'
import {test} from 'node:test'
import {fileURLToPath} from 'node:url'
import vue from '@vitejs/plugin-vue'
import puppeteer from 'puppeteer-core'
import {createServer} from 'vite'

test('search resets pagination and mailbox actions keep the current search and page', async t => {
  const executablePath = process.env.CHROME_BIN || [
    '/usr/bin/google-chrome', '/usr/bin/chromium', '/usr/bin/chromium-browser',
    '/Applications/Google Chrome.app/Contents/MacOS/Google Chrome',
  ].find(existsSync)
  assert.ok(executablePath, 'Install Chrome/Chromium or set CHROME_BIN to its executable')
  const server = await createServer({
    root: fileURLToPath(new URL('../', import.meta.url)),
    configFile: false,
    plugins: [vue()],
    resolve: {alias: {'@': fileURLToPath(new URL('../src', import.meta.url))}},
    cacheDir: 'node_modules/.vite-mail-list',
    optimizeDeps: {entries: ['index.html']},
    server: {host: '127.0.0.1', port: 0},
    logLevel: 'error',
  })
  t.after(() => server.close())
  await server.listen()
  const origin = `http://127.0.0.1:${server.httpServer.address().port}`
  const browser = await puppeteer.launch({executablePath, headless: true,
    args: process.getuid?.() === 0 ? ['--no-sandbox'] : []})
  t.after(() => browser.close())
  const page = await browser.newPage()
  await page.setViewport({width: 1440, height: 900})

  let read = false
  let pages = 2
  await page.setRequestInterception(true)
  page.on('request', req => {
    const url = new URL(req.url())
    if (url.origin !== origin) return req.abort()
    if (!url.pathname.startsWith('/api/')) return req.continue()
    let data = []
    if (url.pathname === '/api/email/read') read = true
    if (url.pathname === '/api/email/del') pages = 1
    if (url.pathname === '/api/email/list') {
      const {keyword = '', current_page = 1} = JSON.parse(req.postData())
      const row = {
        id: current_page, title: `${keyword || 'All'} ${current_page}`,
        is_read: read, sender: {Name: 'Team'}, error: '',
      }
      data = {total_page: pages, list: current_page > pages ? [] : [row]}
    }
    return req.respond({contentType: 'application/json', body: JSON.stringify({errorNo: 0, data})})
  })

  async function expectPage(title, number) {
    await page.waitForFunction((text, n) =>
      document.querySelector('.mail-subject')?.innerText.trim() === text &&
      document.querySelector('.el-pager .is-active')?.innerText.trim() === String(n), {}, title, number)
  }
  await page.goto(origin + '/#/list')
  await expectPage('All 1', 1)
  await page.click('.el-pagination .btn-next')
  await expectPage('All 2', 2)
  await page.type('#aside .search-box input', 'Invoice')
  await page.keyboard.press('Enter')
  await expectPage('Invoice 1', 1)
  await page.click('.el-pagination .btn-next')
  await expectPage('Invoice 2', 2)

  await page.click('tr.el-table__row .el-checkbox')
  await page.click('.header-actions > button:nth-of-type(2)')
  await page.waitForSelector('tr.el-table__row:not(.is-unread)')
  await expectPage('Invoice 2', 2)
  await page.click('tr.el-table__row .el-checkbox')
  await page.click('.header-actions > button:first-of-type')
  await page.waitForSelector('.el-message-box__btns .el-button--primary', {visible: true})
  await page.click('.el-message-box__btns .el-button--primary')
  await expectPage('Invoice 1', 1)
  await page.waitForSelector('.el-message-box', {hidden: true})
  await page.focus('#aside .search-box input')
  await page.waitForSelector('#aside .el-input__clear', {visible: true})
  await page.click('#aside .el-input__clear')
  await expectPage('All 1', 1)
})
