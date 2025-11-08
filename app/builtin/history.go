package builtin

import (
	"fmt"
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
