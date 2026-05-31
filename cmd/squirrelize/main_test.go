package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunDirectStringWithStyle(t *testing.T) {
	var stdout bytes.Buffer

	err := run([]string{"--style", "cute", "DNS!"}, strings.NewReader(""), &stdout, &bytes.Buffer{})
	if err != nil {
		t.Fatalf("run() error = %v", err)
	}

	if got, want := stdout.String(), "DNSquirrel~!\n"; got != want {
		t.Fatalf("stdout = %q, want %q", got, want)
	}
}

func TestRunFileWithStyleAndWrite(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "message.txt")
	if err := os.WriteFile(path, []byte("배포 완료."), 0o644); err != nil {
		t.Fatal(err)
	}

	err := run([]string{"file", path, "--write", "--style=chaos"}, strings.NewReader(""), &bytes.Buffer{}, &bytes.Buffer{})
	if err != nil {
		t.Fatalf("run() error = %v", err)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := string(data), "배포 완료 다람쥐!!!."; got != want {
		t.Fatalf("file = %q, want %q", got, want)
	}
}

func TestRunVersion(t *testing.T) {
	var stdout bytes.Buffer

	err := run([]string{"version"}, strings.NewReader(""), &stdout, &bytes.Buffer{})
	if err != nil {
		t.Fatalf("run() error = %v", err)
	}

	if got, want := stdout.String(), "squirrelize dev\n"; got != want {
		t.Fatalf("stdout = %q, want %q", got, want)
	}
}

func TestRunRandomCount(t *testing.T) {
	var stdout bytes.Buffer

	err := run([]string{"random", "--count", "3"}, strings.NewReader(""), &stdout, &bytes.Buffer{})
	if err != nil {
		t.Fatalf("run() error = %v", err)
	}

	lines := strings.Split(strings.TrimSpace(stdout.String()), "\n")
	if got, want := len(lines), 3; got != want {
		t.Fatalf("line count = %d, want %d", got, want)
	}
}

func TestRunCompletionZsh(t *testing.T) {
	var stdout bytes.Buffer

	err := run([]string{"completion", "zsh"}, strings.NewReader(""), &stdout, &bytes.Buffer{})
	if err != nil {
		t.Fatalf("run() error = %v", err)
	}

	if !strings.Contains(stdout.String(), "#compdef squirrelize") {
		t.Fatalf("completion output missing compdef: %q", stdout.String())
	}
}
