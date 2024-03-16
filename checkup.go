package piscine

import (
	"strings"
)

func CheckUp(s string) string {
	// fmt.Println("******** Upping *******")
	capIndex := 0
	capNumber := 1
	spaceCounter := 0
	newString := s
	editedString := ""

	if strings.Contains(s, "(up") {
		capIndex = strings.Index(s, "(up")
		capNumber = int(s[capIndex+5]) - 48

		for i := capIndex - 2; i >= 0; i-- {
			if newString[i] == ' ' || i == 0 {
				spaceCounter++
				if spaceCounter == 1 {
					// fmt.Printf("spaceCounter is: %v\n", spaceCounter)
					a := ""
					if i != 0 {
						a = string(newString[:i])
					}
					b := string(newString[i : capIndex+5])
					c := string(newString[capIndex+5:])
					editedString = ToUpper(b)
					newString = a + editedString + c

					// fmt.Printf("a is: %v\n", a)
					// fmt.Printf("b is: %v ... editedString is: %v\n", b, editedString)
					// fmt.Printf("c is: %v\n", c)
					// fmt.Printf("before Replace: newString is: %v\n", newString)
					newString = strings.Replace(newString, "(UP)", "", 1)
					// fmt.Printf("after Replace: newString is: %v\n", newString)
				}

				if spaceCounter == capNumber {
					a := string(newString[:i])
					b := string(newString[i : capIndex-1])
					c := string(newString[capIndex+7:])
					editedString = ToUpper(b)
					newString = a + editedString + c
					// fmt.Printf("-a is: %v\n", a)
					// fmt.Printf("-b is: %v... editedString is: %v\n", b, editedString)
					// fmt.Printf("-c is: %v\n", c)
					// fmt.Printf("-newString is: %v\n", newString)
				}
			}
		}
	}
	if strings.Contains(newString, "(up") {
		// fmt.Println("...restarting...")
		newString = CheckUp(newString)
	}
	// fmt.Printf("returning string is: %v\n", newString)
	return newString
}
