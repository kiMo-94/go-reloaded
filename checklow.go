package piscine

import (
	"strings"
)

func CheckLow(s string) string {
	// fmt.Println("******** Lowering *******")
	capIndex := 0
	capNumber := 1
	spaceCounter := 0
	newString := s
	editedString := ""

	if strings.Contains(s, "(low") {
		capIndex = strings.Index(s, "(low")
		capNumber = int(s[capIndex+6]) - 48

		for i := capIndex - 2; i >= 0; i-- {
			if newString[i] == ' ' || i == 0 {
				spaceCounter++
				if spaceCounter == 1 {
					a := ""
					if i != 0 {
						a = string(newString[:i])
					}

					b := string(newString[i : capIndex+6])
					c := string(newString[capIndex+6:])
					// fmt.Printf("a is: %v\n", a)
					// fmt.Printf("b is: %v\n", b)
					// fmt.Printf("c is: %v\n", c)
					editedString = ToLower(b)

					newString = a + editedString + c
					newString = strings.Replace(newString, "(low)", "", 1)
					// fmt.Printf("newString is: %v\n", newString)
				}

				if spaceCounter == capNumber {
					a := string(newString[:i])
					b := string(newString[i : capIndex-1])
					c := string(newString[capIndex+8:])
					// fmt.Printf("-a is: %v\n", a)
					// fmt.Printf("-b is: %v\n", b)
					// fmt.Printf("-c is: %v\n", c)
					editedString = ToLower(b)
					newString = a + editedString + c
					// fmt.Printf("-newString is: %v\n", newString)
				}
			}
		}
	}
	if strings.Contains(newString, "(low") {
		newString = CheckLow(newString)
	}
	// fmt.Printf("returning string is: %v\n", newString)

	return newString
}
