# Design

## Decisions

**D1. The skeleton of OpenTodoFamily.** Same layout (`cmd/`, `internal/server`, `internal/store`, `web/`), same image
(distroless, non-root, read-only), same CI jobs. A contributor who knows one knows the other.

**D2. Variables start with `OTR_`.** `OTR_PUBLIC_URL`, `OTR_DATA_DIR`, `OTR_ADDR`, `OTR_DEMO`. None is required:
without `OTR_PUBLIC_URL` the server assumes `http://localhost` and its port, so a first `docker run` works on the same
computer.

**D3. Every route has a policy** (OpenTodo's `routes.handle(pattern, policy, handler)`): signed in, or public with a
reason. A route without one panics at start, and a test lists them. Until accounts exist, every signed-in route
answers 401.

**D4. The demo is the same image** with `OTR_DEMO=true`. In this stage it only shows a banner; later stages give each
visitor a sandbox and turn off what could be abused (PLAN.md, the public demo).

## Dependencies

| Dependency | Licence | Size | Why |
| --- | --- | --- | --- |
| `modernc.org/sqlite` | BSD-3-Clause | about 9 MB in the binary | SQLite without cgo, as in OpenTodo and Family |
| React 19, React DOM | MIT | 69 KB gzip with the app | as in OpenTodo and Family |
| Tailwind 4 (build only) | MIT | 3 KB of CSS | as in Family |
| Inter (font) | OFL-1.1 | 84 KB | as in Family |

## The screen

One main thing: the empty state says what comes next. At 390 px the header, lead and card stack in one column; at
1280 px they sit in a 48 rem column in the middle.
