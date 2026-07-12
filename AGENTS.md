# mcpclimb

MCP server that provides IFSC climbing competition data via an in-memory SQLite database.

## Architecture

main.go — entrypoint, initializes DB and starts MCP server
server.go — MCP tool registration (get_latest_winner, get_latest_event_date, get_top_winners)
dbhandler/dbhandler.go — SQLite DB layer: creates table, imports CSV, runs queries
input.go / output.go — MCP tool input/output types
merged.csv — IFSC competition dataset

## Commands

make build — build binary
make run — run server
make lint — run golangci-lint
make fmt — format with gofmt
make clean — remove binary
make all — fmt → lint → build

## Conventions

- No comments in code
- Follow existing patterns in server.go for new MCP tools
- Use dbhandler for all database operations
