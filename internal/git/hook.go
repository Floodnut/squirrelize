package git

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const HookName = "commit-msg"

var (
	ErrNotGitRepository = errors.New("not a git repository")
	ErrHookExists       = errors.New("commit-msg hook already exists")
)

func InstallCommitMsgHook(repoPath string, force bool) error {
	gitDir, err := findGitDir(repoPath)
	if err != nil {
		return err
	}

	hooksDir := filepath.Join(gitDir, "hooks")
	if err := os.MkdirAll(hooksDir, 0o755); err != nil {
		return err
	}

	hookPath := filepath.Join(hooksDir, HookName)
	if _, err := os.Stat(hookPath); err == nil && !force {
		return ErrHookExists
	} else if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}

	content := `#!/bin/sh
set -eu

squirrelize file "$1" --write
`
	if err := os.WriteFile(hookPath, []byte(content), 0o755); err != nil {
		return err
	}

	return nil
}

func UninstallCommitMsgHook(repoPath string) error {
	gitDir, err := findGitDir(repoPath)
	if err != nil {
		return err
	}

	hookPath := filepath.Join(gitDir, "hooks", HookName)
	if err := os.Remove(hookPath); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}

	return nil
}

func CommitMsgHookInstalled(repoPath string) (bool, error) {
	gitDir, err := findGitDir(repoPath)
	if err != nil {
		return false, err
	}

	hookPath := filepath.Join(gitDir, "hooks", HookName)
	if _, err := os.Stat(hookPath); err == nil {
		return true, nil
	} else if errors.Is(err, os.ErrNotExist) {
		return false, nil
	} else {
		return false, err
	}
}

func findGitDir(start string) (string, error) {
	dir, err := filepath.Abs(start)
	if err != nil {
		return "", err
	}

	for {
		candidate := filepath.Join(dir, ".git")
		info, err := os.Stat(candidate)
		if err == nil {
			if info.IsDir() {
				return candidate, nil
			}
			data, err := os.ReadFile(candidate)
			if err != nil {
				return "", err
			}
			return resolveGitFile(dir, string(data))
		}
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			return "", err
		}

		parent := filepath.Dir(dir)
		if parent == dir {
			return "", ErrNotGitRepository
		}
		dir = parent
	}
}

func resolveGitFile(repoDir, content string) (string, error) {
	const prefix = "gitdir:"
	content = strings.TrimSpace(content)
	if !strings.HasPrefix(content, prefix) {
		return "", fmt.Errorf("unsupported .git file format")
	}

	gitDir := strings.TrimSpace(strings.TrimPrefix(content, prefix))
	if !filepath.IsAbs(gitDir) {
		gitDir = filepath.Join(repoDir, gitDir)
	}
	return filepath.Clean(gitDir), nil
}
