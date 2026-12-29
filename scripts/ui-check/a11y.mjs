// Accessibility gate, as OpenTodo's: every workbench story, light and dark, through axe-core with the WCAG 2.2 AA rules.
// Fails on any serious or critical violation, and on what hangs outside the part that scrolls it, and names the story, the
// theme and the rule.
//   cd web && npm run build-storybook && cd .. && node scripts/ui-check/a11y.mjs
import { readFileSync } from "node:fs";
import { createRequire } from "node:module";
import { availableParallelism } from "node:os";
import { fileURLToPath } from "node:url";
import { serveStatic, stories, storyURL } from "./serve.mjs";

const repo = fileURLToPath(new URL("../../", import.meta.url));
const root = process.env.STORYBOOK_DIR ?? `${repo}web/storybook-static`;
const require = createRequire(`${repo}web/package.json`);
const AXE = readFileSync(require.resolve("axe-core/axe.min.js"), "utf8");
const RULES = JSON.parse(
  readFileSync(`${repo}web/.storybook/a11y-rules.json`, "utf8"),
);
const { chromium } = createRequire(import.meta.url)(
  process.env.PLAYWRIGHT_MODULE ?? "playwright",
);

const server = await serveStatic(root);
const base = `http://127.0.0.1:${server.address().port}`;
const browser = await chromium.launch();
const failures = [];
const left = stories(root).flatMap((story) =>
  ["light", "dark"].map((theme) => ({ story, theme })),
);
// As many pages at a time as there are processors: they wait for nothing of each other's.
await Promise.all(
  Array.from({ length: availableParallelism() }, async () => {
    for (let next; (next = left.shift());) {
      const { story, theme } = next;
      const page = await browser.newPage({
        viewport: { width: 1280, height: 800 },
        // The page as it settles: halfway through a fade its colours are not the ones people read.
        reducedMotion: "reduce",
      });
      await page.goto(storyURL(base, story.id, theme));
      await page.locator("#storybook-root > *").first().waitFor();
      await page.addScriptTag({ content: AXE });
      const found = await page.evaluate(
        async ({ tags, impacts }) => {
          // The story's own a11y panel may be running axe already: wait for it to finish.
          let r;
          for (let tries = 0; !r; tries++)
            try {
              r = await globalThis.axe.run("#storybook-root", {
                runOnly: { type: "tag", values: tags },
                resultTypes: ["violations"],
              });
            } catch (e) {
              if (tries > 50 || !String(e).includes("already running")) throw e;
              await new Promise((done) => setTimeout(done, 100));
            }
          return r.violations
            .filter((v) => impacts.includes(v.impact))
            .map(
              (v) =>
                `${v.impact} ${v.id}: ${v.help} (${v.nodes
                  .slice(0, 3)
                  .map((n) => n.target.join(" "))
                  .join(", ")})`,
            );
        },
        { tags: RULES.tags, impacts: RULES.impacts },
      );
      // What is placed absolutely in a part that scrolls must hang from inside it: otherwise it stays behind when the part
      // scrolls, and makes the window longer than the app (an empty band under it).
      const loose = await page.evaluate(() => {
        const scrolls = (e) =>
          /auto|scroll/.test(getComputedStyle(e).overflowY);
        return [...document.querySelectorAll("#storybook-root *")]
          .filter((e) => {
            if (getComputedStyle(e).position !== "absolute" || !e.offsetParent)
              return false;
            let up = e.parentElement;
            while (up && up !== e.offsetParent && !scrolls(up))
              up = up.parentElement;
            return up && up !== e.offsetParent;
          })
          .slice(0, 3)
          .map((e) => `${e.tagName.toLowerCase()}.${e.className}`);
      });
      if (loose.length)
        found.push(`placed outside the part that scrolls: ${loose.join(", ")}`);
      for (const f of found) failures.push(`${story.id} [${theme}]: ${f}`);
      await page.close();
    }
  }),
);
await browser.close();
server.close();
if (failures.length) {
  console.error(failures.sort().join("\n"));
  process.exit(1);
}
console.log(
  `accessibility: ${stories(root).length} stories, light and dark, no serious or critical violation`,
);
await import("./fields.mjs");
