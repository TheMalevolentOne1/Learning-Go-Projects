package main

import "fmt"

func main() {
	defer fmt.Println("World") // Executes after the function returns.
	fmt.Println("Hello")
	return
}
