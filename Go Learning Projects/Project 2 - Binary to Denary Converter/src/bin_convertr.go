package main

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
)

var ASCII = map[int]string{
	0:   "NUL",
	1:   "SOH",
	2:   "STX",
	3:   "ETX",
	4:   "EOT",
	5:   "ENQ",
	6:   "ACK",
	7:   "BEL",
	8:   "BS",
	9:   "HT",
	10:  "LF",
	11:  "VT",
	12:  "FF",
	13:  "CR",
	14:  "SO",
	15:  "SI",
	16:  "DLE",
	17:  "DC1",
	18:  "DC2",
	19:  "DC3",
	20:  "DC4",
	21:  "NAK",
	22:  "SYN",
	23:  "ETB",
	24:  "CAN",
	25:  "EM",
	26:  "SUB",
	27:  "ESC",
	28:  "FS",
	29:  "GS",
	30:  "RS",
	31:  "US",
	32:  "SPACE",
	33:  "!",
	34:  "\"",
	35:  "#",
	36:  "$",
	37:  "%",
	38:  "&",
	39:  "'",
	40:  "(",
	41:  ")",
	42:  "*",
	43:  "+",
	44:  ",",
	45:  "-",
	46:  ".",
	47:  "/",
	48:  "0",
	49:  "1",
	50:  "2",
	51:  "3",
	52:  "4",
	53:  "5",
	54:  "6",
	55:  "7",
	56:  "8",
	57:  "9",
	58:  ":",
	59:  ";",
	60:  "<",
	61:  "=",
	62:  ">",
	63:  "?",
	64:  "@",
	65:  "A",
	66:  "B",
	67:  "C",
	68:  "D",
	69:  "E",
	70:  "F",
	71:  "G",
	72:  "H",
	73:  "I",
	74:  "J",
	75:  "K",
	76:  "L",
	77:  "M",
	78:  "N",
	79:  "O",
	80:  "P",
	81:  "Q",
	82:  "R",
	83:  "S",
	84:  "T",
	85:  "U",
	86:  "V",
	87:  "W",
	88:  "X",
	89:  "Y",
	90:  "Z",
	91:  "[",
	92:  "\\",
	93:  "]",
	94:  "^",
	95:  "_",
	96:  "`",
	97:  "a",
	98:  "b",
	99:  "c",
	100: "d",
	101: "e",
	102: "f",
	103: "g",
	104: "h",
	105: "i",
	106: "j",
	107: "k",
	108: "l",
	109: "m",
	110: "n",
	111: "o",
	112: "p",
	113: "q",
	114: "r",
	115: "s",
	116: "t",
	117: "u",
	118: "v",
	119: "w",
	120: "x",
	121: "y",
	122: "z",
	123: "{",
	124: "|",
	125: "}",
	126: "~",
	127: "DEL",
}

// 2^8|2^7|2^6|2^5|2^4|2^2|2^1|2^0
// 128|64 |32 |16 |8  |4  |2  | 1
var binaryTable = [8]int{128, 64, 32, 16, 8, 4, 2, 1}

const BYTESIZE = 8

// Split into 8 bits splice
func padBinary(b string) string {
	rem := len(b) % BYTESIZE

	if rem == 0 {
		return b
	}

	cut := len(b) - rem
	return b[:cut] + strings.Repeat("0", BYTESIZE-rem) + b[cut:]
}

// Convert bit sequence into denary
func bitsToDenary(bytes [][8]int) []int {
	var denaryVals []int
	var denary int

	for _, bitSequence := range bytes {
		denary = 0
		for i, bit := range bitSequence {
			if bit == 1 {
				denary += binaryTable[i]
			} else {
				continue
			}
		}

		fmt.Println(denary)
		denaryVals = append(denaryVals, denary)
	}

	fmt.Println(denaryVals)

	return denaryVals
}

// denaryToASCII ensures that the denary value
func denaryToASCII(bitSequence [8]int) {
	return
}

/*
TODO:
Separate into HELPER FUNCTONS
Recommended helpers:
splitIntoBytes(bits []string) [][8]int
bitsToDenary(bitSequence [8]int) int
denaryToASCII(value int) string
binaryToDenary(bits []string) string as the coordinating function
*/

func splitBinaryIntoBytes(bits string) [][8]int {
	var bytesSplit [][8]int
	var singleByteTemp [8]int

	for i, bit := range bits {
		singleByteTemp[i%8] = int(bit - '0')

		if (i+1)%8 == 0 {
			bytesSplit = append(bytesSplit, singleByteTemp)
			singleByteTemp = [8]int{}
		}
	}

	return bytesSplit
}

// Align the 8 bits to the Binary Table using the same place values i.e. index 0 is 128
// for each number loop
// i = 0, b = 0, then 255 - b = 255
// i = 0, b = 1, then 255 - 128 etc until either 0 or negative, then convert to denary letter string.
func binaryToDenary(bits []string) {
	// split the 8 bit slices into single bit splice with 8 positions then use 0 - 7 index as bit positions in the binary table
	// the 0 padding should fill out any incomplete binary numbers before this stage

}

// Verify is Arg 2 (0 = cwd, 1 = subcommand, 2 = binary/denary number)
func isBinaryNumber(s string) (bool, error) {
	if s == "" {
		return false, errors.New("Binary Number is Blank.")
	}

	for i := range s {
		num, err := strconv.Atoi(string(s[i]))

		if err != nil {
			return false, err
		}

		if num != 0 && num != 1 {
			return false, fmt.Errorf("Error: Not a Binary Number at index: %d", i)
		}
	}

	return true, nil
}

func getSubcommand(args []string) (subcommand string, err error) {
	if len(os.Args) == 0 {
		err = errors.New("No Arguments Given. Try Help?")
		return
	}

	if strings.HasPrefix(args[0], "--") {
		subcommand = args[0][2:]
	} else {
		err = errors.New("Subcommand Not Found.")
	}

	return
}

func main() {
	if len(os.Args) == 1 {
		fmt.Println("No Arguments Given. Try Help?")
		return
	}

	subcommand, err := getSubcommand(os.Args[1:])

	if err != nil {
		fmt.Printf("%s", err.Error())
		return
	}

	switch strings.ToLower(subcommand) {
	case ("help"):
		fmt.Println(`Binary to Denary Converting using ASCII Table. 
HOW TO USE:
Command Usage:
CONVERTER.GO --OPTION (BINARY,DENARY) <BINARY/DENARY NUMBER>
- converter.go --binary 1111 OR 0b1111 -> Denary: 15
- converter.go --denary 15 -> Binary: 1111`)
	case ("binary"): // returns denary
		if len(os.Args) < 3 {
			fmt.Println("No Binary Number Supplied.")
			return
		}

		binaryNum := os.Args[2]

		if strings.HasPrefix(binaryNum, "0b") {
			binaryNum = binaryNum[2:]

			if len(binaryNum) == 0 {
				fmt.Println("'0b' needs a Binary Number after it to work!")
				return
			}
		}

		res, err := isBinaryNumber(binaryNum)

		if err != nil {
			fmt.Printf("Error: %s", err.Error())
			return
		}

		if res {
			binaryNum = padBinary(binaryNum)
			binBytes := splitBinaryIntoBytes(binaryNum)
			bitsToDenary(binBytes)

		} else {
			fmt.Println("Error: Not Binary.")
			return
		}
	case ("denary"): // returns binary
		fmt.Println("TODO: denaryToBinary")
	default:
		fmt.Println("Unknown Option.")
	}
}
