import { chromium } from 'playwright';
import { readFileSync } from 'node:fs';
const password = /GRAFANA_PASSWORD=(.*)/.exec(readFileSync('.env', 'utf8'))[1];
const browser = await chromium.launch();
const context = await browser.newContext({ viewport: { width: 1440, height: 1230 }, deviceScaleFactor: 1.5 });
await context.request.post('http://localhost:3000/login', { data: { user: 'admin', password } });
const page = await context.newPage();
for (const uid of ['services', 'machines']) {
  await page.goto(`http://localhost:3000/d/${uid}?kiosk&theme=dark&from=now-15m`, { waitUntil: 'domcontentloaded' });
  await page.waitForTimeout(12000);
  if (uid === 'services') await page.locator('[data-testid^="node-click-rect"]').nth(1).waitFor({ state: 'attached', timeout: 30000 }); // shop and payment on the map
  await page.screenshot({ path: `${uid}.png` });
}
await browser.close();
