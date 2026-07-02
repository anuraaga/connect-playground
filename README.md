# Real Eliza — a polyglot Connect demo

A tiny chat app where you talk to [ELIZA][eliza], the 1960s Rogerian
psychotherapist — except this Eliza is backed by a real LLM, and the system
behind it is split across **three languages stitched together with [Connect][connect]**:

- a **TypeScript** Next.js app (UI + a BFF that serves API routes built with Connect),
- a **Python** Eliza service (a typical AI app — [PydanticAI][pydanticai] driving a local [Ollama][ollama] model),
- a **Go** auth service (identity, built to scale to high throughput with minimal resources).

We have three languages, but no overhead for supporting them. One `.proto` file is
all it takes to generate idiomatic clients and servers
in each language. When updating the schema, edit the `.proto` and run `buf generate`,
to automatically refresh Python, TypeScript, Go, and if you choose any other language code,
with no manual steps or hand-written stubs.

```
Browser ──FrontendService──▶ Next.js BFF ──ElizaService──▶ Python Eliza ──▶ Ollama
(connect-web)                (TypeScript)                   (PydanticAI)
                                  │                              │
                                  └───────── AuthService ───────┤
                                                                ▼
                                                         Go AuthService
```

## What it demonstrates

**Pick the language for your needs.** Frontend developers are at home with NextJS,
AI agents benefit from a huge Python ecosystem, auth services tend to serve high
traffic, easily achieved with Go. You can pick the language that's right for the
project, without rewriting glue code every single time since you work with a single
`.proto` file.

**Easy streaming where it counts.** Connect natively supports both typical unary
APIs, such as "authenticate this token", and streaming APIs such as pushing text
incrementally in a chat bot. You don't need to design a streaming protocol with
SSE or any other pattern you might have found, just output/consume multiple protos
instead of returning just one and you have streaming.

**Just normal HTTP.** Connect integrates with the language's standard HTTP stack.
Services can host any other HTTP content together with the API - frontend hosts
an entire web app, while all the services include a `/health` endpoint serving
standard HTTP. You don't need any special infrstructure support to serve Connect
since they're just normal HTTP apps.

## Run it

### With Docker

Requires only Docker. Compose builds the three services, runs Ollama, and pulls
the model on first start.

```bash
docker compose up --build
```

### Directly

Prerequisites: [`go`], [`uv`], [`bun`], [`ollama`]. Start Ollama and pull the
model:

```bash
ollama serve
ollama pull qwen2.5:0.5b
```

Then run each service in its own terminal (generated code is committed, so no
codegen step is needed):

```bash
cd auth && go run .                              # Go auth      :8081
cd eliza && uv run uvicorn eliza.app:app --port 8080   # Python Eliza :8080
cd frontend && bun install && bun run dev        # Next.js + BFF :3000
```

Either way, open <http://localhost:3000>. Eliza will greet you by name and
stream the intro; type a message to get an LLM reply.

> Without Ollama running, everything still works except the actual LLM text —
> `Say` degrades to a graceful "is Ollama running?" message and `Introduce`
> falls back to a one-line greeting (that still names you), so you can exercise
> the whole Connect/auth path without a model.

## Development

When you change an API schema, run `buf generate` to regenerate its code (each
service owns its API):

```bash
(cd auth && buf generate)      # Go + Python + TypeScript clients for AuthService
(cd eliza && buf generate)     # Python + TypeScript for ElizaService
(cd frontend && buf generate)  # TypeScript for FrontendService
```

Each service is tested and checked with its own toolchain, from its directory:

```bash
cd auth && go test ./...          # Go
cd eliza && uv run poe check      # Python: ruff + tombi + ty, then pytest
cd frontend && bun run typecheck  # TypeScript
```

The Python service's dev tasks (`format`, `lint`, `test`, `check`)
use [poethepoet][poe]; see `eliza/poe_tasks.toml`.

## Layout

| Path | What |
|------|------|
| `auth/` | Go auth service — defines `AuthService` in `auth/proto`. |
| `eliza/` | Python Eliza service — defines `ElizaService` in `eliza/proto`. |
| `frontend/` | Next.js App Router UI + `pages/api` Connect BFF — defines `FrontendService` in `frontend/proto`. |

Each service owns its `.proto` and generates clients straight into the projects
that consume it. In a larger system you'd publish those APIs as versioned
packages (e.g. to the [BSR][bsr]) and depend on them, rather than generating
across directories in one repo — but the per-service ownership is the same.

[eliza]: https://en.wikipedia.org/wiki/ELIZA
[connect]: https://connectrpc.com
[bsr]: https://buf.build/product/bsr
[poe]: https://poethepoet.natn.io
[pydanticai]: https://ai.pydantic.dev
[ollama]: https://ollama.com
[`go`]: https://go.dev/dl/
[`uv`]: https://docs.astral.sh/uv/
[`bun`]: https://bun.sh
[`ollama`]: https://ollama.com/download
