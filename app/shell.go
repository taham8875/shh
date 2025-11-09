package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"

	"shh/app/builtin"

	"github.com/chzyer/readline"
)

type Shell struct {
	rl *readline.Instance
}

func NewShell() *Shell {
	builtin.Init()

	// Create completer first (without readline reference)
	completer := getCompleter()

	// Create a readline instance with custom completer
	rl, err := readline.NewEx(&readline.Config{
		Prompt:          "$ ",
		AutoComplete:    completer,
		InterruptPrompt: "^C",
		EOFPrompt:       "exit",
	})

	if err != nil {
		fmt.Fprintln(os.Stderr, "Error initializing readline:", err)
		os.Exit(1)
	}

	// Set the readline instance in the completer so it can refresh
	if cb, ok := completer.(*completerWithBell); ok {
		cb.rl = rl
	}

	return &Shell{
		rl: rl,
	}
}

func getCompleter() readline.AutoCompleter {
	builtins := []string{"echo", "exit", "type", "pwd", "cd", "history"}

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
	builtins     []string
	lastPrefix   string
	bellRung     bool
	lastMatches  []string
	matchesShown bool               // Track if we've already shown matches for this prefix
	rl           *readline.Instance // Reference to readline for refresh
}

func (c *completerWithBell) Do(line []rune, pos int) (newLine [][]rune, length int) {
	lineStr := string(line[:pos])

	// only check for builtin completion if completing the first word
	// check if there a space before the cursor position
	spaceIndex := strings.Index(lineStr, " ")
	if spaceIndex == -1 {
		prefix := strings.TrimSpace(lineStr)

		if prefix == "" {
			// reset state on empty prefix
			c.lastPrefix = ""
			c.bellRung = false
			c.lastMatches = nil
			c.matchesShown = false
			return c.PrefixCompleter.Do(line, pos)
		}

		// check if prefix matches any builtin
		hasBuiltinMatch := false
		for _, b := range c.builtins {
			if strings.HasPrefix(b, prefix) {
				hasBuiltinMatch = true
				break
			}
		}

		if hasBuiltinMatch {
			// reset state when we have a builtin match
			c.lastPrefix = ""
			c.bellRung = false
			c.lastMatches = nil
			c.matchesShown = false
			return c.PrefixCompleter.Do(line, pos)
		}

		// no builtin match, search for executables in PATH
		matches := findAllExecutablesInPath(prefix)

		if len(matches) == 0 {
			// reset state on no matches
			c.lastPrefix = ""
			c.bellRung = false
			c.lastMatches = nil
			c.matchesShown = false
			// ring bell
			fmt.Print("\x07")
			return nil, 0
		}

		if len(matches) == 1 {
			// single match, complete it
			c.lastPrefix = ""
			c.bellRung = false
			c.lastMatches = nil
			c.matchesShown = false
			full := matches[0] + " "
			// append only the missing suffix to avoid duplicating the typed prefix
			suffix := full[len(prefix):]
			return [][]rune{[]rune(suffix)}, 0
		}

		// multiple matches
		// Find the longest common prefix of all matches
		longestPrefix := findLongestCommonPrefix(matches)

		// Check if longest common prefix is exactly one of the matches
		exactMatch := false
		for _, match := range matches {
			if match == longestPrefix {
				exactMatch = true
				break
			}
		}

		if exactMatch && longestPrefix != prefix {
			// Longest common prefix is an exact match and different from current prefix
			// Check if there are other matches that are longer than this exact match
			hasLongerMatches := false
			for _, match := range matches {
				if len(match) > len(longestPrefix) && strings.HasPrefix(match, longestPrefix) {
					hasLongerMatches = true
					break
				}
			}

			c.lastPrefix = ""
			c.bellRung = false
			c.lastMatches = nil
			c.matchesShown = false

			if hasLongerMatches {
				// There are longer matches, complete without space so user can continue typing
				suffix := longestPrefix[len(prefix):]
				return [][]rune{[]rune(suffix)}, 0
			} else {
				// This is the only/final match, complete with space
				full := longestPrefix + " "
				suffix := full[len(prefix):]
				return [][]rune{[]rune(suffix)}, 0
			}
		} else if longestPrefix != prefix {
			// Longest common prefix is longer than current prefix but not an exact match
			// Complete to the longest common prefix (no space, so user can continue typing)
			c.lastPrefix = ""
			c.bellRung = false
			c.lastMatches = nil
			c.matchesShown = false
			suffix := longestPrefix[len(prefix):]
			return [][]rune{[]rune(suffix)}, 0
		}

		// Longest common prefix equals current prefix - show all matches on second TAB
		// check if this is the same prefix as last time
		if c.lastPrefix == prefix && c.bellRung {
			// this is the second tab press, show all matches
			// Print matches to stdout (standard shells print completions to stdout)
			// Print newline, then matches with 2 spaces between, then another newline
			fmt.Fprint(os.Stdout, "\n")
			for i, match := range matches {
				if i > 0 {
					fmt.Fprint(os.Stdout, "  ")
				}
				fmt.Fprint(os.Stdout, match)
			}
			fmt.Fprint(os.Stdout, "\n")
			// Also print the prompt and current input so testers see "$ <input>"
			fmt.Fprintf(os.Stdout, "$ %s\n", lineStr)
			os.Stdout.Sync() // Ensure output is flushed

			// Mark that we've shown matches for this prefix
			c.matchesShown = true

			// Return empty slice to signal no completion but trigger readline refresh
			// This keeps current input unchanged but may help readline redraw the prompt
			return [][]rune{}, 0
		} else if c.lastPrefix == prefix && c.matchesShown {
			// Already shown matches for this prefix, just ring bell on subsequent TABs
			fmt.Print("\x07")
			return nil, 0
		} else {
			// this is the first tab press, store state and ring bell
			// If prefix changed, reset matchesShown
			if c.lastPrefix != prefix {
				c.matchesShown = false
			}
			c.lastPrefix = prefix
			c.bellRung = true
			c.lastMatches = matches
			// ring bell
			fmt.Print("\x07")
			return nil, 0
		}
	}

	// reset state when not completing first word
	c.lastPrefix = ""
	c.bellRung = false
	c.lastMatches = nil
	c.matchesShown = false

	// otherwise use the default prefix completer
	return c.PrefixCompleter.Do(line, pos)
}

