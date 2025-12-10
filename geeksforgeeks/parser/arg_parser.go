package parser

import (
	"fmt"
	"strings"
	"os"
	"reflect"
	"strconv"
)



func Parsestring(s string) []string {
	var m = strings.Split(s, ",")
	fmt.Println("Length of the Slice of Sting:", len(m))
	for index, fruit := range m {
		if len(fruit) > 0 {
			fmt.Printf("%d: %s\n", index, fruit)
		} 			
	}

	return m
}

func Parser(){
	fmt.Println("Full command: ", os.Args)        // full command line
	myargs := os.Args[1:]
	fmt.Println("Type of myArgs:", reflect.TypeOf(myargs))
	for _, arg := range myargs{
		num, err := strconv.Atoi(arg)
		if err == nil {
			fmt.Println("Int value of Arg:", num)
		} else {
			fmt.Println("Arg provided can not be converted to Int")
		}
		//fmt.Println("Arg provided:", arg, reflect.TypeOf(arg))
		//fmt.Println("Int version of arg", reflect.TypeOf(num))

	}	
    fmt.Printf("CMD %s, and Type, %T\n", myargs, myargs)   
}