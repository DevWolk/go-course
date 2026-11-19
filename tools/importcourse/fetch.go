package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// source is an upstream repository pinned to one commit.
type source struct {
	Repo   string   `json:"repo"`
	Commit string   `json:"commit"`
	Paths  []string `json:"paths,omitempty"` // checked out alone when set
}

func readSources(name string) (map[string]source, error) {
	data, err := readFile(name)
	if err != nil {
		return nil, err
	}

	sources := map[string]source{}
	if err := json.Unmarshal(data, &sources); err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}

	return sources, nil
}

// fetchAll checks out every source at its commit below root. A checkout that
// is already at the commit is left alone.
func fetchAll(ctx context.Context, root string, sources map[string]source) error {
	for name, s := range sources {
		if err := fetch(ctx, filepath.Join(root, name), s); err != nil {
			return fmt.Errorf("fetch %s: %w", name, err)
		}
	}

	return nil
}

func fetch(ctx context.Context, dir string, s source) error {
	if head, err := git(ctx, dir, "rev-parse", "HEAD"); err == nil && head == s.Commit {
		return nil
	}

	if err := os.RemoveAll(dir); err != nil {
		return err
	}

	if err := os.MkdirAll(dir, 0o750); err != nil {
		return err
	}

	steps := [][]string{{"init", "-q"}, {"remote", "add", "origin", s.Repo}}
	fetchArgs := []string{"fetch", "-q", "--depth", "1", "origin", s.Commit}

	if len(s.Paths) > 0 {
		steps = append(steps, append([]string{"sparse-checkout", "set"}, s.Paths...))
		fetchArgs = []string{"fetch", "-q", "--depth", "1", "--filter=blob:none", "origin", s.Commit}
	}

	steps = append(steps, fetchArgs, []string{"checkout", "-q", "FETCH_HEAD"})

	for _, args := range steps {
		if _, err := git(ctx, dir, args...); err != nil {
			return err
		}
	}

	return nil
}

func git(ctx context.Context, dir string, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, "git", args...) //nolint:gosec // G204: git with arguments from sources.json
	cmd.Dir = dir

	var stderr bytes.Buffer

	cmd.Stderr = &stderr

	out, err := cmd.Output()
	if err != nil {
		return "", errors.New("git " + strings.Join(args, " ") + ": " + strings.TrimSpace(stderr.String()))
	}

	return strings.TrimSpace(string(out)), nil
}
