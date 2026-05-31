# squirrelize

![squirrelize main image](assets/squirrel.webp)

Squirrelize is a tiny CLI that automatically "squirrelizes" sentences, commit messages, and text files.

## Installation

Go 1.22 or later is required.

```sh
go install github.com/Floodnut/squirrelize/cmd/squirrelize@latest
```

Make sure your Go bin directory is in `PATH`.

```sh
export PATH="$PATH:$(go env GOPATH)/bin"
```

Install from source:

```sh
git clone https://github.com/Floodnut/squirrelize.git
cd squirrelize
go install ./cmd/squirrelize
```

Run locally without installing:

```sh
go run ./cmd/squirrelize "배포 완료"
```

## Usage

Transform a direct string:

```sh
squirrelize "배포 완료"
```

Output:

```txt
배포 완료 다람쥐
```

Transform stdin:

```sh
echo "DNS" | squirrelize
```

Output:

```txt
DNSquirrel
```

Transform a file. By default, the result is printed to stdout.

```sh
squirrelize file README.md
```

Overwrite the file in place:

```sh
squirrelize file README.md --write
```

Choose a style:

```sh
squirrelize --style cute "DNS!"
```

Output:

```txt
DNSquirrel~!
```

Available styles:

| Style | Behavior |
| --- | --- |
| `classic` | Uses the default squirrelize rules |
| `cute` | Adds `~` before trailing punctuation |
| `chaos` | Adds `!!!` before trailing punctuation |

Print random squirrelized samples:

```sh
squirrelize random --count 3
```

Check the local setup:

```sh
squirrelize doctor
```

Print the current version:

```sh
squirrelize version
```

Generate zsh completion:

```sh
squirrelize completion zsh > ~/.zsh/completions/_squirrelize
```

## Rules

| Condition | Transform | Example |
| --- | --- | --- |
| Ends with Korean `다` | Append `람쥐` | `배포가 끝났다` -> `배포가 끝났다람쥐` |
| Ends with English `s` or `S` | Append `quirrel` | `DNS` -> `DNSquirrel` |
| Everything else | Append ` 다람쥐` | `Deploy complete` -> `Deploy complete 다람쥐` |
| Already squirrelized | Leave unchanged | `DNSquirrel` -> `DNSquirrel` |
| Has trailing punctuation | Insert before punctuation | `배포 완료.` -> `배포 완료 다람쥐.` |

Empty lines and whitespace-only lines are preserved. Multiline input is transformed line by line.

## Git hook

Install a `commit-msg` hook in the current Git repository:

```sh
squirrelize install git-hook
```

If `.git/hooks/commit-msg` already exists, squirrelize fails instead of overwriting it. Use `--force` to overwrite it.

```sh
squirrelize install git-hook --force
```

Uninstall the hook:

```sh
squirrelize uninstall git-hook
```

The installed hook transforms the commit message file with:

```sh
squirrelize file "$1" --write
```

## Notes

Transforming entire source code files can be risky. This MVP focuses on plain text input, text files, and commit messages. Skipping Markdown code blocks and automatic source-code-file handling are left for future versions.

The main README image comes from an external source. Check the original image license and usage rights before public distribution.

## License

MIT
