## 1. Server

- [x] 1.1 `internal/ai`: Anthropic through its SDK, the chat completions protocol for the rest (`go test ./internal/ai`)
- [x] 1.2 Owner's configuration, kept key, test, turn off; demo closed (`TestAI`, `TestAIOnTheDemo`)
- [x] 1.3 Questions: material found by FTS, escaped, cited sources (`TestAI`)
- [x] 1.4 Summaries kept per article and language, migration 4 (`TestAI`)
- [x] 1.5 Rules in a sentence, checked, not saved (`TestAI`)

## 2. App

- [x] 2.1 Ask next to search, answer with linked citations (`npm test`)
- [x] 2.2 Summary in the article
- [x] 2.3 AI and rule sentence in Settings; looked at at 390 and 1280 px, light and dark

## 3. Next in stage 3

- [ ] 3.1 Tags and entities on every new article, in the background
- [ ] 3.2 API tokens, a CLI and an MCP server
- [ ] 3.3 Embeddings when the provider has them (Ollama included), for questions that share no words with the answer
