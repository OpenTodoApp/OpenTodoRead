// Visual regression over the static workbench, as OpenTodo's. Baselines are made only inside the pinned Playwright
// image (.playwright-version), because fonts render differently on each system: CI uploads the missing or changed
// ones as the ui-check-report artifact, to commit in web/src/ui/__screenshots__. No import from @playwright/test
// here, so a global install works.
const port = Number(process.env.UI_CHECK_PORT ?? 6106);

export default {
  testDir: ".",
  testMatch: ["visual.spec.ts"],
  outputDir: "../../web/test-results/ui-visual",
  snapshotPathTemplate: "../../web/src/ui/__screenshots__/{arg}{ext}",
  reporter: [["list"]],
  fullyParallel: true,
  use: {
    baseURL: `http://127.0.0.1:${port}`,
    browserName: "chromium",
    // What a canvas draws has no CSS animation to disable: the Galaxy's stars were caught on their way in.
    contextOptions: { reducedMotion: "reduce" },
  },
  expect: {
    toHaveScreenshot: {
      maxDiffPixelRatio: 0.002,
      animations: "disabled",
      caret: "hide",
    },
  },
  webServer: {
    command: "node serve-cli.mjs",
    url: `http://127.0.0.1:${port}/index.json`,
    reuseExistingServer: false,
  },
};
