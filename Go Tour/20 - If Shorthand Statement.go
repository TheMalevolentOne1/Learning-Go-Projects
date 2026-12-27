package IfShorthandStatement

// comment
/* Multi-Line Comment */

import (
	"fmt"
)

func oddNumber(n int) int {
	if n%2 != 0 {
		return n
	} else {
		return 0
	}
}

func evenNumber(n int) int {
	if n%2 == 0 {
		return n
	} else {
		return 0
	}
}

func main() {
	if a := evenNumber(22); a == 22 {
		// Example of If Shorthand if var_named := something; var_named != valid_state {}
		// Would probably be beneficial in a program developed through a state machine.
		fmt.Println(oddNumber(3))
		fmt.Println(oddNumber(5))
		fmt.Println(evenNumber(4))
		fmt.Println(evenNumber(1))
	}
}
