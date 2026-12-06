package tool

import (
	"context"
	"fmt"
	"slices"

	"github.com/google/jsonschema-go/jsonschema"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// SystemctlToolDescription is the MCP description for the systemctl tool.
const SystemctlToolDescription = `Run read-only systemctl commands with --no-pager. No shell. ` +
	`Commands: status, list-units, list-unit-files, is-active, is-enabled. ` +
	`start, stop, restart, reload and any other command are rejected and not executed. ` +
	`The first line is [systemctl command=<cmd> exit=<code> truncated=<bool>] followed by the captured output, capped at 64KiB.`

type SystemctlArgs struct {
	Command string `json:"command" jsonschema:"systemctl command"`
	Unit    string `json:"unit,omitempty" jsonschema:"concrete unit name; required except for list-units and list-unit-files"`
}

var systemctlCommands = map[string]bool{
	"list-units":      false,
	"list-unit-files": false,
	"status":          true,
	"is-active":       true,
	"is-enabled":      true,
}

func systemctlCommandNames() []any {
	names := make([]string, 0, len(systemctlCommands))
	for name := range systemctlCommands {
		names = append(names, name)
	}
	slices.Sort(names)
	out := make([]any, len(names))
	for i, name := range names {
		out[i] = name
	}
	return out
}

func buildSystemctlArgs(args SystemctlArgs) ([]string, error) {
	needsUnit, ok := systemctlCommands[args.Command]
	if !ok {
		return nil, fmt.Errorf("command not allowed")
	}
	if needsUnit {
		if args.Unit == "" {
			return nil, fmt.Errorf("unit is required")
		}
		if !validUnit(args.Unit) {
			return nil, fmt.Errorf("invalid unit name")
		}
	}
	argv := []string{"--no-pager", args.Command}
	if needsUnit {
		argv = append(argv, args.Unit)
	}
	return argv, nil
}

func Systemctl(ctx context.Context, _ *mcp.CallToolRequest, args SystemctlArgs) (*mcp.CallToolResult, any, error) {
	if _, ok := systemctlCommands[args.Command]; !ok {
		return toolError("command not allowed"), nil, nil
	}
	argv, err := buildSystemctlArgs(args)
	if err != nil {
		return toolError(err.Error()), nil, nil
	}
	stdout, stderr, exitCode, err := commandRunner.Run(ctx, "systemctl", argv)
	if err != nil {
		return toolError(err.Error()), nil, nil
	}
	text := capCommandOutput(func(truncated bool) string {
		return fmt.Sprintf("[systemctl command=%s exit=%d truncated=%t]", args.Command, exitCode, truncated)
	}, joinOutput(stdout, stderr))
	return textResult(text, false), nil, nil
}

func AddSystemctlTool(server *mcp.Server) {
	schema, err := jsonschema.For[SystemctlArgs](nil)
	if err != nil {
		panic(err)
	}
	schema.Properties["command"].Enum = systemctlCommandNames()
	mcp.AddTool(server, &mcp.Tool{
		Name:        "systemctl",
		Description: SystemctlToolDescription,
		InputSchema: schema,
	}, Systemctl)
}
