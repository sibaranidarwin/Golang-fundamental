package main

import (
	"fmt"
)

func main() {
	typeString("Darwin Sibarani")
	typeInteger(23)
	typeDecimal(10500.75)
}

// fungsi untuk menampilkan string
func typeString(nama string) {
	fmt.Printf("Nama   : %s\n", nama)
}

// fungsi untuk menampilkan integer
func typeInteger(age int) {
	fmt.Printf("Umur   : %d\n", age)
}

// fungsi untuk menampilkan float/decimal
func typeDecimal(saldo float64) {
	fmt.Printf("Saldo  : %.2f\n", saldo)
}
