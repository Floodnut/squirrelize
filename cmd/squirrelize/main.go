package main

import (
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/Floodnut/squirrelize/internal/engine"
	githook "github.com/Floodnut/squirrelize/internal/git"
)

func main() {
	if err := run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, "squirrelize:", err)
		os.Exit(1)
	}
}

func run(args []string, stdin io.Reader, stdout, stderr io.Writer) error {
	if len(args) == 0 {
		data, err := io.ReadAll(stdin)
		if err != nil {
			return err
		}
		fmt.Fprint(stdout, engine.SquirrelizeLines(string(data)))
		return nil
	}

	switch args[0] {
	case "file":
		return runFile(args[1:], stdout)
	case "install":
		return runInstall(args[1:])
	case "uninstall":
		return runUninstall(args[1:])
	case "-h", "--help", "help":
		printUsage(stdout)
		return nil
	default:
		fmt.Fprintln(stdout, engine.SquirrelizeLine(args[0]))
		return nil
	}
}

func runFile(args []string, stdout io.Writer) error {
	path, write, err := parseFileArgs(args)
	if err != nil {
		return err
	}
	if path == "" {
		return errors.New("usage: squirrelize file <path> [--write]")
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	result := engine.SquirrelizeLines(string(data))
	if write {
		return os.WriteFile(path, []byte(result), 0o644)
	}
	fmt.Fprint(stdout, result)
	return nil
}

func runInstall(args []string) error {
	target, force, err := parseTargetWithForce(args)
	if err != nil {
		return err
	}
	if target != "git-hook" {
		return errors.New("usage: squirrelize install git-hook [--force]")
	}
	return githook.InstallCommitMsgHook(".", force)
}

func runUninstall(args []string) error {
	target, _, err := parseTargetWithForce(args)
	if err != nil {
		return err
	}
	if target != "git-hook" {
		return errors.New("usage: squirrelize uninstall git-hook")
	}
	return githook.UninstallCommitMsgHook(".")
}

func parseFileArgs(args []string) (string, bool, error) {
	var path string
	var write bool
	for _, arg := range args {
		switch arg {
		case "--write":
			write = true
		default:
			if path != "" {
				return "", false, errors.New("usage: squirrelize file <path> [--write]")
			}
			path = arg
		}
	}
	return path, write, nil
}

func parseTargetWithForce(args []string) (string, bool, error) {
	var target string
	var force bool
	for _, arg := range args {
		switch arg {
		case "--force":
			force = true
		default:
			if target != "" {
				return "", false, errors.New("too many arguments")
			}
			target = arg
		}
	}
	return target, force, nil
}

func printUsage(w io.Writer) {
	fmt.Fprint(w, `Usage:
  squirrelize "배포 완료"
  squirrelize < input.txt
  squirrelize file README.md [--write]
  squirrelize install git-hook [--force]
  squirrelize uninstall git-hook
`)
}
