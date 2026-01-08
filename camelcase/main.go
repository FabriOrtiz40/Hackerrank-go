package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func camelcase(s string) int {
	if len(s) == 0 {
		return 0
	}

	count := 1
	for _, c := range s {
		if c >= 'A' && c <= 'Z' {
			count++
		}
	}
	return count
}

func main() {
	reader := bufio.NewReader(os.Stdin)
	s, _ := reader.ReadString('\n')
	s = strings.TrimSpace(s)

	fmt.Println(camelcase(s))
}
