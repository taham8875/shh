package builtin

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
)

var historyList []string

func AddToHistory(command string) {
	historyList = append(historyList, command)
}

func GetHistory() []string {
	return historyList
}

type History struct{}

func (h *History) Name() string {
	return "history"
}

func (h *History) Execute(args []string) error {
	// Handle -r flag: read history from file
	if len(args) > 0 && args[0] == "-r" {
		if len(args) < 2 {
			return fmt.Errorf("history: missing filename for -r option")
		}

		filename := args[1]
		file, err := os.Open(filename)
		if err != nil {
			return fmt.Errorf("history: unable to open file: %v", err)
		}

		defer file.Close()

		scanner := bufio.NewScanner(file)
		for scanner.Scan() {
			line := scanner.Text()
			if line != "" {
				AddToHistory(line)
			}
		}

		if err := scanner.Err(); err != nil {
			return fmt.Errorf("history: error reading file: %v", err)
		}

		return nil
	}

	// Handle -w flag: write history to file
	if len(args) > 0 && args[0] == "-w" {
		if len(args) < 2 {
			return fmt.Errorf("history: missing filename for -w option")
		}

		filename := args[1]
		file, err := os.Create(filename)
		if err != nil {
			return fmt.Errorf("history: unable to create file: %v", err)
		}
		defer file.Close()

		writer := bufio.NewWriter(file)
		for _, cmd := range GetHistory() {
			_, err := writer.WriteString(cmd + "\n")
			if err != nil {
				return fmt.Errorf("history: error writing to file: %v", err)
			}
		}

		err = writer.Flush()
		if err != nil {
			return fmt.Errorf("history: error flushing to file: %v", err)
		}

		return nil
	}

	history := GetHistory()
	start := 0
	if len(args) > 0 {
		n, err := strconv.Atoi(args[0])
		if err != nil {
			return fmt.Errorf("history: invalid argument: %s", args[0])
		}
		if n < 0 {
			return fmt.Errorf("history: invalid argument: %s", args[0])
		}
		if n < len(history) {
			start = len(history) - n
		}
	}

	for i := start; i < len(history); i++ {
		fmt.Printf("%5d  %s\n", i+1, history[i])
	}
	return nil
}
