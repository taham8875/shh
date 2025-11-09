package builtin

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
)

var historyList []string
var lastAppendedCount = make(map[string]int)

func AddToHistory(command string) {
	historyList = append(historyList, command)
}

// reads history from the file specified by HISTFILE environment variable
func LoadHistoryFromFile() {
	histFile := os.Getenv("HISTFILE")
	if histFile == "" {
		return // no HISTFILE set, do nothing
	}

	file, err := os.Open(histFile)
	if err != nil {
		// it is okay if the file does not exist on startup, just means no history yet
		if os.IsNotExist(err) {
			return
		}
		fmt.Fprintf(os.Stderr, "shh: error opening history file %s: %v\n", histFile, err)
		return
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
		fmt.Fprintf(os.Stderr, "shh: error reading history file %s: %v\n", histFile, err)
	}
}

// saves the current history to the file specified by HISTFILE environment variable
func SaveHistoryToFile() {
	histFile := os.Getenv("HISTFILE")
	if histFile == "" {
		return // no HISTFILE set, do nothing
	}

	file, err := os.Create(histFile) // overwrite the file
	if err != nil {
		fmt.Fprintf(os.Stderr, "shh: error creating history file %s: %v\n", histFile, err)
		return
	}
	defer file.Close()

	writer := bufio.NewWriter(file)
	for _, cmd := range GetHistory() {
		_, err := writer.WriteString(cmd + "\n")
		if err != nil {
			fmt.Fprintf(os.Stderr, "shh: error writing to history file %s: %v\n", histFile, err)
			return
		}
	}

	err = writer.Flush()
	if err != nil {
		fmt.Fprintf(os.Stderr, "shh: error flushing history to file %s: %v\n", histFile, err)
	}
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

	// Handle -a flag: append history to file
	if len(args) > 0 && args[0] == "-a" {
		if len(args) < 2 {
			return fmt.Errorf("history: missing filename for -a option")
		}

		filename := args[1]

		file, err := os.OpenFile(filename, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
		if err != nil {
			return fmt.Errorf("history: unable to open file: %v", err)
		}

		defer file.Close()

		history := GetHistory()
		lastPos := lastAppendedCount[filename]

		// only append commands that haven't been appended yet
		if lastPos < len(history) {
			writer := bufio.NewWriter(file)
			for i := lastPos; i < len(history); i++ {
				_, err := writer.WriteString(history[i] + "\n")
				if err != nil {
					return fmt.Errorf("history: error writing to file: %v", err)
				}
			}

			err = writer.Flush()
			if err != nil {
				return fmt.Errorf("history: error flushing to file: %v", err)
			}

			lastAppendedCount[filename] = len(history)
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
