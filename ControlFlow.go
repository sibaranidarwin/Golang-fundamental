package main

import "fmt"

func main() {

	nilai := 85
	hari := "Senin"
	count := 5
	angka := []int{1, 2, 3, 4, 5}

	ifCondition(nilai)
	swiftCondition(hari)
	forStandar(count)
	forTanpaKondisi()
	forRangeArray(angka)
}

func ifCondition(nilai int) {

	if nilai >= 90 {
		fmt.Print("Nilai Darwin Sibarani A")
	} else if nilai >= 80 {
		fmt.Println("Nilai Darwin Sibarani B")
	} else {
		fmt.Print("Nilai Darwin Sibarani C")
	}
}

func swiftCondition(hari string) {

	switch hari {
	case "Senin":
		fmt.Println("Awal Minggu")
	case "Sabtu", "Minggu":
		fmt.Print("Weekend!")
	default:
		fmt.Print("Hari Biasa")
	}
}

func forStandar(count int) {
	for i := 0; i < count; i++ {
		fmt.Print(i)
	}
	fmt.Println("")
}

func forTanpaKondisi() {
	for {
		fmt.Println("Terus Jalan...")
		break
	}
}

func forRangeArray(angka []int) {
	// Dibutuhkan untuk melakukan iterasi pada array, slice, map,

	//Butuh Index saja
	for i := 0; i < len(angka); i++ {
		fmt.Print(i)
	}
	fmt.Println("")

	// Hanya Butuh Nilai nya saja
	for _, value := range angka {
		fmt.Print(value)
	}
	fmt.Println("")

	//Perulangan pakai range
	for index, v := range angka {
		fmt.Println("Index ", index, "Value ", v)
	}
	fmt.Println("")
}
