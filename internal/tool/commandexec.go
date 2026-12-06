package tool

import (
	"bytes"
	"context"
	"errors"
	"os/exec"
)

// Runner executes a single host binary. name is the executable, args is the
// argv after it. A non-zero exit is reported in exitCode with a nil error.
type Runner interface {
	Run(ctx context.Context, name string, args []string) (stdout, stderr string, exitCode int, err error)
}

type execRunner struct{}

func (execRunner) Run(ctx context.Context, name string, args []string) (string, string, int, error) {
	cmd := exec.CommandContext(ctx, name, args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	if err == nil {
		return stdout.String(), stderr.String(), 0, nil
	}
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		return stdout.String(), stderr.String(), exitErr.ExitCode(), nil
	}
	return stdout.String(), stderr.String(), -1, err
}

// commandRunner is the process-wide executor. Tests replace it.
var commandRunner Runner = execRunner{}
