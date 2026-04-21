# foundry-memory

`foundry-memory` is a lean Go CLI that syncs raw capture notes into structured memory files.

## What it does

`foundry sync --memory` will:

1. Scan `~/.codex/agents/*/capture.md`
2. Scan the current project's `./.foundry/capture.md`
3. Classify non-empty capture content through a provider
4. Append semantic, episodic, and procedural entries into memory files
5. Archive processed captures after successful writes

## Environment

Set these variables before running:

```bash
export OPENAI_API_KEY="your_api_key"
export FOUNDRY_MEMORY_MODEL="gpt-4o-mini"
```

`FOUNDRY_MEMORY_MODEL` is optional. It defaults to `gpt-4o-mini`.

## Build

```bash
go build -o foundry ./cmd/foundry-memory
```

## Run

```bash
./foundry sync --memory
```

To point at an explicit project capture file:

```bash
./foundry sync --memory --project-capture /absolute/path/to/capture.md
```

## Test

```bash
GOCACHE="$(pwd)/.cache/go-build" GOMODCACHE="$(pwd)/.cache/gomod" go test ./...
```
