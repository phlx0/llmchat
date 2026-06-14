# Changelog

All notable changes to llmchat will be documented here.

The format follows [Keep a Changelog](https://keepachangelog.com/en/1.0.0/).
llmchat uses [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

---

## [Unreleased]

---

## [0.1.0] — 2026-06-15

### Added

- Terminal chat UI for local LLMs via Ollama
- Persistent conversation history in SQLite (`~/.local/share/llmchat/llmchat.db`)
- Streaming responses with real-time markdown rendering via Glamour
- Thinking mode: toggle chain-of-thought output (`Ctrl+T`) and visibility (`Ctrl+Y`)
- Conversation list with fuzzy filter (`Tab`), new (`n`), delete (`d`)
- Dynamic model picker that fetches available models from Ollama (`Ctrl+P`)
- Model preference persisted to `~/.config/llmchat/config.json`
- `--version` flag

### Fixed

- Markdown headings rendered raw `# ## ###` instead of styled output; custom Glamour style now strips hash prefixes and uses color hierarchy
- Text wrapping counted bytes instead of display width, breaking CJK characters and emoji; switched to `go-runewidth`

### Changed

- CI upgraded to golangci-lint v2 with `golangci-lint-action@v7`