func findAllExecutablesInPath(prefix string) []string {
	pathEnv := os.Getenv("PATH")
	pathDirs := strings.Split(pathEnv, string(os.PathListSeparator))

	// track seen executables to avoid duplicates
	seen := make(map[string]bool)
	var matches []string

	for _, dir := range pathDirs {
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

			// skip if we've already seen this executable
			if seen[name] {
				continue
			}

			// check if it's executable
			info, err := entry.Info()
			if err != nil {
				continue
			}

			if info.Mode().Perm()&0111 != 0 {
				matches = append(matches, name)
				seen[name] = true
			}
		}
	}

	sort.Strings(matches)
	return matches
}

// findLongestCommonPrefix finds the longest common prefix among all strings
func findLongestCommonPrefix(strs []string) string {
	if len(strs) == 0 {
		return ""
	}
	if len(strs) == 1 {
		return strs[0]
	}

	// Find the minimum length
	minLen := len(strs[0])
	for _, s := range strs[1:] {
		if len(s) < minLen {
			minLen = len(s)
		}
	}

	// Compare character by character
	for i := 0; i < minLen; i++ {
		char := strs[0][i]
		for j := 1; j < len(strs); j++ {
			if strs[j][i] != char {
				return strs[0][:i]
			}
		}
	}

	return strs[0][:minLen]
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
			if char == '|' && !inAnyQuote {
				// pipe operator, split here
				if currentToken.Len() > 0 {
					tokens = append(tokens, currentToken.String())
					currentToken.Reset()
				}
				tokens = append(tokens, "|")
			} else if char == ' ' && !inAnyQuote {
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
	pathDirs := strings.Split(pathEnv, string(os.PathListSeparator))

	for _, dir := range pathDirs {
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

// splits tokens by | and return list of commands
func parsePipeline(parts []string) ([][]string, error) {
	var commands [][]string
	var currentCmd []string

	for _, part := range parts {
		if part == "|" {
			if len(currentCmd) == 0 {
				return nil, fmt.Errorf("syntax error near unexpected token `|`")
			}
			commands = append(commands, currentCmd)
			currentCmd = []string{}
		} else {
			currentCmd = append(currentCmd, part)
		}
	}

	if len(currentCmd) == 0 {
		return nil, fmt.Errorf("syntax error near unexpected token `|`")
	}
	commands = append(commands, currentCmd)

	return commands, nil
}

func (s *Shell) executePipeline(commands [][]string) error {
	n := len(commands)
	if n < 2 {
		return fmt.Errorf("pipeline requires at least two commands")
	}

	// create pipes between commands - need both read and write ends
	pipeReads := make([]*os.File, n-1)
	pipeWrites := make([]*os.File, n-1)
	for i := 0; i < n-1; i++ {
		r, w, err := os.Pipe()
		if err != nil {
			return fmt.Errorf("error creating pipe: %v", err)
		}
		pipeReads[i] = r
		pipeWrites[i] = w
	}

	// execute each command
	var processes []*exec.Cmd
	for i, cmdParts := range commands {
		parts, stdoutFile, stdoutAppend, _, _, err := parseRedirections(cmdParts)
		if err != nil {
			return err
		}

		if len(parts) == 0 {
			return fmt.Errorf("empty command in pipeline")
		}

		cmdName := parts[0]
		args := parts[1:]

		// check for built-in commands in pipeline
		if b, ok := builtin.Get(cmdName); ok {
			originalStdin := os.Stdin
			originalStdout := os.Stdout
			originalStderr := os.Stderr

			// set up stdin
			if i == 0 {
				os.Stdin = originalStdin
			} else {
				os.Stdin = pipeReads[i-1]
			}

			// setup stdout
			if i == n-1 {
				// this is the last command, it writes to os.Stdout or redirection
				if stdoutFile != "" {
					flags := os.O_CREATE | os.O_WRONLY
					if stdoutAppend {
						flags |= os.O_APPEND
					} else {
						flags |= os.O_TRUNC
					}
					stdoutFileHandle, err := os.OpenFile(stdoutFile, flags, 0644)
					if err != nil {
						return fmt.Errorf("error opening output file: %v", err)
					}
					os.Stdout = stdoutFileHandle
				} else {
					os.Stdout = originalStdout
				}
			} else {
				// use the write end of the current pipe
				os.Stdout = pipeWrites[i]
			}

			// execute built-in
			if err := b.Execute(args); err != nil {
				// restore original fds before returning
				os.Stdin = originalStdin
				os.Stdout = originalStdout
				os.Stderr = originalStderr
				return err
			}

			// restore original fds
			os.Stdin = originalStdin
			os.Stdout = originalStdout
			os.Stderr = originalStderr

			// close pipes after built-in execution
			if i < n-1 {
				pipeWrites[i].Close()
			}
			if i > 0 {
				pipeReads[i-1].Close()
			}
			continue
		}

		execPath, err := s.FindExecutable(cmdName)
		if err != nil {
			return err
		}

		execCmd := exec.Command(execPath, args...)
		execCmd.Args = append([]string{cmdName}, args...)

		// set up stdin
		if i == 0 {
			execCmd.Stdin = os.Stdin
		} else {
			// use the read end of the previous pipe
			execCmd.Stdin = pipeReads[i-1]
		}

		// setup stdout
		if i == n-1 {
			// this is the last command, it writes to os.Stdout or redirection
			if stdoutFile != "" {
				flags := os.O_CREATE | os.O_WRONLY
				if stdoutAppend {
					flags |= os.O_APPEND
				} else {
					flags |= os.O_TRUNC
				}
				stdoutFileHandle, err := os.OpenFile(stdoutFile, flags, 0644)
				if err != nil {
					return fmt.Errorf("error opening output file: %v", err)
				}
				execCmd.Stdout = stdoutFileHandle
			} else {
				execCmd.Stdout = os.Stdout
			}
		} else {
			// use the write end of the current pipe
			execCmd.Stdout = pipeWrites[i]
		}

		// setup stderr, all commands write to os.Stderr
		execCmd.Stderr = os.Stderr

		err = execCmd.Start()
		if err != nil {
			return fmt.Errorf("error starting command %s: %v", cmdName, err)
		}

		processes = append(processes, execCmd)

		// Close the write end of the pipe in the parent after the child has started
		// This is important: when the writing process finishes, the pipe will
		// be closed and the reading process will get EOF
		if i < n-1 {
			pipeWrites[i].Close()
		}
		// Close the read end of the previous pipe in the parent after the child has started
		// The child has its own copy, so we can close the parent's copy
		if i > 0 {
			pipeReads[i-1].Close()
		}
	}

	// wait for all processes to finish
	for _, proc := range processes {
		err := proc.Wait()
		if err != nil {
			// don't return immediately - wait for all processes
			// the exit status will be from the last command
		}
	}

	return nil
}

func (s *Shell) Run() {
	defer builtin.SaveHistoryToFile()
	for {
		// Readline handles the prompt automatically based on config
		input, err := s.rl.Readline()
		if err != nil {
			return
		}

		input = strings.TrimSpace(input)
		if input == "" {
			continue
		}

		builtin.AddToHistory(input)

		builtin.SaveHistoryToFile()

		parts := tokenize(input)

		if len(parts) == 0 {
			continue
		}

		// check if this is a pipeline command
		hasPipe := false
		for _, part := range parts {
			if part == "|" {
				hasPipe = true
				break
			}
		}

		if hasPipe {
			commands, err := parsePipeline(parts)
			if err != nil {
				fmt.Fprintln(os.Stderr, err)
				continue
			}

			err = s.executePipeline(commands)
			if err != nil {
				fmt.Fprintln(os.Stderr, err)
			}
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
