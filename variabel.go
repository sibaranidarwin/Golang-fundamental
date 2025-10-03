package main

import "fmt"

func main() {
	Variabel("Darwin", "Sibarani", 23)
}

func Variabel(fn string, ln string, age int) {

	var firstName string = fn
	lastName := ln
	name := age

	fmt.Print(firstName + " ")
	fmt.Println(lastName)
	fmt.Print("Umur :")
	fmt.Print(name)
}
