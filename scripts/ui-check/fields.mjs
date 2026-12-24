// No field small enough for Safari on iOS to zoom the page into it (spec design-system, "Zoom only when it is wanted"):
// every workbench story as a phone, every field at least 16 px.
//   cd web && npm run build-storybook && cd .. && node scripts/ui-check/fields.mjs
import { createRequire } from "node:module";
import { availableParallelism } from "node:os";
import { fileURLToPath } from "node:url";
import { serveStatic, stories, storyURL, visual } from "./serve.mjs";

const root =
  process.env.STORYBOOK_DIR ??
  fileURLToPath(new URL("../../web/storybook-static", import.meta.url));
const { chromium } = createRequire(import.meta.url)(
  process.env.PLAYWRIGHT_MODULE ?? "playwright",
);

const server = await serveStatic(root);
const base = `http://127.0.0.1:${server.address().port}`;
const browser = await chromium.launch();
const failures = [];
let fields = 0;
const left = stories(root).filter(visual);
await Promise.all(
  Array.from({ length: availableParallelism() }, async () => {
    const context = await browser.newContext({
      viewport: { width: 390, height: 844 },
      hasTouch: true,
      isMobile: true,
    });
    const page = await context.newPage();
    for (let story; (story = left.shift());) {
      await page.goto(storyURL(base, story.id, "light"));
      await page.locator("#storybook-root > *").first().waitFor();
      const sizes = await page.evaluate(() =>
        [
          ...document.querySelectorAll(
            "input:not([type=checkbox], [type=radio], [type=range], [type=color], [type=file], [type=hidden]), textarea, select, [contenteditable]:not([contenteditable=false])",
          ),
        ].map((e) => ({
          name: e.getAttribute("aria-label") || e.id || e.className,
          px: parseFloat(getComputedStyle(e).fontSize),
        })),
      );
      fields += sizes.length;
      for (const f of sizes)
        if (f.px < 16) failures.push(`${story.id}: ${f.name} is ${f.px} px`);
    }
    await context.close();
  }),
);
await browser.close();
server.close();
// A check that finds no field at all checks nothing.
if (!fields) failures.push("no field found in any story");
if (failures.length) {
  console.error(failures.sort().join("\n"));
  process.exit(1);
}
console.log(`fields: ${fields} on touch screens, none under 16 px`);
