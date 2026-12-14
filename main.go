package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Syntax Error")
		return
	}

	data, err := os.ReadFile(os.Args[1])
	if err != nil {
		fmt.Println("Syntax Error")
		return
	}

	parts := SplitTokens(string(data))
	tokens, ok := RunMultiDFA(parts)
	if !ok {
		fmt.Println("Syntax Error")
		return
	}

	var formatted []string
	for _, t := range tokens {
		formatted = append(formatted, string(t))
	}
	fmt.Println("[" + strings.Join(formatted, ", ") + "]")
}