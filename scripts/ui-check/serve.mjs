// The static workbench over HTTP, and the stories it has. Shared by the UI checks.
import { createServer } from "node:http";
import { existsSync, readFileSync } from "node:fs";
import { extname, join } from "node:path";

const types = {
  ".html": "text/html",
  ".js": "text/javascript",
  ".mjs": "text/javascript",
  ".css": "text/css",
  ".json": "application/json",
  ".svg": "image/svg+xml",
  ".png": "image/png",
  ".woff2": "font/woff2",
};

export function serveStatic(root, port = 0) {
  const server = createServer((req, res) => {
    const path = join(
      root,
      decodeURIComponent(new URL(req.url, "http://x").pathname),
    );
    const file =
      existsSync(path) && !path.endsWith("/") ? path : join(path, "index.html");
    if (!file.startsWith(root) || !existsSync(file))
      return res.writeHead(404).end();
    res
      .writeHead(200, {
        "content-type": types[extname(file)] ?? "application/octet-stream",
      })
      .end(readFileSync(file));
  });
  return new Promise((resolve) =>
    server.listen(port, "127.0.0.1", () => resolve(server)),
  );
}

/** Every story of the workbench, with its tags. */
export function stories(root) {
  const { entries } = JSON.parse(
    readFileSync(join(root, "index.json"), "utf8"),
  );
  return Object.values(entries).filter((e) => e.type === "story");
}

/** A proposal is drawn to be chosen, not kept: the accessibility gate checks it, the visual gate does not. */
export const visual = (story) => !story.id.startsWith("proposals-");

export const storyURL = (base, id, theme) =>
  `${base}/iframe.html?id=${id}&viewMode=story&globals=theme:${theme}`;
