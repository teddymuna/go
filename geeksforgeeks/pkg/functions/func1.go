package functions

import (
	"fmt"
    "strings"
    "sort"
)

func init(){
	fmt.Println("*******Init function@func1.go************")

}


func Simplefunc() {
	mystr := "Hello World"
	myslice := []int{11, 200, 33, 14, 5}
	sort.Ints(myslice)
	fmt.Println("myslice Sorted:", myslice )
	fmt.Println("Strings.Index: ", strings.Index(mystr,"W"))
}
/*
- Regualr Function
- Variadic Function
- Anonymous Function
*/

func Functioningo(a *int, b *int) int {
	*a =  *a * 2 // modify value of at memory address
	*b =  *b * 3 // modify value of at memory address
    fmt.Println("a:",*a,"b:",*b)
	return *b * *a
}

// Variadic, function that accept zero or variable args| None  
// ellipsis (...) are treated as slice inside function
// only one Variadic function parameter possible, it should be at last.
// empty slice ([]int{}). when None is passed
func VariadicFunctioningo(a ...int) int {
    fmt.Printf("Type: %T Value: %v\n", a, a)
	sum := 0
    for _, v := range a {
        sum += v
    }
    return sum
}

// Anonymous functions 
	//  creating inline functions, closures
	//passing and returning functions

// Returning ananomous function 
func AnonymousFunctioningo(a ...int) func() int {
    fmt.Printf("Type: %T Value: %v\n", a, a)
	sum := 0
    for _, v := range a {
        sum += v
    }
    return func() int {
        return sum
    }
}

func Anonymous(){
	// Passing ananomous function as argument
	var v = func(e, f string) string {
		return e + " " + f + " YOYO"
	}
	// Passing ananomous function as argument
	Passananomousasarg(v)

    }
	 
// passing anonymous function as argument
func Passananomousasarg(a func(string, string) string){
	fmt.Println(a("Hello", "World"))
}
