<div align="center">

<pre>
·  ·    ·        ·     ·    ·  ·
    ·    l l m c h a t    ·
  ·    ·        ·    ·       ·
</pre>

**A terminal chat interface for local LLMs via Ollama.**

[![Go](https://img.shields.io/badge/go-1.26+-00ADD8?style=flat-square&logo=go&logoColor=white)](https://go.dev)
[![License](https://img.shields.io/badge/license-MIT-blue?style=flat-square)](LICENSE)
[![CI](https://img.shields.io/github/actions/workflow/status/phlx0/llmchat/ci.yml?style=flat-square&label=ci)](https://github.com/phlx0/llmchat/actions)
[![Release](https://img.shields.io/github/v/release/phlx0/llmchat?style=flat-square&color=blueviolet)](https://github.com/phlx0/llmchat/releases)
[![Go Report Card](https://goreportcard.com/badge/github.com/phlx0/llmchat?style=flat-square)](https://goreportcard.com/report/github.com/phlx0/llmchat)
[![Downloads](https://img.shields.io/github/downloads/phlx0/llmchat/total?style=flat-square&label=downloads)](https://github.com/phlx0/llmchat/releases)

</div>

![demo](.github/assets/demo.png)

---

llmchat is a terminal UI for chatting with any model running in Ollama. Conversations persist in a local SQLite database. Responses stream in real time with full markdown rendering. Thinking mode surfaces chain-of-thought output from models that support it.

---

## Requirements

- [Ollama](https://ollama.com) running locally on port 11434
- At least one model pulled, e.g. `ollama pull qwen3:8b`

---

## Installation

### Option 1 - Go install

```bash
go install github.com/phlx0/llmchat/cmd/llmchat@latest
```

Make sure Go's bin directory is on your `PATH`:

```bash
# add to ~/.zshrc or ~/.bashrc
export PATH="$PATH:$(go env GOPATH)/bin"
```

### Option 2 - Pre-built binary (no Go required)

1. Go to the [Releases](https://github.com/phlx0/llmchat/releases) page.
2. Download the archive for your platform:

   | OS | Arch | File |
   |---|---|---|
   | macOS | Apple Silicon | `llmchat_darwin_arm64.tar.gz` |
   | macOS | Intel | `llmchat_darwin_amd64.tar.gz` |
   | Linux | x86-64 | `llmchat_linux_amd64.tar.gz` |
   | Linux | ARM64 | `llmchat_linux_arm64.tar.gz` |
   | Windows | x86-64 | `llmchat_windows_amd64.zip` |

3. Extract and move to your `PATH`:

   ```bash
   tar -xzf llmchat_darwin_arm64.tar.gz
   sudo mv llmchat /usr/local/bin/
   llmchat --version
   ```

### Option 3 - Build from source

```bash
git clone https://github.com/phlx0/llmchat
cd llmchat
go install ./cmd/llmchat
```

Requires **Go 1.26+**.

---

## Usage

```
llmchat
```

Conversations save to `~/.local/share/llmchat/llmchat.db`.

---

## Keys

**Chat**

| Key | Action |
|---|---|
| `Enter` | Send message |
| `Alt+Enter` | Newline in input |
| `Tab` | Open conversation list |
| `Ctrl+P` | Pick model |
| `Ctrl+T` | Toggle thinking mode |
| `Ctrl+Y` | Toggle thinking visibility |
| `Ctrl+C` | Quit |

**Conversation list**

| Key | Action |
|---|---|
| `Enter` | Open conversation |
| `n` | New conversation |
| `d` | Delete conversation |
| `/` | Filter |
| `Esc` / `Tab` | Back to chat |

---

## Config

`~/.config/llmchat/config.json`

```json
{
  "model": "qwen3:8b"
}
```

Defaults to `qwen3:8b` if absent. `Ctrl+P` writes the selected model automatically.

---

## Star History

[![Star History Chart](https://api.star-history.com/svg?repos=phlx0/llmchat&type=Date)](https://star-history.com/#phlx0/llmchat&Date)

---

<div align="center">

MIT License · made by [phlx0](https://github.com/phlx0)

</div>
