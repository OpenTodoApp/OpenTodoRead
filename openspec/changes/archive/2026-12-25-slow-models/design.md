# Design

- **A setting of its own** (`ai_wait`, minutes), not a field of the AI's configuration: that one holds a key, so a token cannot
  change it, and the wait must be on MCP and the CLI. It also stays when the model or the provider changes.
- **A short list** rather than any number, as for how often sources are fetched: 3, 10, 30, 60.
- **One place that waits** (`Server.askModel`): every request to the chat model goes through it. `outbound.ForModel` keeps a limit
  just above the longest choice, as a last resort. Vectors asked for while a person waits (a search) keep their own 30 seconds,
  after which words alone answer.
- **`Prefer: respond-async`** (RFC 7240) on the routes that ask the model (`patient.go`): the handler runs apart from the
  connection, keyed by the method, address, body and kind of sign-in. The same request joins it, and the first to ask after it
  ends takes its answer; nobody asking for 10 minutes, it is dropped. At most 20 at once. The policy is checked at each request, and
  only the first counts against the limit of the AI. 40 seconds is under nginx's 60 and Cloudflare's 100.
- **The memory is ordered beside the vectors**, not after them, so that new articles are searched while a slow model places things;
  a pass stops placing at the first answer that never came.
- **The screen**: one row in the model's section, saved with the fields around it; a try waits as long as the choice on screen. It shows for Ollama and
  compatible servers, or when it is not 3 minutes. At 390 px the choice goes under its label, as in every row.
