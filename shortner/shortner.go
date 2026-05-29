package shortner

import (
	"fmt"
	"strings"
)

// here we practicalize the base 62 encoder customlly
const charset = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz" // base 62 uses (0-9 ,a-z , A ,Z ) to encode a number you gave it into strings
var lookup [256]int

func Encode(number int) string { // we are writing it explicitly not using go own built in base 62

	if number == 0 { // we pass in 0 as inout

		return string(charset[0]) //we retun 0 back

	}

	var sb strings.Builder

	for number > 0 {
		// as long as n == 0
		remainder := number % 62         // here we are just taking the mainder of this calculation
		sb.WriteByte(charset[remainder]) // here we look for the index of the remiander eg 31 so we locate whatever is there in
		// charset in memeory that is why we use write byte  we then convert it into string using sb
		number /= 62 // we divide by 62 nand store in muber again till it becomes 0
	}
	slice_rune := sb.String()   // we create a slice of rune which are string type
	runes := []rune(slice_rune) // we tell go to stop looking at the characters as bytes of which golang look at them as just bytes
	// a in golang is go sees it as a bytes  so we use rune to make go see it as a character and put allof them in a slice

	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}

	return string(runes)
}

func init() {
	for i := range lookup {
		lookup[i] = -1 // we vhevk for invalid characters
	}

	for i := 0; i < len(charset); i++ { // loop through the whole of the character
		lookup[charset[i]] = i // here while looping through every character within ASCII 256 characyers we just pick the character we need
	}
}

func Decode(short_code string) int {

	var number int = 0
	for i := 0; i < len(short_code); i++ { // we loop through the short code
		value := lookup[short_code[i]] //we go straight to the index of the  short code values in the charset instaed of looping
		if value == 0 {                // if the  value in the short cos
			fmt.Println("invalid character")
			return 0
		}
		number = (number * 62) + value
	}
	return number

}
