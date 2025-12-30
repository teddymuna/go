package main

// A folder is a single Go package.

import (
	"fmt"
	//"myproj/pkg/displaytext"
	// "myproj/parser"
	// "myproj/pkg/arithmetic"
	// "myproj/pkg/conditions"
	"myproj/pkg/functions"
	"myproj/pkg/stringingo"

	// "myproj/pkg/stats"
	"myproj/pkg/arrandslice"
	"myproj/pkg/pointergo"
	"myproj/pkg/structingo"
)

// Keyword imoprt used to import packages other than built-in
// main no input parameter nor return
func main() {
	// parser.Parser()
	// fmt.Println(parser.Parsestring("apple,banana,cherry,"))

	// //displaytext.Displaytext()
	// fmt.Printf("Addition of 10 and 20 is %d", arithmetic.Add(10, 20))
	// fmt.Printf("\nMultiplication of 10 and 20 is %d", arithmetic.Mul(10, 20))
	// fmt.Println()

	// // Stats operations
	// nums := []float64{1, 2, 3, 4, 5}

	// fmt.Println("Mean:", stats.Mean(nums))
	// fmt.Println()

	// conditions.Forloop()
	// conditions.Practiceselect()
	// a := 2
	// b := 3
	// _ = functions.Functioningo(&a, &b)
	// fmt.Println("a:", a, "b:", b)
	// fmt.Println("Sum of int(1-4)", functions.VariadicFunctioningo(1, 2, 3, 4))
	// fmt.Println("Passing None", functions.VariadicFunctioningo())
	// fmt.Println(functions.AnonymousFunctioningo(1, 2, 3)())

	functions.Anonymous()
	//functions.Simplefunc()
	//structingo.Printstruct()
	structingo.Practicemer()
	arrandslice.Basicarr()
	arrandslice.Basicslice()
	arrandslice.MoreSlice()
	arrandslice.ExtraSlice()
	stringingo.PracticeString()
	pointergo.PointerGo()

	fmt.Println("End of main.go")
}
