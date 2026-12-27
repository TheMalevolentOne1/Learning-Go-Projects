package SwitchStatement

import "fmt"

func main() {
	var a int = 20
	var b int = 1

	switch {
	case (a < b):
		fmt.Println("A is smaller than B")
	case (b < a):
		fmt.Println("A is larger than B")
	default:
		fmt.Println("A must equal B")
	}
}
