package piscine

func CheckPunc(s string) string {
	// fmt.Println("******** Punctuating *******")
	sBytes := []byte(s)
	newString := s

	punc := []string{",", ".", "!", "?", ":", ";"}
	//check for standard punctuation characters
	for i := 0; i < len(sBytes); i++ {
		for _, char := range punc {
			//if character in string is a punctuation and next character is a space, swap
			if string(sBytes[i]) == char && sBytes[i-1] == ' ' {
				// fmt.Println("char found:", char)
				sBytes[i], sBytes[i-1] = sBytes[i-1], sBytes[i]
				// fmt.Printf("swapped - sBytes[i-1]: %c\n", sBytes[i-1])
				// fmt.Printf("swapped - sBytes[i]: %c\n", sBytes[i-1])
				newStringA := string(sBytes[:i])
				newStringB := string(sBytes[i+1:])
				newString = newStringA + newStringB
				// fmt.Println("newStringA:", newStringA)
				// fmt.Println("newStringB:", newStringB)
				// fmt.Println("joining... newString is: ", newString)
			}
		}
	}

	//check for apostrophes
	apos := '\''
	// aposCounter := 0

	// isPair := false
	counter := 0
	newStringA := newString
	newStringB := ""

	for i := 0; i < len(sBytes)-1; i++ {
		// fmt.Print("loop")
		if i == len(sBytes)-1 {
			// fmt.Println("***** breaking ****")

			break
		}

		//work on first apostrophe
		if sBytes[i] == byte(apos) {
			// fmt.Printf("* 1st apostrophe *")
			counter++
			if sBytes[i] == byte(apos) && sBytes[i+1] == ' ' && counter < 2 {
				sBytes[i], sBytes[i+1] = sBytes[i+1], sBytes[i]
				newStringA = string(sBytes[:i-1])
				newStringB = string(sBytes[i+1:])
				// fmt.Println("newStringA:", newStringA)
				// fmt.Println("newStringB:", newStringB)
				newString = newStringA + " " + newStringB
				// fmt.Println("joining... newString is: ", newString)
			}
		}
	}

	//go over newStringB and fix second apostrophe
	bBytes := []byte(CheckSpace(newStringB))
	for i := 0; i < len(newStringB); i++ {
		// fmt.Printf("* 2nd apostrophe *")

		if bBytes[i] == byte(apos) && i != 0 && bBytes[i-1] == ' ' {
			// fmt.Println("bBytes is:", string(bBytes))
			// fmt.Printf("swapping... %c (i=%v) -><- %c (i=%v)\n", bBytes[i-1], i-1, bBytes[i], i)
			bBytes[i], bBytes[i-1] = bBytes[i-1], bBytes[i]

			// fmt.Println("bBytes is now:", string(bBytes))
			// fmt.Printf("swapped and ordered... %c (i=%v) --> %c (i=%v)\n", bBytes[i-1], i-1, bBytes[i], i)
			newStringB = string(bBytes[:len(bBytes)-1])
			//join both halves of the string into one
			newString = newStringA + " " + newStringB

			// fmt.Println("newStringA is:", newString)
			// fmt.Println("newStringB:", newString)
			// fmt.Println("joining... newString is: ", newString)
		}
	}

	// fmt.Println("newString is:", newString)
	//check for last character as space
	// sBytes = []byte(newString)
	if newString[len(newString)-1] == ' ' {
		// fmt.Println("******** last char is space *******")

		newString = newString[:len(newString)-1]
		// fmt.Println("last character = space... newString is:", newString)
	}

	//checking spaces
	newString = CheckSpace(newString)

	return newString
}

func CheckSpace(s string) string {
	punc := []string{",", ".", "!", "?", ":", ";"}
	sBytes := []byte(s)

	//check for "space-punc-space"
	for i := 0; i < len(s)-1; i++ {

		for _, char := range punc {
			if i > 0 && string(s[i]) == char && s[i-1] == ' ' {
				// fmt.Println("******** space punc *******")
				a := s[:i]
				b := s[i+1:]
				// fmt.Println("Rec a is:", a)
				// fmt.Println("Rec b is:", b)
				s = a + b
				// fmt.Println("Rec newString is:", s)
			}
		}

		//check for double spaces
		for i := 0; i < len(s)-1; i++ {

			if i == len(sBytes)-1 {
				break
			} else if s[i] == ' ' && s[i+1] == ' ' {
				// fmt.Println("******** double spaces  *******")
				c := s[:i]
				d := s[i+2:]
				// fmt.Println("c is: ", c)
				// fmt.Println("d is: ", d)
				s = c + " " + d
				// fmt.Println("--joining... newString is: ", s)

			}
		}

	}
	return s

}
