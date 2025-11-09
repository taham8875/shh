# shh

A minimal shell implementation in Go built for learning purposes.

## Overview

`shh` is an interactive shell that provides a command-line interface with support for builtin commands, external program execution, pipelines, and I/O redirection. It was built as a learning project to understand shell internals.

## Features

- **Builtin commands**: `echo`, `exit`, `type`, `pwd`, `cd`, `history`
- **External command execution**: Runs executables from `PATH`
- **Pipelines**: Chain commands with `|` operator
- **I/O redirection**: Supports `>`, `>>`, `2>`, `2>>` for stdout and stderr
- **Tab completion**: Auto-completion for builtins and executables
- **Command history**: Persistent command history across sessions
- **Quoting and escaping**: Handles single quotes, double quotes, and backslash escaping

## Setup

### Prerequisites

- Go 1.24.0 or later

### Build and Run

```bash
go build -o shh ./app
./shh
```

Or run directly:

```bash
go run ./app
```

## Usage

Once running, you'll see a `$` prompt. You can:

- Execute builtin commands: `echo hello`, `pwd`, `cd /path`, `type command`
- Run external programs: `ls`, `cat file.txt`, etc.
- Chain commands: `ls | grep go | wc -l`
- Redirect output: `echo hello > file.txt`, `ls 2>> errors.log`
- Use tab completion for commands
- View history with `history`

Exit the shell with `exit` or `Ctrl+D`.
