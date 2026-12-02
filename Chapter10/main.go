package main

import (
	"fmt"
	"strings"
)

func countDistinctWords(messages []string) int {
	wordCount := map[string]int{}

	for _, currMessage := range messages {
		for _, word := range strings.Split(currMessage, " ") {
			if word != "" {
				wordCount[strings.ToLower(word)]++
			}
		}
	}	

	fmt.Println(wordCount)

	return len(wordCount)
}

func main() {
	print(countDistinctWords(
		[]string{
			"",
		},
	))
}
