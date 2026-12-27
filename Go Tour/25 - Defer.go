package main

import "fmt"

func function1() {
	return
}

func main() {
	defer fmt.Println("World") // Executes after the function returns.
	fmt.Println("Hello")
	function1()
	return
}
