package IfStatement

import (
	"fmt"
)

func isEven(n int) bool {
	if n%2 == 0 {
		return true
	} else {
		return false
	}
}

func main() {
	fmt.Println(isEven(3)) // false
	fmt.Println(isEven(4)) // true
	fmt.Println(isEven(1)) // false
}
