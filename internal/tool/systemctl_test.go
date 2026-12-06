package tool

import (
	"context"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func TestSystemctlRejectsMutations(t *testing.T) {
	runner := &fakeRunner{stdout: "ok\n"}
	useRunner(t, runner)

	for _, command := range []string{"daemon-reload", "start", "stop", "restart", "reload", "enable"} {
		if _, _, err := Systemctl(context.Background(), nil, SystemctlArgs{Command: command, Unit: "nginx.service"}); err != nil {
			t.Fatal(err)
		}
	}
	if _, _, err := Systemctl(context.Background(), nil, SystemctlArgs{Command: "status"}); err != nil {
		t.Fatal(err)
	}
	if runner.calls != 0 {
		t.Fatalf("rejected commands executed: %+v", runner.args)
	}
}

func TestSystemctlStatus(t *testing.T) {
	runner := &fakeRunner{stdout: "active\n"}
	useRunner(t, runner)

	result, _, err := Systemctl(context.Background(), nil, SystemctlArgs{Command: "status", Unit: "nginx.service"})
	if err != nil {
		t.Fatal(err)
	}
	if runner.calls != 1 || runner.name != "systemctl" {
		t.Fatalf("runner = %+v", runner)
	}
	if strings.Join(runner.args, " ") != "--no-pager status nginx.service" {
		t.Fatalf("argv = %v", runner.args)
	}
	text := result.Content[0].(*mcp.TextContent).Text
	if !strings.HasPrefix(text, "[systemctl command=status exit=0 truncated=false]") {
		t.Fatalf("header = %q", text)
	}
}

func TestSystemctlListDoesNotNeedUnit(t *testing.T) {
	runner := &fakeRunner{}
	useRunner(t, runner)
	if _, _, err := Systemctl(context.Background(), nil, SystemctlArgs{Command: "list-units"}); err != nil {
		t.Fatal(err)
	}
	if strings.Join(runner.args, " ") != "--no-pager list-units" {
		t.Fatalf("argv = %v", runner.args)
	}
}
