## 1. Description

- [x] 1.1 Record every test call per route; schemas from what was seen; request fields from the handlers' code (`make openapi`)
- [x] 1.2 Fail a full test run when the description is stale, a route has no successful test, or no summary (`TestMain`)
- [x] 1.3 Tests for the routes no test called: password, people, source names, OpenTodo projects
- [x] 1.4 Serve it at `/api/v1/openapi.json` (`TestOpenAPIServed`); valid by `redocly lint`
- [x] 1.5 Attach it to releases; docs/api.md, README, AGENTS.md, threat model
