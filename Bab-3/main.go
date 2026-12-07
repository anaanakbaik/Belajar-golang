package main

import "fmt"

func main() {
	var usia int = 25 //menyimpan nilai usia sebagai bilangan bulat (integer) dengan tipe data int. Variabel ini digunakan untuk menyimpan informasi tentang usia seseorang.
var tinggi float32 = 175.5 //menyimpan nilai tinggi badan sebagai bilangan desimal (floating-point) dengan tipe data float32. Variabel ini digunakan untuk menyimpan informasi tentang tinggi badan seseorang.
var nama string = "Golang" //menyimpan nilai nama sebagai teks (string) dengan tipe data string. Variabel ini digunakan untuk menyimpan informasi tentang nama seseorang.
pesan := `Halo,
Ini adalah teks
dengan banyak baris.` //menyimpan nilai pesan sebagai teks multi-baris (string) dengan tipe data string. Variabel ini digunakan untuk menyimpan informasi tentang pesan yang ingin ditampilkan.
var aktif bool = true //menyimpan nilai aktif sebagai nilai boolean (true atau false) dengan tipe data bool. Variabel ini digunakan untuk menyimpan informasi tentang status aktivitas seseorang.
nama = "Belajar Golang"
umur := 20
lulus := true //deklarasi variabel dengan tipe data yang berbeda-beda. Variabel nama menyimpan teks (string), umur menyimpan bilangan bulat (integer), dan lulus menyimpan nilai boolean (true atau false). Variabel-variabel ini digunakan untuk menyimpan informasi tentang seseorang, seperti nama, umur, dan status kelulusan.
var angka int
fmt.Println(angka) // Output: 0
var x int = 10
var y float64 = float64(x)

fmt.Println(tinggi) // Output: 175.5
fmt.println(nama) // Output: Golang
fmt.Println(pesan) // Output: Halo, Ini adalah teks dengan banyak baris.
fmt.Println(aktif)
fmt.Println(umur, lulus) // Output: Belajar Golang 20 true
fmt.Println(x, y) // Output: 10 10.0
fmt.Println(usia) // Output: 25
    fmt.Println("Hello, World!")
}
