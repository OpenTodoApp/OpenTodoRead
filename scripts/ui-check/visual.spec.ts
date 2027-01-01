// One screenshot per workbench story, theme and width, compared with its baseline.
import { join } from "node:path";
import { expect, test } from "@playwright/test";
import { stories, visual } from "./serve.mjs";

const root =
  process.env.STORYBOOK_DIR ?? join(__dirname, "../../web/storybook-static");

for (const story of stories(root).filter(visual))
  for (const width of [1280, 390])
    for (const theme of ["light", "dark"])
      test(`${story.id} ${theme} ${width}`, async ({ page }) => {
        await page.setViewportSize({ width, height: width > 1000 ? 800 : 844 });
        // The Galaxy's stars take their places on a canvas, which has no CSS animation to disable.
        if (story.id.startsWith("galaxy-"))
          await page.emulateMedia({ reducedMotion: "reduce" });
        // The day the pictures are of: a date of another year is written with its year, and on 1 January all of them were.
        await page.clock.setFixedTime("2026-12-31T12:00:00Z");
        await page.goto(
          `/iframe.html?id=${story.id}&viewMode=story&globals=theme:${theme}`,
        );
        await page.locator("#storybook-root > *").first().waitFor();
        await page.evaluate(() => document.fonts.ready);
        // A story that plays, such as one that opens a menu, is looked at once it has: a slow machine would spend the
        // time of the comparison on what comes before.
        await page.waitForFunction(() =>
          ["completed", "afterEach", "finished", "errored"].includes(
            (window as any).__STORYBOOK_PREVIEW__?.currentRender?.phase,
          ),
        );
        // What is drawn after it opens, as the pages of a PDF, says so until it is there.
        await expect(
          page.locator('#storybook-root [aria-busy="true"]'),
        ).toHaveCount(0);
        await expect(page.locator("#storybook-root")).toHaveScreenshot(
          `${story.id}--${theme}-${width}.png`,
        );
      });
