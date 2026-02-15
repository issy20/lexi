# lexi

> **lexi** (from *lexicon*: a dictionary or vocabulary) - Your Linux command dictionary

A CLI tool for explaining Linux commands

## Overview

lexi is a command-line tool that serves as your personal Linux command lexicon. It displays detailed explanations, options, and usage examples for Linux commands. It supports both English and Japanese, and includes fuzzy search to suggest corrections for typos.

## Installation

```bash
# Clone the repository
git clone https://github.com/issy20/lexi.git
cd lexi

# Build
go build -o lexi

# Move to PATH (optional)
sudo mv lexi /usr/local/bin/
```

## Usage

### Explain a command

```bash
lexi explain <command_name>
```

Example:
```bash
$ lexi explain ls
ls
──────

Description:
  List directory contents. A fundamental command for viewing files and subdirectories.

Usage:
  ls [OPTION]... [FILE]...

Options:
  -l
      Display detailed list format (permissions, owner, size, date)
  -a
      Show all files including hidden files (starting with .)
  ...
```

### Search for commands

```bash
lexi search <keywords>...
```

Example:
```bash
$ lexi search directory

✓ Found 10 command(s)

┌──────────────────────────────────────────────────────────────────┐
| Command | Description                                            |
| ls      | List directory contents. A fundamental command ...     |
| cd      | Change the current working directory. A basic c...     |
| pwd     | Print the current working directory's absolute ...     |
...
```

### Language settings

Display in Japanese:
```bash
# Temporarily change language
lexi --lang ja explain grep

# Permanently set language
lexi config --set-lang ja
```

Japanese output example:
```bash
$ lexi --lang ja explain grep
grep
────────

説明:
  ファイル内のテキストパターンを検索します。正規表現を使った高度な検索が可能です。

使い方:
  grep [OPTION]... PATTERN [FILE]...

オプション:
  -i
      大文字小文字を区別しません
  ...
```

### View configuration

```bash
lexi config
```

## Features

- **Command explanations**: Detailed explanations for 49 Linux commands
- **Multi-language support**: English and Japanese
- **Keyword search**: AND search with multiple keywords, sorted by relevance score
- **Fuzzy search**: Suggests correct commands with "Did you mean?" for typos
- **Cross-language search**: Search with English keywords even in Japanese mode
- **Pager support**: Long output is automatically displayed with a pager

## Directory Structure

```
lexi/
├── cmd/                    # CLI command definitions
│   ├── root.go
│   ├── explain.go
│   ├── search.go
│   └── config.go
├── data/                   # Command data
│   ├── en/commands.json    # English data
│   └── ja/commands.json    # Japanese data
├── internal/
│   ├── config/             # Configuration management
│   ├── formatter/          # Output formatting & i18n
│   ├── models/             # Data models & loader
│   ├── pager/              # Pager control
│   └── search/             # Search engine & fuzzy search
├── main.go
└── go.mod
```

## Development

### Run tests

```bash
go test ./...
```

### Build

```bash
go build -o lexi
```

## License

MIT License
