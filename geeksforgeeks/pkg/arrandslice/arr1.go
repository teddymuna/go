package arrandslice

import "fmt"

/*
Array not famous as slice in go, but it is very similar to slice.
Array is fixed length, and it is not dynamic.
Array is value type, not reference type.
Array is not resizable, but slice is resizable.
Array is not hashable, but slice is hashable.
Array is not comparable, but slice is comparable.
Array is not comparable, but slice is comparable.
Array is not comparable, but slice is comparable.

Array used to store similar data type, and it is not recommended to use array.
Slice is recommended to use instead of array.
Two ways of declaring array: var arr [5]int, arr := [5]int{1,2,3,4,5}
array_name:= [length]Type{item1, item2, item3,...itemN}
using var declaration, you need to specify the length of the array.
using short declaration, it will automatically determine the length of the array.
*/
func Basicarr() {

	var arr [3]int
	arr[0] = 1
	arr[1] = 2
	arr[2] = 3

	for i := range len(arr) {
		fmt.Printf("Basic array:  %d ", arr[i])
	}
	fmt.Println()
	fmt.Println(arr)

	arr2 := [3]int{11, 22, 33}
	fmt.Println(arr2)
	// using elipsis to declare array
	arr3 := [...]int{111, 222, 333, 444, 555}
	fmt.Println("length of the array delcared using Elipsis: is", len(arr3), arr3)
	// array is value type, not reference type
	arr4 := arr3
	// change the value of the array
	arr4[0] = 666
	fmt.Println(arr3, arr4)
	// using make to declare array
	//arr4 := make([]int, 5)
	copyarray()
	passarrtofunction()

}
func copyarray() {
	fmt.Println("copy array")

}
func passarrtofunction() {
	fmt.Println("pass array to function")
}