package piscine

func CheckAn(s string) string {
	// fmt.Println("******* checking An *******")
	vowel := []byte{'a', 'e', 'i', 'o', 'u'}
	sBytes := []byte(s)
	newString := string(sBytes)
	for i := 0; i < len(sBytes); i++ {
		for _, char := range vowel {
			if (sBytes[i] == 'a' || sBytes[i] == 'A') && sBytes[i+1] == ' ' && sBytes[i+2] == char {
				a := string(sBytes[:i+1])
				b := "n"
				c := string(sBytes[i+1:])
				newString = a + b + c

				// fmt.Println("a is:", a)
				// fmt.Println("b is:", b)
				// fmt.Println("c is:", c)
				// fmt.Println("newString is:", newString)
				// fmt.Println("Recursing...")
				newString = CheckAn(newString)
			}
		}

	}
	return newString
}
