package NewtonRaphsonMethodChallenge

import "fmt"

/*
Implement a *square root function*, given a number *x* we want to find the number *z* for which z^2 is most nearly **x**.
Computers typically compute the square root of *x* using a loop. Starting with some guess *z*, which can be adjusted based on how close z^2 is to *x*, producing a better guess.

z -= (z\*z - x) / (2*z)

Repeating this adjustment makes the guess better and better until an answer is reached that is as close to the actual square root as is possible.
Implement this in `func` Sqrt provided. A cecent starting point for z is 1, no matter what the input. To begin with, repeat the calculation 10 times and print each z along the way.
See how close to the answer is achieved for various values x (1, 2, 3, ...) and how quickly the guess improves.
Hint: To declare and initialize a floating point value, give it floating point syntax or use a conversion:
z := 1.0
z := float64(1)w
*/

func sqrtRoot(x float64) {
	var z float64 = 1.0 // Initial Guess

	for i := range 10 {
		z -= ((z * z) - x) / (2 * z)
		fmt.Println(i, " ", z)
	}
}

func main() {
	sqrtRoot(1)
}
