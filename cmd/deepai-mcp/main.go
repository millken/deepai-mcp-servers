package main

import (
	"fmt"
	"os"

	"github.com/mark3labs/mcp-go/server"
	"github.com/millken/deepai-mcp-servers/internal/docxtool"
	"github.com/millken/deepai-mcp-servers/internal/figmatool"
	"github.com/millken/deepai-mcp-servers/internal/tooltype"
)

const version = "0.1.0"

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}

	sub := os.Args[1]
	var (
		name  string
		tools []tooltype.Tool
	)

	switch sub {
	case "docx":
		name = "deepai-mcp-docx"
		tools = docxtool.DocxTools()
	case "figma":
		name = "deepai-mcp-figma"
		tools = []tooltype.Tool{figmatool.FigmaTool()}
	case "-h", "--help", "help":
		usage()
		return
	default:
		fmt.Fprintf(os.Stderr, "unknown subcommand %q\n\n", sub)
		usage()
		os.Exit(2)
	}

	s := server.NewMCPServer(name, version, server.WithToolCapabilities(false))
	if err := tooltype.RegisterMCPTools(s, tools...); err != nil {
		fmt.Fprintf(os.Stderr, "register tools: %v\n", err)
		os.Exit(1)
	}
	if err := server.ServeStdio(s); err != nil {
		fmt.Fprintf(os.Stderr, "serve stdio: %v\n", err)
		os.Exit(1)
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, `Usage: deepai-mcp <subcommand>

Subcommands:
  docx    Serve Word (.docx) read/edit/format/write tools over MCP stdio
  figma   Serve Figma Desktop plugin bridge tool over MCP stdio`)
}
