package git

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestInstallCommitMsgHook(t *testing.T) {
	repo := t.TempDir()
	if err := os.Mkdir(filepath.Join(repo, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}

	if err := InstallCommitMsgHook(repo, false); err != nil {
		t.Fatalf("InstallCommitMsgHook() error = %v", err)
	}

	hookPath := filepath.Join(repo, ".git", "hooks", HookName)
	data, err := os.ReadFile(hookPath)
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}

	if got := string(data); got == "" || !strings.Contains(got, `squirrelize file "$1" --write`) {
		t.Fatalf("hook content = %q", got)
	}
}

func TestInstallCommitMsgHookExisting(t *testing.T) {
	repo := t.TempDir()
	hooksDir := filepath.Join(repo, ".git", "hooks")
	if err := os.MkdirAll(hooksDir, 0o755); err != nil {
		t.Fatal(err)
	}
	hookPath := filepath.Join(hooksDir, HookName)
	if err := os.WriteFile(hookPath, []byte("existing"), 0o755); err != nil {
		t.Fatal(err)
	}

	err := InstallCommitMsgHook(repo, false)
	if !errors.Is(err, ErrHookExists) {
		t.Fatalf("InstallCommitMsgHook() error = %v, want ErrHookExists", err)
	}
}

func TestInstallCommitMsgHookForce(t *testing.T) {
	repo := t.TempDir()
	hooksDir := filepath.Join(repo, ".git", "hooks")
	if err := os.MkdirAll(hooksDir, 0o755); err != nil {
		t.Fatal(err)
	}
	hookPath := filepath.Join(hooksDir, HookName)
	if err := os.WriteFile(hookPath, []byte("existing"), 0o755); err != nil {
		t.Fatal(err)
	}

	if err := InstallCommitMsgHook(repo, true); err != nil {
		t.Fatalf("InstallCommitMsgHook(force) error = %v", err)
	}

	data, err := os.ReadFile(hookPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) == "existing" {
		t.Fatal("expected hook to be overwritten")
	}
}

func TestUninstallCommitMsgHook(t *testing.T) {
	repo := t.TempDir()
	hooksDir := filepath.Join(repo, ".git", "hooks")
	if err := os.MkdirAll(hooksDir, 0o755); err != nil {
		t.Fatal(err)
	}
	hookPath := filepath.Join(hooksDir, HookName)
	if err := os.WriteFile(hookPath, []byte("hook"), 0o755); err != nil {
		t.Fatal(err)
	}

	if err := UninstallCommitMsgHook(repo); err != nil {
		t.Fatalf("UninstallCommitMsgHook() error = %v", err)
	}
	if _, err := os.Stat(hookPath); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("hook still exists or stat failed: %v", err)
	}
}

func TestInstallCommitMsgHookOutsideGitRepo(t *testing.T) {
	err := InstallCommitMsgHook(t.TempDir(), false)
	if !errors.Is(err, ErrNotGitRepository) {
		t.Fatalf("InstallCommitMsgHook() error = %v, want ErrNotGitRepository", err)
	}
}
