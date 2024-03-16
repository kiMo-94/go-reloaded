package piscine

// func CheckHex(s string) string {

// }

import (
	"fmt"
	"strconv"
	"strings"
)

func CheckBin(s string) string {
	// fmt.Println("******** Binning *******")
	hexIndex := 0
	spaceCounter := 0
	newString := s
	editedString := ""

	if strings.Contains(s, "(bin") {
		hexIndex = strings.Index(s, "(bin")
		a := ""
		b := ""
		for i := hexIndex - 2; i >= 0; i-- {
			if string(newString[i]) == "0" || string(newString[i]) == "1" {
				b += string(newString[i])
			}
			if newString[i] == ' ' || i == 0 {
				spaceCounter++
				if spaceCounter == 1 {
					if i != 0 {
						a = string(newString[:i+1])
					}
					c := string(newString[hexIndex+5:])
					// fmt.Printf("a is: %v\n", a)
					// fmt.Printf("b is: %v\n", b)
					// fmt.Printf("c is: %v\n", c)
					for i := len(b) - 1; i >= 0; i-- {
						editedString += string(b[i])
						// fmt.Printf("editedString is: %v\n", editedString)
					}
					// LAST LOOK ************************************
					// fmt.Printf("before: editedString is: %v\n", editedString)
					editedString = BinToInt(editedString)
					// fmt.Printf("after: editedString is: %v\n", editedString)

					newString = a + editedString + c
					newString = strings.Replace(newString, "(bin)", "", 1)
					// fmt.Printf("newString is: %v\n", newString)
				}
			}
		}
	}
	if strings.Contains(newString, "(bin") {
		newString = CheckBin(newString)
	}
	// fmt.Printf("returning string is: %v\n", newString)

	return newString
}

func BinToInt(s string) string {
	decoded, err := strconv.ParseInt(s, 2, 64)
	if err != nil {
		fmt.Printf("The mistake is: %v\n", err.Error())
	}

	return strconv.Itoa(int(decoded))
}
