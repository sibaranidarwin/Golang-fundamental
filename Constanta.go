package main

import (
	"fmt"
)

func main() {

	const nama = "Darwin Sibarani"
	constanta_tanpe_tipe(nama)

	const umur int = 23
	constanta_dengan_tipe(umur)

	const (
		anak1 = 1
		anak2 = 2
		anak3 = 3
		anak4 = 4
		anak5 = 5
	)
	constanta_dengan_grup(anak1, anak2, anak3, anak4, anak5)

}

func constanta_tanpe_tipe(name string) {
	fmt.Print("Nama :")
	fmt.Println(name)
}

func constanta_dengan_tipe(age int) {
	fmt.Print("Umur :")
	fmt.Println(age)
}

func constanta_dengan_grup(anak1 int, anak2 int, anak3 int, anak4 int, anak5 int) {
	fmt.Print("Anak ke :")
	fmt.Println(anak3)
}
