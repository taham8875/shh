package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"shh/app/builtin"

	"github.com/chzyer/readline"
)

type Shell struct {
	rl *readline.Instance
}

func NewShell() *Shell {
	builtin.Init()

	// Create a readline instance with custom completer
	rl, err := readline.NewEx(&readline.Config{
		Prompt:          "$ ",
		AutoComplete:    getCompleter(),
		InterruptPrompt: "^C",
		EOFPrompt:       "exit",
	})

	if err != nil {
		fmt.Fprintln(os.Stderr, "Error initializing readline:", err)
		os.Exit(1)
	}

	return &Shell{
		rl: rl,
	}
}

func getCompleter() readline.AutoCompleter {
	builtins := []string{"echo", "exit", "type", "pwd", "cd"}

	var items []readline.PrefixCompleterInterface
	for _, b := range builtins {
		items = append(items, readline.PcItem(b))
	}

	pc := readline.NewPrefixCompleter(items...)

	// wrap it to add bell on no match
	return &completerWithBell{
		PrefixCompleter: pc,
		builtins:        builtins,
	}
}

type completerWithBell struct {
	*readline.PrefixCompleter
	builtins []string
}

func (c *completerWithBell) Do(line []rune, pos int) (newLine [][]rune, length int) {
	lineStr := string(line[:pos])

	// only check for builtin completion if completing the first word
	// check if there a space before the cursor position
	spaceIndex := strings.Index(lineStr, " ")
	if spaceIndex == -1 {
		prefix := strings.TrimSpace(lineStr)

		// check if prefix matches any builtin
		hasBuiltinMatch := false
		for _, b := range c.builtins {
			if strings.HasPrefix(b, prefix) {
				hasBuiltinMatch = true
				break
			}
		}

		if hasBuiltinMatch {
			return c.PrefixCompleter.Do(line, pos)
		}

		// no builtin match, search for executables in PATH
		executable := findExecutableInPath(prefix)
		if executable != "" {
			executable += " "
			completion := []rune(executable)
			return [][]rune{[]rune(executable[len(prefix):])}, len(completion)
		}

		// if no match and we have a prefix ring bell
		if !hasBuiltinMatch && prefix != "" {
			fmt.Print("\x07")
			return nil, 0
		}
	}

	// otherwise use the default prefix completer
	return c.PrefixCompleter.Do(line, pos)
}

func findExecutableInPath(prefix string) string {
	pathEnv := os.Getenv("PATH")
	pathDirs := strings.SplitSeq(pathEnv, string(os.PathListSeparator))

	for dir := range pathDirs {
		if dir == "" {
			continue
		}

		// check if directory exists
		dirInfo, err := os.Stat(dir)
		if err != nil || !dirInfo.IsDir() {
			continue
		}

		// read directory contents
		entries, err := os.ReadDir(dir)
		if err != nil {
			continue
		}

		// look for executables matching the prefix
		for _, entry := range entries {
			if entry.IsDir() {
				continue
			}

			name := entry.Name()
			if !strings.HasPrefix(name, prefix) {
				continue
			}

			// check if it's executable
			info, err := entry.Info()
			if err != nil {
				continue
			}

			if info.Mode().Perm()&0111 != 0 {
				return name
			}
		}
	}

	return ""
}

func parseRedirections(tokens []string) ([]string, string, bool, string, bool, error) {
	// tokens: cmd, args..., redirectionOperator, filename
	// look for >, 1>, >>, 1>> for stdout redirection
	// look for 2>, 2>> for stderr redirection
	// Returns: (tokens, stdoutFile, stdoutAppend, stderrFile, stderrAppend, error)

	var newTokens []string
	var stdoutFile string
	var stdoutAppend bool
	var stderrFile string
	var stderrAppend bool

	for i := 0; i < len(tokens); i++ {
		token := tokens[i]
		if token == ">" || token == "1>" {
			if i+1 >= len(tokens) {
				return nil, "", false, "", false, fmt.Errorf("syntax error near unexpected token `%s`", token)
			}
			stdoutFile = tokens[i+1]
			stdoutAppend = false
			i++ // skip filename
		} else if token == ">>" || token == "1>>" {
			if i+1 >= len(tokens) {
				return nil, "", false, "", false, fmt.Errorf("syntax error near unexpected token `%s`", token)
			}
			stdoutFile = tokens[i+1]
			stdoutAppend = true
			i++ // skip filename
		} else if token == "2>" {
			if i+1 >= len(tokens) {
				return nil, "", false, "", false, fmt.Errorf("syntax error near unexpected token `%s`", token)
			}
			stderrFile = tokens[i+1]
			stderrAppend = false
			i++ // skip filename
		} else if token == "2>>" {
			if i+1 >= len(tokens) {
				return nil, "", false, "", false, fmt.Errorf("syntax error near unexpected token `%s`", token)
			}
			stderrFile = tokens[i+1]
			stderrAppend = true
			i++ // skip filename
		} else {
			newTokens = append(newTokens, token)
		}
	}

	return newTokens, stdoutFile, stdoutAppend, stderrFile, stderrAppend, nil
}

