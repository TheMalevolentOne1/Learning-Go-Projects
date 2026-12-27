package SwitchEvaluationOrder

import (
	"fmt"
	"time"
)

func main() {
	fmt.Println("When's Saturday")
	today := time.Now().Weekday()

	switch time.Saturday {
	case today + 0:
		fmt.Println("Today.")
	case today + 1:
		fmt.Println("Tomorrow.")
	case today + 2:
		fmt.Println("Two Days Away.")
	case today + 3:
		fmt.Println("Far Away.")
	default:
		fmt.Println("Too Far Away...")
	}
}
