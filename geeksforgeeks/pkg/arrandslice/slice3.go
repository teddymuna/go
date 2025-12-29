package arrandslice
import (
	"fmt"
	"sort"
	"bytes"
)

func ExtraSlice(){
	fmt.Println("ExtraSlice")
	sortSlice()
	trimBytesSlice()
	bytesSeparate()
} 

func sortSlice(){
	s := []int{23, 11,634, 5, 3, 1, 0}	
	fmt.Println("Unsorted:", s)
	sort.Ints(s)
	fmt.Println("Sorted:", s)    
	fmt.Println("Sorted:", sort.IntsAreSorted(s))
} 

func trimBytesSlice(){

	s := []byte{'!', 'b', 'c', 'd', 'e', 'f', 'g', '#'}
	trim := bytes.Trim(s, "!#")
	fmt.Printf("\nOriginal S: %s", s)
    fmt.Printf("\nNew trimmed Slice:%s\n", trim)
    
	byteslice := []byte(" Hello World ")
	trimmed := bytes.TrimSpace(byteslice) 
	fmt.Printf("\nOriginal S: %s", byteslice)
    fmt.Printf("\nNew trimmed Slice:%s\n", trimmed)
}

func bytesSeparate(){
	//Encoded strings, file contents, or byte streams that must be divided by a specific delimiter.
	s := []byte("a;b;c")
	parts := bytes.Split(s, []byte(";"))
	for _, v := range parts {
		fmt.Println(string(v))
	}
}