func tokenize(input string) []string {
	var tokens []string
	var currentToken strings.Builder
	inSingleQuote := false
	inDoubleQuote := false
	escapeNext := false

	for i, char := range input {
		if escapeNext {
			// previous character was a backslash, so add this character literally
			currentToken.WriteRune(char)
			escapeNext = false
			continue
		}

		if char == '\\' {
			if inSingleQuote {
				// backslash is literal inside single quotes
				currentToken.WriteRune(char)
			} else if inDoubleQuote {
				// in double quotes, only certain characters are escaped
				if i+1 < len(input) {
					nextChar := rune(input[i+1])
					if nextChar == '"' || nextChar == '\\' || nextChar == '$' || nextChar == '`' || nextChar == '\n' {
						escapeNext = true
						continue
					} else {
						currentToken.WriteRune(char)
					}
				}
			} else {
				// escape next character
				escapeNext = true
				continue
			}
		} else if char == '\'' {
			if inDoubleQuote {
				// single quote is literal inside double quotes
				currentToken.WriteRune(char)
			} else if inSingleQuote {
				// this is closing quote
				inSingleQuote = false
			} else {
				// this is opening quote
				inSingleQuote = true
			}
		} else if char == '"' {
			if inSingleQuote {
				// double quote is literal inside single quotes
				currentToken.WriteRune(char)
			} else if inDoubleQuote {
				// this is closing quote
				inDoubleQuote = false
			} else {
				// this is opening quote
				inDoubleQuote = true
			}
		} else {
			inAnyQuote := inSingleQuote || inDoubleQuote
			if char == ' ' && !inAnyQuote {
				if currentToken.Len() > 0 {
					tokens = append(tokens, currentToken.String())
					currentToken.Reset()
				}
			} else {
				currentToken.WriteRune(char)
			}
		}
	}

	if currentToken.Len() > 0 {
		tokens = append(tokens, currentToken.String())
	}

	return tokens
}

func (s *Shell) FindExecutable(name string) (string, error) {
	pathEnv := os.Getenv("PATH")
	pathDirs := strings.SplitSeq(pathEnv, string(os.PathListSeparator))

	for dir := range pathDirs {
		if dir == "" {
			continue
		}

		fullPath := filepath.Join(dir, name)

		fileInfo, err := os.Stat(fullPath)
		if err != nil {
			continue
		}

		// skip if it's a directory
		if fileInfo.IsDir() {
			continue
		}

		// check execute permissions

		if fileInfo.Mode().Perm()&0111 != 0 {
			return fullPath, nil
		}
	}

	return "", fmt.Errorf("%s: command not found", name)
}

func (s *Shell) Run() {
	for {
		fmt.Fprint(os.Stdout, "$ ")
		input, err := s.rl.Readline()
		if err != nil {
			return
		}

		input = strings.TrimSpace(input)
		if input == "" {
			continue
		}

		parts := tokenize(input)

		if len(parts) == 0 {
			continue
		}

		// parse redirections
		parts, stdoutFile, stdoutAppend, stderrFile, stderrAppend, err := parseRedirections(parts)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			continue
		}

		if len(parts) == 0 {
			continue
		}

		cmd := parts[0]
		args := parts[1:]

		// handle output redirection
		var originalStdout *os.File
		var stdoutFileHandle *os.File
		if stdoutFile != "" {
			// save the stdout for restoration later
			originalStdout = os.Stdout

			flags := os.O_CREATE | os.O_WRONLY
			if stdoutAppend {
				flags |= os.O_APPEND
			} else {
				flags |= os.O_TRUNC
			}

			stdoutFileHandle, err = os.OpenFile(stdoutFile, flags, 0644)
			if err != nil {
				fmt.Fprintln(os.Stderr, "Error opening output file:", err)
				continue
			}

			os.Stdout = stdoutFileHandle
		}

		var originalStderr *os.File
		var stderrFileHandle *os.File
		if stderrFile != "" {
			// save the stderr for restoration later
			originalStderr = os.Stderr

			flags := os.O_CREATE | os.O_WRONLY
			if stderrAppend {
				flags |= os.O_APPEND
			} else {
				flags |= os.O_TRUNC
			}

			stderrFileHandle, err = os.OpenFile(stderrFile, flags, 0644)
			if err != nil {
				fmt.Fprintln(os.Stderr, "Error opening stderr file:", err)
				// restore stdout if it was redirected
				if stdoutFile != "" {
					os.Stdout = originalStdout
					stdoutFileHandle.Close()
				}
				continue
			}

			os.Stderr = stderrFileHandle
		}

		if b, ok := builtin.Get(cmd); ok {
			if err := b.Execute(args); err != nil {
				fmt.Fprintln(os.Stderr, err)
			}

			// restore stdout if it was redirected
			if stdoutFile != "" {
				os.Stdout = originalStdout
				stdoutFileHandle.Close()
			}

			if stderrFile != "" {
				os.Stderr = originalStderr
				stderrFileHandle.Close()
			}

			continue
		}

		// search for executable in PATH
		execPath, err := s.FindExecutable(cmd)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			if stdoutFile != "" {
				os.Stdout = originalStdout
				stdoutFileHandle.Close()
			}

			if stderrFile != "" {
				os.Stderr = originalStderr
				stderrFileHandle.Close()
			}

			continue
		}

		execCmd := exec.Command(execPath, args...)
		// we exec the full path, but the test runners expect just the command name in Args[0]
		execCmd.Args = append([]string{cmd}, args...)
		execCmd.Stdin = os.Stdin
		execCmd.Stdout = os.Stdout
		execCmd.Stderr = os.Stderr

		// ignore the error as it is the program errors not our shell error
		_ = execCmd.Run()

		// restore stdout if it was redirected
		if stdoutFile != "" {
			os.Stdout = originalStdout
			stdoutFileHandle.Close()
		}

		if stderrFile != "" {
			os.Stderr = originalStderr
			stderrFileHandle.Close()
		}
	}
}
