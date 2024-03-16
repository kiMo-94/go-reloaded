package piscine

// func CheckHex(s string) string {

// }

import (
	"encoding/hex"
	"fmt"
	"strconv"
	"strings"
)

func CheckHex(s string) string {
	// fmt.Println("******** Hexing *******")
	hexIndex := 0
	spaceCounter := 0
	newString := s
	editedString := ""

	if strings.Contains(s, "(hex") {
		hexIndex = strings.Index(s, "(hex")

		for i := hexIndex - 2; i >= 0; i-- {
			if newString[i] == ' ' || i == 0 {
				spaceCounter++
				if spaceCounter == 1 {
					a := ""
					if i != 0 {
						a = string(newString[:i+1])
					}
					//b is the extracted hex digit
					b := string(newString[i+1 : i+3])
					c := string(newString[hexIndex+5:])
					// fmt.Printf("a is: %v\n", a)
					// fmt.Printf("b is: %v\n", b)
					// fmt.Printf("c is: %v\n", c)
					editedString = HexToInt(b)

					newString = a + editedString + c
					newString = strings.Replace(newString, "(hex)", "", 1)
					// fmt.Printf("newString is: %v\n", newString)
				}
			}
		}
	}
	if strings.Contains(newString, "(hex") {
		newString = CheckHex(newString)
	}
	// fmt.Printf("returning string is: %v\n", newString)

	return newString
}

func HexToInt(s string) string {
	decoded, err := hex.DecodeString(s)
	// fmt.Println("decoded is:", decoded)
	if err != nil {
		// fmt.Printf("*** Error ***\ndecoded is: %v\n", decoded)
		fmt.Printf("The mistake is: %v\n", err.Error())
	}
	result := 0
	for _, b := range decoded {
		// fmt.Println("result is:", result)
		result = result*16 + int(b)
	}
	return strconv.Itoa(result)
}
