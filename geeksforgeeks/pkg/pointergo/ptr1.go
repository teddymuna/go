package pointergo

import "fmt"

// declcare and utilization of pointer in GO
func PointerGo(){
	ponteringo()
    pointerTopointer()
	passPtr()
	recievePtr()
	passPtrUsingSlice()
	recieveStructPtr()
	createStrucUsingNew()
}

func ponteringo(){
	var x int = 10    // declare normal varaible
	var y *int = &x  // declare ptr, pointing to x
	fmt.Println(x, y)
	*y = 20 // change the value of x through y
	fmt.Println(x) // prints 20
	x+=1
	fmt.Println(x, y)

	var a *int // declare ptr, not pointing to any variable
	fmt.Println(a, a == nil) // prints <nil> true

} 

func pointerTopointer(){
	var x int = 10
	var y *int = &x
	var z **int = &y  
	fmt.Println(x, y, &y, z) //10 0xc0000123a8 0xc00007c038 0xc00007c038
	fmt.Println(x, *y, **z) //10 10 10
}

func passPtrToFunction(a *int){
	*a = 10
}

func passPtr() {
	var x int = 5
	var px *int = &x
	passPtrToFunction(px)
	fmt.Println("Newly changed value via ptr:", x) // prints 10

}

func recievePtr() {
	n := getPtr()
	fmt.Println("Value retracted from the Ptr: ",*n)
}

func getPtr() *int {
	var x int = 100
	return &x
}

func passPtrUsingSlice(){
	// define array
	s := [3]int{1,2,3}
	//using slice
	passArrayToFunction(s[:])
	fmt.Println(s)
}  
func passArrayToFunction(funcarr []int){
	funcarr[0] = 10
}

// define struct

type Car struct {
	brand string
	price int
}

func recieveStructPtr(){
	car1 := Car{"BMW", 100000}
	fmt.Println(car1.brand, car1.price,car1)
	changeCarPrice(&car1)
	fmt.Println(car1)
}

func changeCarPrice(c *Car){
	c.price = 200000
}


func createStrucUsingNew(){
	car1 := new(Car)
	car1.brand = "VW"
	car1.price = 100
	fmt.Println(*car1)

	car2 := Car{"Audi", 100000}
	//creating ptr to car2
	pointertocar2 := &car2
	pointertocar2.brand = "Porsche"
	pointertocar2.price = 200
	car2.brand = "Mercedes"
	fmt.Println(pointertocar2.brand, pointertocar2.price)
}

