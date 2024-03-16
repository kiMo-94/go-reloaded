/*
*** done ***	(hex): "1E (hex) files were added" -> "30 files were added"

*** done ***	(bin): "It has been 10 (bin) years" -> "It has been 2 years"   0000101

*** done ***	(up): "Ready, set, go (up) !" -> "Ready, set, GO !"

*** done ***	(low): "I should stop SHOUTING (low)" -> "I should stop shouting"

*** done ***	(cap): "Welcome to the Brooklyn bridge (cap)" -> "Welcome to the Brooklyn Bridge"

*** done ***	For (low), (up), (cap); (low, <number>): "This is so exciting (up, 2)" -> "This is SO EXCITING")

*** done *** 	Punctuations . , ! ? : and ;  "I was sitting over there ,and then BAMM !!" -> "I was sitting over there, and then BAMM!!"

*** done *** 	Groups of punctuation ... or !?: "I was thinking ... You were right" -> "I was thinking... You were right".
				Punctuation mark ': "' awesome '" -> "'awesome'")

*** done *** 	More than one word between ' ': "' I am the most well-known homosexual in the world '" -> "'I am the most well-known homosexual in the world'"

Every instance of "a" -> "an" if vowel (a, e, i, o, u) or a h: "A amazing rock!" -> "An amazing rock!"


The tool you are about to build will receive as arguments the name of a file containing a text that needs some modifications (the input)
and the name of the file the modified text should be placed in (the output).

$ cat sample.txt
it (cap) was the best of times, it was the worst of times (up) , it was the age of wisdom, it was the age of foolishness (cap, 6) , it was the epoch of belief, it was the epoch of incredulity, it was the season of Light, it was the season of darkness, it was the spring of hope, IT WAS THE (low, 3) winter of despair.
$ go run . sample.txt result.txt
$ cat result.txt
It was the best of times, it was the worst of TIMES, it was the age of wisdom, It Was The Age Of Foolishness, it was the epoch of belief, it was the epoch of incredulity, it was the season of Light, it was the season of darkness, it was the spring of hope, it was the winter of despair.
$ cat sample.txt
Simply add 42 (hex) and 10 (bin) and you will see the result is 68.
$ go run . sample.txt result.txt
$ cat result.txt
Simply add 66 and 2 and you will see the result is 68.
$ cat sample.txt
There is no greater agony than bearing a untold story inside you.
$ go run . sample.txt result.txt
$ cat result.txt
There is no greater agony than bearing an untold story inside you.
$ cat sample.txt
Punctuation tests are ... kinda boring ,don't you think !?
$ go run . sample.txt result.txt
$ cat result.txt
Punctuation tests are... kinda boring, don't you think!?


*/

package main

import (
	"fmt"
	"log"
	"os"
	"piscine"
)

func main() {
	args := os.Args[1:]
	lenOfArg := len(args)

	file1, err := os.ReadFile("sample.txt")
	sample := string(file1)

	if lenOfArg <= 1 {
		fmt.Println("Not enough arguments")
		return
	} else if lenOfArg == 2 && args[0] != "sample.txt" {
		fmt.Println("Wrong file name for the first argument - should be sample.txt")
		return
	} else if lenOfArg == 2 && args[1] != "result.txt" {
		fmt.Println("Wrong file name for the second argument - should be result.txt")
		return
	} else if lenOfArg > 2 {
		fmt.Println("Too many arguments")
		return
	} else if err != nil {
		fmt.Printf("The mistake is: %v\n", err.Error())
		return
	}
	// fmt.Printf("Original string:\n%v\n", sample)
	sample = piscine.CheckAn(piscine.CheckBin(piscine.CheckHex(piscine.CheckUp(piscine.CheckLow(piscine.CheckCap(sample))))))
	sample = piscine.CheckPunc(sample)

	fmt.Println()

	result := os.Args[2]
	// save content to new file
	errout := os.WriteFile(result, []byte(sample), 0666)
	if errout != nil {
		log.Fatal(err)
	}
	// fmt.Printf("Modified string:\n%v\n", sample)
}
