package conditions
import "fmt"

/*
In Go language, the select statement is just like a switch statement,
but in the select statement, the case statement refers to communication, i.e. sent or receive operation on the channel. Syntax:
select{

case SendOrReceive1: // Statement
case SendOrReceive2: // Statement
case SendOrReceive3: // Statement
.......
default: // Statement
*/
func Practiceselect(){

	// Creating a channel
    // Here  deadlock arises because
    // no goroutine is writing
    // to this channel so, the select 
    // statement has been blocked forever
	// default statement prevents this deadlock
    //c := make(chan int)   
	var c chan int
	select {
		case x1 := <-c:
			fmt.Println(x1)
		default:
			println("default case executed")
	} 

}