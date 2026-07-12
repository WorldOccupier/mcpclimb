# mcpclimb

An MCP server that provides IFSC climbing competition data via in-memory SQLite, powered by [merged.csv](./merged.csv).

## Tools

| Tool | Description |
|------|-------------|
| `get_latest_winner` | Returns the gold medalist (rank=1) of the most recent climbing competition |
| `get_latest_event_date` | Returns the start date of the most recent climbing competition |
| `get_top_winners` | Returns the top 10 climbers with the most competition wins |

## Data

The server uses IFSC (International Federation of Sport Climbing) competition data from `merged.csv`, loaded into an in-memory SQLite database on startup.

## Adding to OpenCode

Add the following to your `opencode.json`:

```jsonc
{
  "$schema": "https://opencode.ai/config.json",
  "mcp": {
    "mcpclimb": {
      "type": "local",
      "command": ["go", "run", "."],
      "cwd": "/path/to/mcpclimb"
    }
  }
}
```

Replace `/path/to/mcpclimb` with the absolute path to this directory.
