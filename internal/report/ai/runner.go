package ai

import (
	"context"
	"os/exec"
	"strings"
)

type CommandRunner interface {
	CombinedOutput(ctx context.Context, name string, args ...string) ([]byte, error)
	RunWithInput(ctx context.Context, input string, name string, args ...string) ([]byte, error)
}

type defaultRunner struct{}

func (defaultRunner) CombinedOutput(ctx context.Context, name string, args ...string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, name, args...)
	return cmd.CombinedOutput()
}

func (defaultRunner) RunWithInput(ctx context.Context, input string, name string, args ...string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Stdin = strings.NewReader(input)
	return cmd.CombinedOutput()
}

func checkBinary(runner CommandRunner, ctx context.Context, name string) error {
	_, err := runner.CombinedOutput(ctx, name, "--version")
	if err != nil {
		_, err = runner.CombinedOutput(ctx, name, "--help")
	}
	return err
}
