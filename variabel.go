package main

import "fmt"

func main() {
	variabel("Darwin", "Sibarani", 23)
}

func variabel(fn string, ln string, age int) {

	var firstName string = fn
	lastName := ln
	name := age

	fmt.Print(firstName + " ")
	fmt.Println(lastName)
	fmt.Print("Umur :")
	fmt.Print(name)
}
