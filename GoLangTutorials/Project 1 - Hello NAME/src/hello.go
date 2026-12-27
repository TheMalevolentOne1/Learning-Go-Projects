package Hello // Entrypoint for program.

/* Task 1)
Write and run your first Go program, then extend it to accept a name from the command line.
*/

/* Task 2)
Turn the first program into a small command
Extend the program in three steps:
1) Accept --shout and uppercase the greeting.
2) Move option parsing into a function returning a value and an error.
3) Add table-driven tests for no name, one name, and invalid arguments. (I also added my own.)
When the command grows beyond one file, read Golang file structure before creating packages. When you want an executable file rather than a temporary run, use Go compilation and execution.
*/

// Files in the same package are expected to be in the same directory.
// 'main' specifically is a key name which informs the toolchain (https://medium.com/@theopinionatedev/how-go-compiles-your-code-from-go-to-binary-step-by-step-155a5c49f0db)

import (
	"errors"  // For error handling and to create new errors.
	"fmt"     // Format library for print functions.
	"os"      // Operating System library for process information i.e. Command Arguments
	"strings" // Strings Library for uppercasing and HasPrefix.
)

var subcommands = [1]string{"shout"}

// getSubcommand ensures that a valid subcommand with prefix exists in the user-supplied command-line arguments and returns the valid subcommand or an error i.e. No Valid Command
func getSubcommand(args []string) (string, error) {
	if !strings.HasPrefix(args[0], "--") {
		fmt.Println(args)
		return "", nil
	}

	for _, c := range subcommands {
		if args[0] == ("--" + c) { // verify prefix and command
			return c, nil
		}
	}

	return "", errors.New("No Valid Command Found.")
}

// greeting ensures that a string is returned to display to the user the result of the command.
func Greeting(args []string) string {
	if len(args) == 0 || len(args) == 1 && args[0] == "" {
		return "Hello, Gopher!"
	}

	subcommand, err := getSubcommand(args)

	if err != nil {
		return err.Error() // Return the error as a string, without hello message so Error replaces typical greeting.
	}

	if subcommand == subcommands[0] { // 1 is completed.
		if len(args) < 2 {
			return "No Name Provided."
		} else if args[1] == "" {
			return "Hello, Gopher!" // In case of Empty String.
		}

		return fmt.Sprintf("Hello, %s!", strings.ToUpper(args[1]))
	}

	return fmt.Sprintf("Hello, %s!", args[0])
}

func main() {
	fmt.Println(Greeting(os.Args[1:]))
}
