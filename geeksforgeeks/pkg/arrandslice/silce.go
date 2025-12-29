package arrandslice
import (
    "fmt"
    "unsafe"
)/*
Slices in Go are a powerful and flexible data structure that can be used to represent arrays.
 They provide a more dynamic and efficient way to work with arrays, and they are widely 
 used in Go programs.
*/

func createSliceFromArray(){
	/*
     arr:      [4][5][6][7][8][10]
	 slice:       [5][6]
	 cap area:    [5][6][7][8][10]
	-------------------------
	Append(9) // append use the same array until capcity is exceed
	arr:      [4][5][6][9][8][10]
	slice:       [5][6][9]
	*/
	
	fmt.Println("Inside Slice.go")
	arr :=[6] int {4,5,6,7, 8, 10} // array: where size is fixed and has to be mentioned.
	mySlice := arr[1:3]

	//mySlice =  append(mySlice, 1,2,3)
	fmt.Println(mySlice, len(mySlice), cap(mySlice))
	mySlice = append(mySlice, 9)
	fmt.Println(arr)
	fmt.Println(mySlice)

} 

func createSlice(){
	// creates slice using make, s := make([]int, 3, 5), len 3 & cap of 5. 
	// (Go allocates an underlying array of size 5)
	// The last 2 elements are unused but reserved for future growth.
	// when append, go places new elements into the unused capacity
	// If xceed capacity → new underlying array is automatically allocated

	myslice := make([]int, 3 ,5)
	fmt.Println("Creating Slice: ", myslice)

    slice := []int{1, 2,3}
    fmt.Println("**************************")
    // Print the original pointer to the underlying array
    fmt.Printf("Original slice: %v\n", slice)
    fmt.Printf("Original backing array address: %p\n", unsafe.Pointer(&slice[0]))
    fmt.Printf("Original backing array address: %p\n", unsafe.Pointer(&slice[1]))
	//fmt.Printf("Original backing array address: %p\n", unsafe.Pointer(&slice[2]))
    fmt.Printf("Old capacity: %d\n", cap(slice)) // print new capacity

    // Append enough items to force a new allocation
    slice = append(slice, 4, 5, 6)

    // Print the new pointer to the underlying array
    fmt.Printf("New slice: %v\n", slice)
    fmt.Printf("New backing array address: %p\n", unsafe.Pointer(&slice[0]))
	fmt.Printf("New capacity: %d\n", cap(slice)) // print new capacity

    fmt.Println("**************************")
} 
func playSlice(){
	// Creating value slice 
	arr := [6]int{55, 66, 77, 88, 99, 22}
	slc := arr[1:4] 
	// Before modifying
	fmt.Println("Original_Array: ", arr)
	fmt.Println("Original_Slice: ", slc)
	//After modification 
	slc[0] = 100
	slc[1] = 1000
	slc[2] = 1000
	fmt.Println("\nNew_Array: ", arr)
	fmt.Println("New_Slice: ", slc)
	fmt.Println("Capacity: ", cap(slc))

	/*
	arr[1] = slc[0] = 100
    arr[2] = slc[1] = 1000
    arr[3] = slc[2] = 1000
	*/
} 

func Basicslice(){
	// Create Slice from an array
	createSliceFromArray()
	// create Slice from Scratch
	createSlice()
	playSlice()

}

/*

A slice in Go is a 24-byte header:

✔ Data → pointer to array element
✔ Len → number of elements visible
✔ Cap → number of elements available until array end


s := arr[200:500], // Go does NOT copy the elements. creates a slice header—a tiny 24-byte structure—that points to the original array.

✅ What Go does: No copying.A slice in Go is NOT an array.It’s a small struct that looks like this:

type slice struct {
    ptr  *T   // pointer to the first element
    len  int  // number of elements in the slice
    cap  int  // capacity from ptr to the end
}

s := arr[200:500].produces something like:
ptr → address of arr[200]
len = 300
cap = len(arr) - 200

Only the 24-byte header is created.None of the 300 items are copied.

This is extremely fast.

| Language   | Expression     | Copies Data? | Speed                | Memory Used      |
| ---------- | -------------- | ------------ | -------------------- | ---------------- |
| **Go**     | `arr[200:500]` | ❌ No         | **O(1)** (very fast) | Only 24 bytes    |
| **Python** | `arr[200:500]` | ✔ Yes        | **O(n)** (slower)    | 300 new elements |

*/