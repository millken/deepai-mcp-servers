# deepai-mcp-servers

Standalone MCP servers extracted from [deepai](https://github.com/millken/deepai), packaged as a single multi-subcommand binary `deepai-mcp`.

## Build & Install

```bash
make install
```

## Usage in `.mcp.json`

```json
{
  "mcpServers": {
    "docx": {
      "command": "deepai-mcp",
      "args": ["docx"]
    },
    "figma": {
      "command": "deepai-mcp",
      "args": ["figma"]
    }
  }
}
```
