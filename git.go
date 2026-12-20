package main

import (
	"bytes"
	"context"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

const gitTimeout = 5 * time.Second

// getCommitCount returns the total commit count via `git -C <root> rev-list --count HEAD`.
// If git is unavailable, the directory is not a git repo, or the command times out,
// it silently returns 0 without error.
func getCommitCount(root string) int {
	ctx, cancel := context.WithTimeout(context.Background(), gitTimeout)
	defer cancel()

	cmd := exec.CommandContext(ctx, "git", "-C", root, "rev-list", "--count", "HEAD")
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = nil
	if err := cmd.Run(); err != nil {
		return 0
	}
	n, err := strconv.Atoi(strings.TrimSpace(out.String()))
	if err != nil || n < 0 {
		return 0
	}
	return n
}
