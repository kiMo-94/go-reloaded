package piscine

func Capitalize(s string) string {
	var capitalized bool = true
	var result string

	s = ToLower(s)

	for _, char := range s {
		if capitalized {
			result += ToUpper(string(char))
			capitalized = false
		} else {
			result += string(char)
		}
		if !((char > 64 && char < 91) || (char > 96 && char < 123) || (char > 47 && char < 58)) { // if it's outside ascii alphabet values
			capitalized = true
		}
	}
	return result
}
