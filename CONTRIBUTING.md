# Contributing to llmchat

Thank you for considering a contribution. Here's what you need to get started.

---

## Table of contents

- [Development setup](#development-setup)
- [Project structure](#project-structure)
- [Branches and commits](#branches-and-commits)
- [Code style](#code-style)
- [Testing](#testing)
- [Submitting a pull request](#submitting-a-pull-request)
- [Reporting bugs](#reporting-bugs)

---

## Development setup

```bash
git clone https://github.com/phlx0/llmchat
cd llmchat
make setup
make build
./llmchat
```

Requires **Go 1.23+** and [Ollama](https://ollama.com) running locally.

---

## Project structure

```
llmchat/
├── cmd/llmchat/main.go       Entry point, flag parsing, version injection
└── internal/
    ├── config/config.go      JSON config: load and save model preference
    ├── db/db.go              SQLite persistence: conversations and messages
    ├── ollama/ollama.go      Ollama HTTP client: streaming chat, model list
    └── tui/
        ├── model.go          Bubbletea model: state, Update, key handlers
        └── view.go           View, styles, markdown and text rendering
```

---

## Branches and commits

Follows [Conventional Commits](https://www.conventionalcommits.org/).

Format: `<type>(<scope>): <description>`

| Type | When to use |
|------|-------------|
| `feat` | New feature |
| `fix` | Bug fix |
| `docs` | Documentation only |
| `refactor` | No functional change |
| `test` | Tests only |
| `chore` | Build, CI, deps |
| `perf` | Performance |

Examples:

```
feat(tui): add system prompt input
fix(ollama): handle connection timeout gracefully
docs: update installation instructions
test(db): add migration regression test
```

Branch off `main`. Do not commit directly to `main`.

---

## Code style

- Standard `gofmt -s` -- run `make fmt` before committing. CI fails on unformatted files.
- `go vet` must pass.
- No comments unless the WHY is non-obvious.
- Add an entry to `CHANGELOG.md` under `## [Unreleased]` for every user-visible change.

---

## Testing

```bash
make fmt     # format
make lint    # golangci-lint
make test    # race detector + all packages
```

---

## Submitting a pull request

1. Fork and branch off `main`.
2. Follow the commit format above.
3. Update `CHANGELOG.md` under `## [Unreleased]`.
4. Run `make test` before opening the PR.
5. Describe what changed and why in the PR description.

---

## Reporting bugs

Open an issue with:

- OS and terminal emulator
- `llmchat --version` output
- Ollama version (`ollama --version`)
- What you expected vs. what happened

---

Made with care for the terminal community.
