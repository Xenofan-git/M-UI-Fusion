'use strict';
// Run only against the isolated native Docker acceptance container.
const fs = require('node:fs');
const { chromium } = require(process.env.MUI_PLAYWRIGHT_CORE);
async function run() {
  const creds = JSON.parse(fs.readFileSync(process.argv[2], 'utf8'));
  const browser = await chromium.launch({executablePath: process.env.MUI_CHROME, args: ['--no-sandbox']});
  try {
    const page = await browser.newPage({ignoreHTTPSErrors: true});
    const base = 'https://127.0.0.1:45203/ci-persistent/';
    await page.goto(base + 'login', {timeout: 20000});
    await page.locator('#username').fill(creds.username);
    await page.locator('#password').fill(creds.password);
    await Promise.all([
      page.waitForURL(u => u.pathname === '/ci-persistent/'),
      page.locator('#login-button').click()
    ]);
    const updateURL = base + 'api/panel/update';
    let nativePost = 0;
    page.on('request', req => {
      if (req.url() === updateURL && req.method() === 'POST') nativePost++;
    });
    const [rsp] = await Promise.all([
      page.waitForResponse(r => r.url() === updateURL && r.request().method() === 'GET', {timeout: 30000}),
      page.locator('#panel-update').click()
    ]);
    const state = (await rsp.json()).data || {};
    if (rsp.status() !== 200 || state.updateMode !== 'docker' || state.canInstall !== false) {
      throw new Error('browser did not receive Docker-specific update state');
    }
    const matcher = state.dockerStatus === 'current' || state.dockerStatus === 'ahead'
      ? /Docker/ : /sudo bash \.\/docker-install\.sh --update/;
    await page.getByText(matcher).filter({visible:true}).last().waitFor({timeout: 8000});
    if (nativePost) throw new Error('browser initiated the native updater');
    console.log('PASS: real Chromium login and Docker update button; no native update request');
  } finally { await browser.close(); }
}
run().catch(() => { console.error('FAIL: Docker update button in real Chromium'); process.exitCode = 1; });
