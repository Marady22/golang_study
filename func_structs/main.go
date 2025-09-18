package main

import (
	"fmt"
)

type person struct {
	name string
	age  int
}

// defin a method (function with reciver)
func (p person) Greet() {
	fmt.Printf("Hello my name is %s\n and I'm %d.\n year old", p.name, p.age)
}

// defind method with pointer reciver
func (p person) HaveBirthday() {
	p.age++
	fmt.Printf("Happy Birthday %s\n. you are now %d.\n", p.name, p.age)
}

func main() {
	//create a struct instance
	person1 := person{name: "Marady", age: 24}

	//call struct function
	person1.Greet()
	person1.HaveBirthday()

	//call again and see update age
	person1.Greet()
}
