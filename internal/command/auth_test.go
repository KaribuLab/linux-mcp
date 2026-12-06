package command

import (
	"bytes"
	"strings"
	"testing"
)

func TestAuthHelpShowsControlFlag(t *testing.T) {
	root := newRootCmd()
	var buf bytes.Buffer
	root.SetOut(&buf)
	root.SetErr(&buf)
	root.SetArgs([]string{"auth", "--help"})
	if err := root.Execute(); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(buf.String(), "--control") {
		t.Fatalf("help advertises --control; auth stays read-only:\n%s", buf.String())
	}
}
