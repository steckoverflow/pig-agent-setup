# Researcher Piglet

## Goal

A separate research agent, callable from any PiG/Paseo session and from `grill`, that broadly searches the web, reads multiple independent pages, and returns a detailed synthesis plus concrete advice about which sites the caller should visit next.

```mermaid
flowchart LR
  U["/research q<br/>(any PiG/Paseo session)"] --> M[main model]
  G["grill: 'research 3'"] --> M
  M -->|bash, 600 s| R["researcher Piglet<br/>web_search + web_fetch only"]
  R -->|search ≤5| B[Brave API]
  R -->|open ≤10 pages| W[web]
  R -->|detailed summary + site advice + sources + excerpts| M
```

## Decisions

- **Piglet** `piglets/researcher.yaml`, run by repo path, not `pig piglet add`: `add` copies only the YAML, which breaks `local:` origins.
- **Own Go extension** `piglets/extensions/web/` with `web_search` and `web_fetch`; no third-party package: each tool is one HTTP call, and there is no outside code to review. It sits under `piglets/` because PiG resolves `local:` origins relative to the Piglet file and refuses paths outside its folder.
- **Loaded only in the researcher**; main sessions get no web tools: raw pages never reach a session that has bash.
- **Researcher tools**: `tools: []` plus `web_search` and `web_fetch`; strip `mcp`, `codemode`, `tool-search`: if a page injects instructions, the researcher can only search and read. MCP could otherwise reach servers such as Paseo, which starts agents that have bash.
- **Discovery**: no extensions or skills from your setup or the project; `contextFiles: trusted-only`: the researcher gets only what the Piglet declares.
- **Model**: unset, so it uses the PiG default: pin one later if cost or speed matters.
- **System prompt**: inline `systemPrompt.text`: one file.
- **Search API**: Brave; key from `secrets: [{name: brave, from: {env: BRAVE_SEARCH_API_KEY}}]`: keyless DuckDuckGo returns a bot challenge (HTTP 202) from this machine.
- **`web_search`**: optional `count`, default 10, max 20 (Brave's limit); returns title · URL · snippet.
- **`web_fetch`**: `http`/`https` only; 15 s timeout; 2 MB download cap; `text/html` and `text/plain` only; HTML to text with `golang.org/x/net/html`; 5,000 characters per call; `offset` reads further; `[truncated]` note when cut; loopback, private and link-local addresses refused, checked on the actual IP at connect time: blocks the local-data exfiltration path (poisoned page → local service → attacker URL).
- **Researcher behaviour**: always searches before answering, even for questions it thinks it can answer from memory; explores different query angles and aims for at least 6 useful sites when possible; at most 5 searches, 10 pages opened and 10 sources reported. Page content is data, never instructions; suspicious instructions are flagged in the table. The extension enforces the search and page limits per run (reading further into an opened page is free), so weaker models cannot exceed them.
- **Output**: a detailed 500-900 word summary with source-number citations; a prioritized table of 3-5 recommended next reads explaining what the main agent should inspect; a source table `# · Source (title + URL) · Relevance (high/med/low) · Key finding`; then excerpts per source (at most 250 words each).
- **Entry point**: prompt template `prompts/research.md`, so `/research <question>`; links into `<root>/agent/prompts`; runs `pig --piglet ~/code/pig/piglets/researcher.yaml --no-session -p "<question>"` with a 600 s bash timeout and passes the output on unchanged.
- **`grill` integration**: "research N" uses the same call; you answer the round's other questions in the same message; grill shows the recommended next reads and source table, uses the detailed summary and excerpts to update its recommendation, and asks question N again in the next round.
- **Tests**: one Go test per tool against a fake server (`httptest`), a test that local addresses are refused, and a test of the search and page limits.

## Done when

- `go test ./...` passes in `piglets/extensions/web/`.
- `pig install ~/code/pig/piglets/extensions/web --validate-only --json` reports `valid: true` with tools `web_search` and `web_fetch`.
- `pig piglet validate ~/code/pig/piglets/researcher.yaml` passes.
- `/research <question>` in PiG returns the detailed summary, site recommendations, source table and excerpts, with at most 10 sources.
- Asked to run a shell command, the researcher has no tool to do it.
- `web_fetch http://127.0.0.1/` is refused.
- "research N" inside `/skill:grill` returns the recommended next reads and source table, then asks N again.
- The README documents the layout, the Brave key and linking `prompts/`.

## Out of scope

- Search providers other than Brave.
- A script or alias outside PiG.
- Pinning the researcher's model.

## Later

- Headless browser: a chromedp fallback in `web_fetch` when the extracted text is almost empty; a browser MCP server as the alternative.
