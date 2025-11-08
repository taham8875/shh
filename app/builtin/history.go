package builtin

import (
	"fmt"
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
	for i, cmd := range history {
		fmt.Printf("%5d %s\n", i+1, cmd)
	}
	return nil
}
