package tooltype

import (
	"context"
	"encoding/json"
	"fmt"
	"unicode/utf8"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

// CallStatus mirrors deepai's tool execution outcome status.
type CallStatus string

const (
	CallStatusCompleted CallStatus = "completed"
	CallStatusFailed    CallStatus = "failed"
)

// ToolCall represents a single invocation request for a tool.
type ToolCall struct {
	ID        string         `json:"id"`
	Name      string         `json:"name"`
	Arguments map[string]any `json:"arguments,omitempty"`
	Status    CallStatus     `json:"status"`
}

// ToolResult stores the normalized outcome of a tool execution.
type ToolResult struct {
	CallID   string         `json:"call_id"`
	ToolName string         `json:"tool_name"`
	Status   CallStatus     `json:"status"`
	Content  string         `json:"content,omitempty"`
	Data     map[string]any `json:"data,omitempty"`
	Error    string         `json:"error,omitempty"`
}

// ToolHandler executes a tool call and returns a normalized result payload.
type ToolHandler func(ctx context.Context, call ToolCall) (ToolResult, error)

// Tool describes a callable tool exposed by an MCP server.
type Tool struct {
	Name         string
	Description  string
	InputSchema  map[string]any
	Groups       []string
	Handler      ToolHandler
	ParallelSafe bool
}

// TruncateBytes cuts s to at most n bytes without splitting a multi-byte rune.
func TruncateBytes(s string, n int) string {
	if n <= 0 {
		return ""
	}
	if len(s) <= n {
		return s
	}
	for n > 0 && !utf8.RuneStart(s[n]) {
		n--
	}
	return s[:n]
}

// RegisterMCPTools registers one or more Tool definitions onto an mcp-go server.
func RegisterMCPTools(s *server.MCPServer, tools ...Tool) error {
	for _, t := range tools {
		tool := t
		rawSchema, err := json.Marshal(tool.InputSchema)
		if err != nil {
			return fmt.Errorf("marshal input schema for %s: %w", tool.Name, err)
		}
		mcpTool := mcp.NewToolWithRawSchema(tool.Name, tool.Description, rawSchema)
		s.AddTool(mcpTool, func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			args := req.GetArguments()
			if args == nil {
				args = map[string]any{}
			}
			res, err := tool.Handler(ctx, ToolCall{
				Name:      tool.Name,
				Arguments: args,
			})
			if err != nil {
				return mcp.NewToolResultError(err.Error()), nil
			}
			if res.Status == CallStatusFailed || res.Error != "" {
				msg := res.Error
				if msg == "" {
					msg = res.Content
				}
				return mcp.NewToolResultError(msg), nil
			}
			return mcp.NewToolResultText(res.Content), nil
		})
	}
	return nil
}
