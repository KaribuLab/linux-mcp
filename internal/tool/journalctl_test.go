package tool

import (
	"context"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type fakeRunner struct {
	stdout string
	stderr string
	exit   int
	err    error
	calls  int
	name   string
	args   []string
}

func (f *fakeRunner) Run(_ context.Context, name string, args []string) (string, string, int, error) {
	f.calls++
	f.name = name
	f.args = append([]string(nil), args...)
	return f.stdout, f.stderr, f.exit, f.err
}

func useRunner(t *testing.T, runner Runner) {
	t.Helper()
	previous := commandRunner
	commandRunner = runner
	t.Cleanup(func() { commandRunner = previous })
}

func TestBuildJournalctlArgs(t *testing.T) {
	lines := 20
	argv, err := buildJournalctlArgs(JournalctlArgs{
		Unit: "nginx.service", Lines: &lines, Since: "1 hour ago",
		Until: "today", Priority: "err", Grep: "timeout", Boot: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	got := strings.Join(argv, " ")
	want := "--no-pager --lines=20 --unit=nginx.service --since=1 hour ago --until=today --priority=err --grep=timeout --boot"
	if got != want {
		t.Fatalf("argv = %q, want %q", got, want)
	}
	for _, forbidden := range []string{"--vacuum", "--rotate", "--flush", "--file", "--directory", "--root"} {
		if strings.Contains(got, forbidden) {
			t.Fatalf("argv contains %s", forbidden)
		}
	}
}

func TestBuildJournalctlArgsDefaultLines(t *testing.T) {
	argv, err := buildJournalctlArgs(JournalctlArgs{})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(argv, " ") != "--no-pager --lines=100" {
		t.Fatalf("argv = %v", argv)
	}
}

func TestBuildJournalctlArgsRejectsBadInput(t *testing.T) {
	badLine := 1001
	zero := 0
	cases := []JournalctlArgs{
		{Lines: &badLine},
		{Lines: &zero},
		{Unit: "foo@.service"},
		{Unit: "nginx.service;rm"},
		{Since: "1 hour ago; reboot"},
		{Grep: "a|b"},
		{Priority: "fatal"},
	}
	runner := &fakeRunner{}
	useRunner(t, runner)
	for _, args := range cases {
		if _, err := buildJournalctlArgs(args); err == nil {
			t.Errorf("accepted %+v", args)
		}
		if _, _, err := Journalctl(context.Background(), nil, args); err != nil {
			t.Fatal(err)
		}
	}
	if runner.calls != 0 {
		t.Fatalf("runner calls = %d, want 0", runner.calls)
	}
}

func TestJournalctlTruncatesAndKeepsExit(t *testing.T) {
	runner := &fakeRunner{stdout: strings.Repeat("x", maxCommandBytes), exit: 1}
	useRunner(t, runner)
	result, _, err := Journalctl(context.Background(), nil, JournalctlArgs{})
	if err != nil {
		t.Fatal(err)
	}
	text := result.Content[0].(*mcp.TextContent).Text
	if len(text) > maxCommandBytes {
		t.Fatalf("len = %d, want <= %d", len(text), maxCommandBytes)
	}
	if !strings.HasPrefix(text, "[journalctl exit=1 truncated=true]") {
		t.Fatalf("header = %q", text[:80])
	}
	if runner.calls != 1 || runner.name != "journalctl" {
		t.Fatalf("runner = %+v", runner)
	}
}
