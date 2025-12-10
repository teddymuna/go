package structingo
import "fmt"

// struct in Go
type Country struct {
	Name string
	Capital string
}
type Animal struct {
	Name string
	Age int
	Country
}	
func forloopingo() {
	// traditional for loop
	// for i := 0; i < 2; i++ {
	// 	fmt.Printf("I is %d. ", i)
	// }
	// for loop rangeOverInt 
	for i := range 2{
		fmt.Printf("I is %d. ", i)
	}
	// for loop that uses range
	arrvar := []string {"Raki", "Hasset", "Maraki"}
	for index, val := range arrvar{
		fmt.Printf("Index is: %d and Value: %s\n", index, val)
	}
	// for loop that acts as while
	i := 2
	for i <5{
		fmt.Printf("I is: %d\n", i)
		i++
	}
	// For loop for Map(key value pair, unordered colleciton)
	// Map in Go is a builtin data structure, that stores key-value pair m := make(map[int]string)
	mymap := make(map[int]string)
	mymap[1] = "Lion"
	mymap[2] = "Tiger"
	mymap[1] = "Åsna"
	fmt.Println(mymap, len(mymap), mymap[1])
	for key, val := range mymap{
		fmt.Printf("Key: %d, Value: %s\n", key, val)
	}
	// Checking value exist in map
	_, ok := mymap[3]
	fmt.Println("Checcking Zero Value", ok)
	val, ok := mymap[1]
	if ok{
		fmt.Println("Value is: ", val)
	}else{
		fmt.Println("Value not found")
	}
}	

func Practicemer() {
	forloopingo()
	animal1 := Animal{Name: "Liger", Age: 10, Country: Country{Name: "ETH", Capital: "AA"}}
	animal2 := Animal{"Cheetah", 20, Country{"Kenya", "Nairobi"}}
	fmt.Println(animal2)
	fmt.Println(animal1)	
}
