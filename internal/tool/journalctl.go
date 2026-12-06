package tool

import (
	"context"
	"fmt"
	"strconv"

	"github.com/google/jsonschema-go/jsonschema"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const (
	defaultJournalLines = 100
	maxJournalLines     = 1000
	maxCommandBytes     = 64 << 10
)

// JournalctlToolDescription is the MCP description for the journalctl tool.
const JournalctlToolDescription = `Run journalctl with a closed set of arguments (no shell, no journal-modifying flags). ` +
	`Always passes --no-pager. lines defaults to 100 and must be 1..1000. ` +
	`On success or non-zero exit the first line is [journalctl exit=<code> truncated=<bool>] followed by the captured output, capped at 64KiB.`

type JournalctlArgs struct {
	Unit     string `json:"unit,omitempty" jsonschema:"concrete systemd unit name, for example nginx.service"`
	Lines    *int   `json:"lines,omitempty" jsonschema:"number of lines, from 1 to 1000; default 100"`
	Since    string `json:"since,omitempty" jsonschema:"journalctl --since value, such as 1 hour ago or an RFC3339 timestamp"`
	Until    string `json:"until,omitempty" jsonschema:"journalctl --until value"`
	Priority string `json:"priority,omitempty" jsonschema:"one of emerg, alert, crit, err, warning, notice, info, debug"`
	Grep     string `json:"grep,omitempty" jsonschema:"fixed text passed as a single --grep argument"`
	Boot     bool   `json:"boot,omitempty" jsonschema:"if true, limit to the current boot (--boot)"`
}

var journalPriorities = map[string]struct{}{
	"emerg": {}, "alert": {}, "crit": {}, "err": {},
	"warning": {}, "notice": {}, "info": {}, "debug": {},
}

func buildJournalctlArgs(args JournalctlArgs) ([]string, error) {
	lines := defaultJournalLines
	if args.Lines != nil {
		lines = *args.Lines
		if lines < 1 || lines > maxJournalLines {
			return nil, fmt.Errorf("lines must be between 1 and %d", maxJournalLines)
		}
	}
	argv := []string{"--no-pager", "--lines=" + strconv.Itoa(lines)}
	if args.Unit != "" {
		if !validUnit(args.Unit) {
			return nil, fmt.Errorf("invalid unit name")
		}
		argv = append(argv, "--unit="+args.Unit)
	}
	if args.Since != "" {
		if !validTimeText(args.Since) {
			return nil, fmt.Errorf("invalid since")
		}
		argv = append(argv, "--since="+args.Since)
	}
	if args.Until != "" {
		if !validTimeText(args.Until) {
			return nil, fmt.Errorf("invalid until")
		}
		argv = append(argv, "--until="+args.Until)
	}
	if args.Priority != "" {
		if _, ok := journalPriorities[args.Priority]; !ok {
			return nil, fmt.Errorf("invalid priority")
		}
		argv = append(argv, "--priority="+args.Priority)
	}
	if args.Grep != "" {
		if !validGrep(args.Grep) {
			return nil, fmt.Errorf("invalid grep")
		}
		argv = append(argv, "--grep="+args.Grep)
	}
	if args.Boot {
		argv = append(argv, "--boot")
	}
	return argv, nil
}

func Journalctl(ctx context.Context, _ *mcp.CallToolRequest, args JournalctlArgs) (*mcp.CallToolResult, any, error) {
	argv, err := buildJournalctlArgs(args)
	if err != nil {
		return toolError(err.Error()), nil, nil
	}
	stdout, stderr, exitCode, err := commandRunner.Run(ctx, "journalctl", argv)
	if err != nil {
		return toolError(err.Error()), nil, nil
	}
	text := capCommandOutput(func(truncated bool) string {
		return fmt.Sprintf("[journalctl exit=%d truncated=%t]", exitCode, truncated)
	}, joinOutput(stdout, stderr))
	return textResult(text, false), nil, nil
}

func AddJournalctlTool(server *mcp.Server) {
	schema, err := jsonschema.For[JournalctlArgs](nil)
	if err != nil {
		panic(err)
	}
	schema.Properties["priority"].Enum = []any{
		"emerg", "alert", "crit", "err", "warning", "notice", "info", "debug",
	}
	mcp.AddTool(server, &mcp.Tool{
		Name:        "journalctl",
		Description: JournalctlToolDescription,
		InputSchema: schema,
	}, Journalctl)
}
