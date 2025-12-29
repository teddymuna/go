package arrandslice
import (
	"fmt"
	"unsafe"
)


func copySlice(){
	// Copying one Slice into another Slice, using copy function.
	var x = []int{5,6,7,8}
	y := make([]int, len(x))
	count := copy(y, x)

	fmt.Println("X is: ", x)
	fmt.Println("Y is: ", y)
	fmt.Println("Number of Items copied:", count)
} 

func passSliceToFunction(x[] int ){
	// slice passed as reference
	for i := range x{
		x[i] *= 2
	} 
}

func appendElement(e[]int, y int)[]int{
	return append(e, y)
}

func modifySlicePtr(s *[]int){
	*s = append(*s, 0) 
	//*s = append(*s, 0) store updated slice back to caller
} 
func MoreSlice(){
	fmt.Println("Inside More Slice")
	s :=[]int{2,3,4,3}  
	copySlice()
	passSliceToFunction(s)
	fmt.Println("S is: ", s, unsafe.Pointer(&s))

	s2 := appendElement(s, 10)
	fmt.Println("Modified element: ", s2, unsafe.Pointer(&s2))
	modifySlicePtr(&s)
	fmt.Println("Modifed S is: ", s, unsafe.Pointer(&s))


} 