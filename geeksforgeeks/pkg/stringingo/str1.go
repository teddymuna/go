package stringingo

import (
	"fmt"
	"unicode/utf8"
	"strings"
)

func PracticeString() {
	accessPartStrings ()
	compareStrings()
	trimStrings()
	splitStrings()
}

func trimStrings() {
	//Trimming strings
	str1 := " @@Hello, Geeks!! "
	//fmt.Println("Trimmed string with cutset:", strings.Trim(str1, " @!"))
	//fmt.Println("Trimmed string:", strings.TrimSpace(str1))
    //fmt.Println("Trimmed left string:", strings.TrimLeft(str1," @@"))
	//fmt.Println("Trimmed right string:", strings.TrimRight(str1, "!! "))
	//fmt.Println("Trimmed prefix string:", strings.TrimPrefix(str1, " @"))
	//fmt.Println("Trimmed suffix string:", strings.TrimSuffix(str1, " Geeks!! "))
	x := strings.TrimSuffix(str1, "Geeks!! ")
	//Trimming strings
	fmt.Println("Trimmed str1 of X: ", x, len(x))	
}

func splitStrings() {
	//Splitting strings: returns slice[] 
	str1 :=  "Welcome,to,GeeksforGeeks"
	x :=  strings.Split(str1, ",")
	fmt.Println("Splitting strings:", x, len(x))
	// for i, v := range x {
	// 	fmt.Println(i, v)
	// }
    result := strings.SplitAfter(str1, ",")
	fmt.Println("Splitting stringsAfter:", result, len(result))
	fmt.Println("Count the str:", strings.Count(str1, ","))

}


func compareStrings() {
	//Comparing strings
	str1 := "Hello"
	str2 := "World"
	if str1 == str2 {
		fmt.Println("Strings are equal")
	} else {
		fmt.Println("Strings are not equal")
	}
	fmt.Println(strings.Compare(str1, str2))
	
}
func accessPartStrings () {
	//Accessing bytes of string
	mystr := "Hello ?"
	for i, c := range mystr {
		fmt.Printf("%c at index %d Bytes: %x\n", c, i, c)
	}
	fmt.Println("Length of string:", len(mystr), utf8.RuneCountInString(mystr))

}


