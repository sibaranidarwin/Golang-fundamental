package main

import "fmt"

func main() {

	withoutParameter()
	withParameter("Darwin Sibarani", 23)
	fmt.Println("Hasil Pejumlahan :", withReturn(4, 9))
	jumlah, perkalian := withMultiReturnParameter(3, 4)
	fmt.Println("Hasil Multiple return value Penjumlahan :", jumlah)
	fmt.Println("Hasil Multiple return value Perkalian :", perkalian)
	pembagian := withReturnWithName(8, 4)
	fmt.Print("Hasil Pembagian return value with name: ", pembagian)

}

func withoutParameter() {
	fmt.Println("Say Hello!")
}

func withParameter(nama string, umur int) {
	fmt.Println("Nama :", nama)
	fmt.Println("Umur :", umur)
}

func withReturn(a, b int) int {
	return a + b
}

func withMultiReturnParameter(a, b int) (int, int) {
	return a + b, a * b
}

func withReturnWithName(a, b int) (hasil int) {

	hasil = a / b
	return
}
