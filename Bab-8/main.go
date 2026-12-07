package main

import "fmt"

// fungsi harus dideklarasikan di luar fungsi lain (level package)
func sapa() {
	fmt.Println("Halo dari fungsi!")
}

func halo(nama string) {
	fmt.Println("Halo", nama)
}

func tambah(a, b int) {
	fmt.Println("Hasil:", a+b)
}

func kali(a, b int) int {
	return a * b
}

func hitung(a, b int) (int, int) {
	return a + b, a * b
}

// named return value
func bagi(a, b int) (hasil int) {
	hasil = a / b
	return
}

func main() {
	sapa()
	halo("Golang")
	tambah(3, 4)

	hasil := kali(3, 4)
	fmt.Println(hasil) // Output: 12

	jumlah, perkalian := hitung(2, 5)
	fmt.Println("Jumlah:", jumlah)
	fmt.Println("Perkalian:", perkalian)

	fmt.Println("Bagi:", bagi(10, 2))

	// fungsi anonim (closure) boleh dideklarasikan di dalam fungsi
	f := func(nama string) {
		fmt.Println("Hai", nama)
	}
	f("Golang")

	fmt.Println("Hello, World!")
}
