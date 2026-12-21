const { chromium } = require('playwright');
(async () => {
  const [html, png] = process.argv.slice(2);
  // Fotos für Menschen: doppelte Pixeldichte
  const b = await chromium.launch();
  const p = await b.newPage({ deviceScaleFactor: 2, viewport: { width: 1400, height: 1000 } });
  await p.goto('file://' + html);
  await p.locator('.win').screenshot({ path: png });
  await b.close();
})();
