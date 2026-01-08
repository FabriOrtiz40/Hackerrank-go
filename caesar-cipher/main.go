package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func caesarCipher(s string, k int) string {
	k = k % 26
	result := []rune(s)

	for i, c := range result {
		if c >= 'a' && c <= 'z' {
			result[i] = 'a' + (c-'a'+rune(k))%26
		} else if c >= 'A' && c <= 'Z' {
			result[i] = 'A' + (c-'A'+rune(k))%26
		}
	}

	return string(result)
}

func main() {
	reader := bufio.NewReader(os.Stdin)

	// n (no se usa, pero HackerRank lo exige)
	nLine, _ := reader.ReadString('\n')
	_ = strings.TrimSpace(nLine)

	s, _ := reader.ReadString('\n')
	s = strings.TrimSpace(s)

	kLine, _ := reader.ReadString('\n')
	kLine = strings.TrimSpace(kLine)
	k, _ := strconv.Atoi(kLine)

	fmt.Println(caesarCipher(s, k))
}
