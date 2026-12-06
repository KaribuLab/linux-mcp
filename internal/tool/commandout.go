package tool

import (
	"strings"
	"unicode/utf8"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func toolError(text string) *mcp.CallToolResult {
	return textResult(text, true)
}

func textResult(text string, isError bool) *mcp.CallToolResult {
	return &mcp.CallToolResult{
		Content: []mcp.Content{&mcp.TextContent{Text: text}},
		IsError: isError,
	}
}

func joinOutput(stdout, stderr string) string {
	if stderr == "" {
		return stdout
	}
	if stdout == "" {
		return stderr
	}
	if strings.HasSuffix(stdout, "\n") {
		return stdout + stderr
	}
	return stdout + "\n" + stderr
}

// capCommandOutput keeps header plus body within maxCommandBytes.
func capCommandOutput(header func(truncated bool) string, body string) string {
	plain := header(false) + "\n" + body
	if len(plain) <= maxCommandBytes {
		return plain
	}
	head := header(true)
	budget := maxCommandBytes - len(head) - 1
	if budget < 0 {
		budget = 0
	}
	if len(body) > budget {
		body = body[:budget]
		for len(body) > 0 && !utf8.ValidString(body) {
			body = body[:len(body)-1]
		}
	}
	return head + "\n" + body
}
