package main

import "fmt"

func main() {
	var nama string = "Golang"
	var umur int = 25
	var status bool = true //menyimpan nilai status sebagai nilai boolean (true atau false) dengan tipe data bool. Variabel ini digunakan untuk menyimpan informasi tentang status seseorang.
	var kota = "Jakarta"   // otomatis bertipe string
	judul := "Belajar Golang"
	nilai := 90 // hanya bisa digunakan di dalam fungsi main() karena menggunakan short variable declaration (:=) yang hanya berlaku di dalam fungsi. Variabel ini digunakan untuk menyimpan informasi tentang nilai seseorang.
	var a, b, c int = 1, 2, 3
	x, y, z := "A", "B", "C"
	var jumlah int = 10
	jumlah = 15 //untuk mengubah nilai variabel jumlah menjadi 15. Variabel ini digunakan untuk menyimpan informasi tentang jumlah sesuatu.
	var versi = "1.0.0"
	fmt.Println("Hello, World!")
	// semua variabel harus dipakai, kalau tidak Go akan error saat compile
	fmt.Println(nama, umur, status, kota)
	fmt.Println(judul, nilai)
	fmt.Println(a, b, c)
	fmt.Println(x, y, z)
	fmt.Println(jumlah, versi)
}
