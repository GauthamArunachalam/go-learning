package main 

import (
	"fmt"
	"example.com/greetings"
)

func main() {
	message := greetings.Hello("Go Caller")
	fmt.Println(message)
}