package docker

import (
	"context"
	"os/exec"
	"sync"
	"time"
)

type ComposeAction string

const (
	ActionUp       ComposeAction = "up"
	ActionDown     ComposeAction = "down"
	ActionPull     ComposeAction = "pull"
	ActionRestart  ComposeAction = "restart"
	ActionRecreate ComposeAction = "recreate"
)

type ComposeResult struct {
	StackName string
	Action    ComposeAction
	Output    string
	Err       error
	Duration  time.Duration
}

type ComposeClient struct {
	binary string
	locks  sync.Map // per-stack mutex
}

func NewComposeClient() *ComposeClient {
	return &ComposeClient{binary: "docker"}
}

func (c *ComposeClient) Run(ctx context.Context, dir string, action ComposeAction) ComposeResult {
	start := time.Now()

	// Per-stack mutex
	mu, _ := c.locks.LoadOrStore(dir, &sync.Mutex{})
	mu.(*sync.Mutex).Lock()
	defer mu.(*sync.Mutex).Unlock()

	args := []string{"compose"}

	switch action {
	case ActionUp:
		args = append(args, "up", "-d")
	case ActionDown:
		args = append(args, "down")
	case ActionPull:
		args = append(args, "pull")
	case ActionRestart:
		args = append(args, "restart")
	case ActionRecreate:
		args = append(args, "pull")
		cmd := exec.CommandContext(ctx, c.binary, args...)
		cmd.Dir = dir
		cmd.CombinedOutput()
		args = []string{"compose", "up", "-d", "--force-recreate"}
	}

	cmd := exec.CommandContext(ctx, c.binary, args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()

	return ComposeResult{
		Action:   action,
		Output:   string(out),
		Err:      err,
		Duration: time.Since(start),
	}
}

func (c *ComposeClient) Ps(ctx context.Context, dir string) (string, error) {
	cmd := exec.CommandContext(ctx, c.binary, "compose", "ps", "--format", "json")
	cmd.Dir = dir
	out, err := cmd.Output()
	return string(out), err
}

func (c *ComposeClient) Validate(ctx context.Context, dir string) error {
	cmd := exec.CommandContext(ctx, c.binary, "compose", "config", "--quiet")
	cmd.Dir = dir
	return cmd.Run()
}
