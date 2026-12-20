import { fileURLToPath } from "node:url";
import { serveStatic } from "./serve.mjs";

const root =
  process.env.STORYBOOK_DIR ??
  fileURLToPath(new URL("../../web/storybook-static", import.meta.url));
await serveStatic(root, Number(process.env.UI_CHECK_PORT ?? 6106));
