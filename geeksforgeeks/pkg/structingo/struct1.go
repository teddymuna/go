package structingo

import (
	"encoding/json"
	"fmt"
)

/*

Go automatically dereferences struct pointers.
p := &Person{Name: "Bob", Age: 25}
p.Age = 26  // No need to use (*p).Age

*/

type Person struct {
	Name string
	Age  int
}

// struct Address city & Zip
type Address struct {
	City string
	Zip  int
}

// struct Employee , use existing two structs and & Salary
type Employee struct {
	Person
	Address
	Salary float64
}

// value Reciever works on Cop
func (p Person) ValueAccept() string {
	p.Age++
	return fmt.Sprintf("%v (%v years)", p.Name, p.Age)
}

// pointer Reciever works on original
func (p *Person) PointerAccept() {
	p.Age++
}

func Printstruct() {
	p1 := Person{"Bob", 25}
	fmt.Println(p1)

	_ = p1.ValueAccept()
	fmt.Println("Working on Value reciever", p1)

	p2 := Person{"Hasset", 15}
	p2.PointerAccept()
	fmt.Println("Working on Value reciever", p2)

	e := Employee{}
	fmt.Println(e)
	e.Name = "John" // same as e.Person.Name
	e.Age = 25
	e.Salary = 100

	e.City = "New York" // same as e.Address.City
	e.Zip = 10001
	fmt.Println(e)
	fmt.Printf("%+v\n", e)

	b, _ := json.MarshalIndent(e, "", "  ")
	fmt.Println(string(b))

}
