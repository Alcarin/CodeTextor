<div align="center">

<img src="./frontend/src/assets/images/app-icon.png" alt="CodeTextor Logo" width="84" />

# CodeTextor

**Give AI coding agents deep, instant understanding of your codebase — 100% local.**

<p align="center">
  <a href="https://github.com/Alcarin/CodeTextor/actions/workflows/release.yml"><img src="https://github.com/Alcarin/CodeTextor/actions/workflows/release.yml/badge.svg" alt="Release Build" /></a>
  <a href="https://github.com/Alcarin/CodeTextor/releases"><img src="https://img.shields.io/github/v/release/Alcarin/CodeTextor?include_prereleases&amp;label=release" alt="Latest Release" /></a>
  <a href="https://github.com/Alcarin/CodeTextor/attestations"><img src="https://img.shields.io/badge/build%20provenance-attested-2ea44f?logo=github" alt="Build Provenance Attested" /></a>
  <img src="https://img.shields.io/badge/platform-Windows%20%7C%20macOS%20%7C%20Linux-blue" alt="Platforms: Windows, macOS, Linux" />
</p>

A desktop semantic code indexer, static analysis engine, and [MCP](https://modelcontextprotocol.io/) server that helps LLMs, IDEs, and coding agents find the right code faster using far fewer tokens.

[Quick Start](#quick-start) •
[Why CodeTextor](#why-codetextor) •
[Features](#what-codetextor-does) •
[AI Integrations](#works-with-your-ai-tools) •
[Languages](#supported-languages) •
[Docs](#documentation)

</div>

---

## Why CodeTextor?

AI coding agents are powerful, but they often waste thousands of tokens reading entire files, running noisy text searches, and guessing how symbols connect.

**CodeTextor fixes that locally on your machine.** It parses your source code into structural AST symbols, maps cross-file references and call graphs, builds a local vector index, and exposes everything through a standard **Model Context Protocol (MCP)** HTTP server.

| Without CodeTextor | With CodeTextor |
| --- | --- |
| Agents read full files to find one function | Agents inspect the **outline** and fetch only the exact symbol |
| Blind keyword/regex searches miss concepts | **Semantic search** finds relevant code by natural-language intent |
| Hard to trace who calls what before editing | **Exact references, call graphs & package dependencies** out of the box |
| Code leaves your machine for cloud indexing | **100% offline & private** — zero cloud dependencies, zero API keys |

---

## What CodeTextor Does

- **Semantic Search** — Find code snippets and rank the most relevant files using natural-language queries powered by local vector embeddings stored in [SQLite-vec](https://github.com/asg017/sqlite-vec).
- **AST Outlines & Surgical Code Reading** — Parse source files with [Tree-sitter](https://tree-sitter.github.io/tree-sitter/) into clean symbol hierarchies (classes, structs, functions, methods) with human-readable IDs (`path|Lstart-end|name`) and fuzzy lookup.
- **Static Analysis & Impact Mapping** — Trace exact cross-file usages, incoming/outgoing call graphs, OOP interface implementations, package-level coupling, and potentially unused functions before making a change.
- **Deep Multi-Language Parsing** — Recursively parses embedded code inside host files (such as JS/CSS in Vue, HTML/JS in PHP, SQL in Go, and JSX/TSX) with accurate line offsets.
- **Visual Codebase Analytics** — Explore your repository in the built-in **Stats** dashboard with interactive charts covering language breakdown, symbol density, file sizes, documentation coverage, and technical debt (`TODO`/`FIXME`/`HACK`/`NOTE`).
- **Multi-Project Isolation** — Manage multiple codebases side by side; each project gets its own isolated SQLite-vec database with automatic compaction and persistent progress tracking.
- **Flexible Local Embeddings** — Choose from **31 curated models** across **ONNX Runtime**, **FastEmbed**, and **llama.cpp (GGUF)**, with one-click runtime setup and GPU acceleration (DirectML, CoreML, CUDA, Vulkan, Metal) plus automatic CPU fallback.
- **Desktop Control Center** — A clean, native desktop app to manage projects, tune include/exclude scopes, monitor live indexing, run semantic searches, browse AST outlines and semantic chunks, and configure your MCP server.

---

## Quick Start

1. **Launch CodeTextor**
   Run the app (see [Build from Source](#build-from-source) below if you are building locally).
2. **Set up an embedding runtime & model**
   Open **Settings**, install either **ONNX Runtime** (for ONNX & FastEmbed models) or **llama.cpp** (for GGUF models) with one click, and download a model from the built-in catalog.
3. **Add a project & index it**
   Create a project pointing to your repository, pick your model, and let CodeTextor build the local index in the background.
4. **Connect your AI tool**
   Open the **MCP** tab to install the plugin, workspace skill, or MCP config directly into your project with one click.

---

## Works With Your AI Tools

CodeTextor runs a local streamable HTTP MCP server at:

```text
http://127.0.0.1:3030/mcp/<projectId>
```

From the **MCP** view in the app, you can automatically configure your workspace with one click (preserving any existing servers):

- **Antigravity** — Installs a versioned project plugin (`.agents/plugins/codetextor-<slug>/`) with MCP config, rules, and skill.
- **Workspace Skill** — Installs `.agents/skills/codetextor/SKILL.md` to guide agents toward token-efficient indexed lookups.
- **Claude Code** — Updates `.mcp.json`
- **Gemini CLI** — Updates `.gemini/settings.json`
- **Cursor** — Updates `.cursor/mcp.json`
- **VS Code** — Updates `.vscode/mcp.json`
- **Codex CLI** — Updates `.codex/config.toml`

<details>
<summary><strong>Manual configuration examples</strong></summary>

**Claude Code CLI**

```bash
claude mcp add --transport http codetextor-<projectId> http://127.0.0.1:3030/mcp/<projectId>
```

**Codex CLI** (`.codex/config.toml` or `~/.codex/config.toml`)

```toml
[mcp_servers.codetextor-<projectId>]
url = "http://127.0.0.1:3030/mcp/<projectId>"
```

**Antigravity / Gemini CLI** (`mcp_config.json`)

```json
{
  "mcpServers": {
    "codetextor-<projectId>": {
      "url": "http://127.0.0.1:3030/mcp/<projectId>"
    }
  }
}
```

</details>

---

## MCP Tools at a Glance

CodeTextor exposes **15 read-only tools** designed for low token overhead:

| Category | Tools |
| --- | --- |
| **Explore & Orient** | `getProjectDetails`, `listFiles`, `getRecentChanges` |
| **Search & Read** | `search`, `semanticSearchFiles`, `grepSearch`, `outline`, `nodeSource` |
| **Analyze Impact** | `findReferences`, `getCallGraph`, `findImplementations`, `getPackageGraph` |
| **Health & Cleanup** | `getProjectAnalytics`, `findTodos`, `findUnreferencedSymbols` |

See [`docs/API_REFERENCE.md`](./docs/API_REFERENCE.md) for input parameters, output schemas, and examples.

---

## Supported Languages

**23 built-in declarative TOML parser configurations** out of the box:

| Category | Languages |
| --- | --- |
| **Backend & Systems** | Go, Java, Python, PHP, Rust, Kotlin, Swift, Dart, C, C++, C#, SQL, Bash, PowerShell |
| **Web & Frontend** | JavaScript, JSX, TypeScript, TSX, Vue, CSS, HTML |
| **Data & Docs** | Markdown, JSON |

*Extraction rules can be customized via TOML without recompiling. See [`docs/ADDING_LANGUAGES.md`](./docs/ADDING_LANGUAGES.md) to add a new grammar.*

---

## Build from Source

### Prerequisites

- [Go ≥ 1.26](https://go.dev/)
- [Node.js ≥ 20](https://nodejs.org/)
- [Wails v3](https://v3.wails.io/) (`wails3` CLI)
- A C compiler toolchain for your OS (`gcc` / `clang`)

### Build & Run

```bash
git clone https://github.com/Alcarin/CodeTextor.git
cd codetextor
wails3 build
./build/bin/codetextor
```

For local development with hot reload:

```bash
wails3 dev
```

<details>
<summary><strong>Embedding Runtimes & GPU Acceleration Notes</strong></summary>

- **Automatic Setup (Recommended):** Open **Settings** inside CodeTextor and click **Download & Install** for **ONNX Runtime** (`1.24.4`) or **llama.cpp** (`v1.2.0 / b13368`). All downloads are verified via SHA256 and stored locally.
- **Hardware Acceleration:**
  - **Windows:** DirectML (ONNX) with automatic discrete GPU selection, or Vulkan (llama.cpp).
  - **macOS:** CoreML (ONNX) or Metal (llama.cpp) on Apple Silicon.
  - **Linux:** CPU/OpenVINO/CUDA (ONNX) or Vulkan (llama.cpp).
- **Manual NVIDIA CUDA (ONNX):** Install [CUDA Toolkit 12.x](https://developer.nvidia.com/cuda-downloads) and [cuDNN 9.x](https://developer.nvidia.com/cudnn), download `onnxruntime-win-x64-gpu-1.24.4.zip` from [Microsoft ONNX Runtime Releases](https://github.com/microsoft/onnxruntime/releases/tag/v1.24.4), and select `onnxruntime.dll` in **Settings**.

</details>

---

## Documentation

| Guide | What's inside |
| --- | --- |
| [`docs/ARCHITECTURE.md`](./docs/ARCHITECTURE.md) | High-level system design, pipelines, storage, static analysis & UI architecture |
| [`docs/API_REFERENCE.md`](./docs/API_REFERENCE.md) | Complete specification of the HTTP MCP server and all 15 tools |
| [`docs/DESIGN_SYSTEM.md`](./docs/DESIGN_SYSTEM.md) | Visual tokens, UI primitives, and frontend guardrails |
| [`docs/ADDING_LANGUAGES.md`](./docs/ADDING_LANGUAGES.md) | How to customize or add Tree-sitter language parsers |
| [`docs/DEV_GUIDE.md`](./docs/DEV_GUIDE.md) | Coding standards, workflows, and contributor guide |
| [`docs/TI_TOOL.md`](./docs/TI_TOOL.md) | Tree-sitter Inspector CLI debugging guide |
| [`docs/CHANGELOG.md`](./docs/CHANGELOG.md) | User-facing release history |

---

## Project Layout

```text
app.go / main.go     → Wails v3 desktop entry point & bindings
backend/             → Parsing (Tree-sitter), indexing, embeddings, SQLite-vec store & MCP server
frontend/            → Vue 3 + TypeScript + Tailwind CSS v4 desktop interface
vendor_updates/      → Cross-platform Tree-sitter grammar sync scripts
docs/                → Architecture, API reference, guides & changelog
```

---

## Contributing

Contributions, bug reports, and ideas are welcome! Please read [`docs/DEV_GUIDE.md`](./docs/DEV_GUIDE.md) before opening a pull request.

- Run backend checks from the repo root: `go test ./...`
- Run frontend checks from `frontend/`: `npm run lint:ui && npm run type-check && npm run test:unit`

---

## License

CodeTextor is released under the **MIT License**.

---

## Acknowledgments

Built with [Tree-sitter](https://tree-sitter.github.io/tree-sitter/), [SQLite-vec](https://github.com/asg017/sqlite-vec), [Wails](https://wails.io/), [ONNX Runtime](https://onnxruntime.ai/), [llama.cpp](https://github.com/ggml-org/llama.cpp), and the [Model Context Protocol](https://modelcontextprotocol.io/).

<div align="center">
  <sub><em>“Code should be easy to read — even for machines that read it to help us.”</em></sub>
</div>
