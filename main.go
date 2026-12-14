package main

import (
	"fmt"
	"unicode/utf8"
)

func main() {
	const MinLength, StrongLength = 6, 12
	Check("abc")
}
func Check(password string) (score int, level, missing string) {
	length := utf8.RuneCountInString(password)
	if length < 6 {
		score = 0
		fmt.Print("Score = ")
		fmt.Println(score)
		fmt.Println("Too short")
	}
	return
}
