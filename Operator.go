package main

import "fmt"

func main() {

	m := 10
	n := 12
	p := false
	q := true

	operator_aritmatika(m, n)
	operator_perbandingan(m, n)
	operator_logika(p, q)
}

func operator_aritmatika(a int, b int) {
	fmt.Println("Hasil Penjumlahan = ", a+b)
}

func operator_perbandingan(x int, y int) {
	fmt.Println(x < y)
}

func operator_logika(j bool, k bool) {
	fmt.Print(j && k)
}
