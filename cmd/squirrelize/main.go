package main

import (
	"errors"
	"fmt"
	"io"
	"math/rand"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"github.com/Floodnut/squirrelize/internal/engine"
	githook "github.com/Floodnut/squirrelize/internal/git"
)

var version = "dev"

func main() {
	if err := run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, "squirrelize:", err)
		os.Exit(1)
	}
}

func run(args []string, stdin io.Reader, stdout, stderr io.Writer) error {
	var err error
	var style engine.Style
	args, style, err = parseGlobalOptions(args)
	if err != nil {
		return err
	}

	if len(args) == 0 {
		data, err := io.ReadAll(stdin)
		if err != nil {
			return err
		}
		fmt.Fprint(stdout, engine.SquirrelizeLinesWithStyle(string(data), style))
		return nil
	}

	switch args[0] {
	case "file":
		return runFile(args[1:], stdout, style)
	case "install":
		return runInstall(args[1:])
	case "uninstall":
		return runUninstall(args[1:])
	case "random":
		return runRandom(args[1:], stdout, style)
	case "doctor":
		return runDoctor(stdout)
	case "version":
		fmt.Fprintf(stdout, "squirrelize %s\n", version)
		return nil
	case "completion":
		return runCompletion(args[1:], stdout)
	case "-h", "--help", "help":
		printUsage(stdout)
		return nil
	default:
		if len(args) != 1 {
			return errors.New("direct string mode accepts exactly one argument")
		}
		fmt.Fprintln(stdout, engine.SquirrelizeLineWithStyle(args[0], style))
		return nil
	}
}

func runFile(args []string, stdout io.Writer, style engine.Style) error {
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
	result := engine.SquirrelizeLinesWithStyle(string(data), style)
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

func runRandom(args []string, stdout io.Writer, style engine.Style) error {
	count := 1
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--count":
			if i+1 >= len(args) {
				return errors.New("usage: squirrelize random [--count n]")
			}
			n, err := strconv.Atoi(args[i+1])
			if err != nil || n < 1 {
				return errors.New("--count must be a positive integer")
			}
			count = n
			i++
		default:
			return errors.New("usage: squirrelize random [--count n]")
		}
	}

	samples := []string{
		"DNS",
		"Kubernetes",
		"Deploy complete",
		"배포 완료",
		"배포가 끝났다",
		"Ship it",
	}
	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	for i := 0; i < count; i++ {
		fmt.Fprintln(stdout, engine.SquirrelizeLineWithStyle(samples[rng.Intn(len(samples))], style))
	}
	return nil
}

func runDoctor(stdout io.Writer) error {
	fmt.Fprintln(stdout, "squirrelize: ok")
	fmt.Fprintf(stdout, "version: %s\n", version)

	if _, err := exec.LookPath("squirrelize"); err == nil {
		fmt.Fprintln(stdout, "PATH: ok")
	} else {
		fmt.Fprintln(stdout, "PATH: squirrelize not found")
	}

	installed, err := githook.CommitMsgHookInstalled(".")
	if err == nil {
		fmt.Fprintln(stdout, "git repository: ok")
		if installed {
			fmt.Fprintln(stdout, "commit-msg hook: installed")
		} else {
			fmt.Fprintln(stdout, "commit-msg hook: not installed")
		}
	} else if errors.Is(err, githook.ErrNotGitRepository) {
		fmt.Fprintln(stdout, "git repository: not found")
		fmt.Fprintln(stdout, "commit-msg hook: skipped")
	} else {
		return err
	}

	return nil
}

func runCompletion(args []string, stdout io.Writer) error {
	if len(args) != 1 || args[0] != "zsh" {
		return errors.New("usage: squirrelize completion zsh")
	}

	fmt.Fprint(stdout, zshCompletion)
	return nil
}

func parseGlobalOptions(args []string) ([]string, engine.Style, error) {
	style := engine.StyleClassic
	rest := make([]string, 0, len(args))
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "--style":
			if i+1 >= len(args) {
				return nil, "", errors.New("--style requires a value")
			}
			parsed, err := engine.ParseStyle(args[i+1])
			if err != nil {
				return nil, "", err
			}
			style = parsed
			i++
		case strings.HasPrefix(arg, "--style="):
			parsed, err := engine.ParseStyle(strings.TrimPrefix(arg, "--style="))
			if err != nil {
				return nil, "", err
			}
			style = parsed
		default:
			rest = append(rest, arg)
		}
	}
	return rest, style, nil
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
  squirrelize [--style classic|cute|chaos] "배포 완료"
  squirrelize [--style classic|cute|chaos] < input.txt
  squirrelize [--style classic|cute|chaos] file README.md [--write]
  squirrelize install git-hook [--force]
  squirrelize uninstall git-hook
  squirrelize random [--count n]
  squirrelize doctor
  squirrelize version
  squirrelize completion zsh
`)
}

const zshCompletion = `#compdef squirrelize

_squirrelize() {
  local -a commands
  commands=(
    'file:transform a file'
    'install:install integrations'
    'uninstall:uninstall integrations'
    'random:print random squirrelized samples'
    'doctor:check local squirrelize setup'
    'version:print version'
    'completion:print shell completion'
    'help:print help'
  )

  _arguments \
    '--style[choose squirrelize style]:style:(classic cute chaos)' \
    '1:command:->command' \
    '*::arg:->args'

  case $state in
    command)
      _describe 'command' commands
      ;;
    args)
      case $words[2] in
        file)
          _files
          ;;
        install|uninstall)
          _values 'target' 'git-hook'
          ;;
        completion)
          _values 'shell' 'zsh'
          ;;
      esac
      ;;
  esac
}

_squirrelize "$@"
`
