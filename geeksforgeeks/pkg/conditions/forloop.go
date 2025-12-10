package conditions
import "fmt"

func Forloop() {
	 //traditional for loop
	for i :=0; i <3; i++{
		fmt.Println("I is:", i)
	}
	
	//For loop that acts as while
	j :=0
	for j <2 {
		fmt.Println("J is:", j)
		j++
	}
	
	// for Loop that uses range
	arrvar := []string {"Teddy", "Raki", "Hasset", "Maraki"}
	for index, name := range arrvar{
		fmt.Printf("Index: %d and Name: %s\n", index, name)
	}
	
	// For loop for Map(key value pair, unordered colleciton)
	mmap := map[int]string {10: "TEN", 20: "TWENTY"}
	for index, val := range mmap{
		fmt.Printf("Index: %d & Value %s\n", index, val)
	}
	
	/*
	Parentheses are not used around the three statements of a for loop.
	The curly braces are mandatory in for loop.
	The opening brace should be in the same line in which post statement exists.
	If the array, string, slice, or map is empty, then for loop does not give an error and continue its flow.
	 Or in other words, if the array, string, slice, or map is nil then the number of iterations of the for loop is zero.
	*/
 
	}