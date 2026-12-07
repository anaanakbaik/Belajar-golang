package main

import "fmt"

func main() {
	a := 10
	b := 3
	fmt.Println(a + b) // Output: 13
	fmt.Println(a % b) // Output: 1 oprasi aritmatika penjumlahan dan modulus
	x := 5
	y := 7
	fmt.Println(x < y)  // true
	fmt.Println(x == y) // false menghasilkan nilai boolean (true atau false) berdasarkan perbandingan antara dua nilai. Variabel x dan y digunakan untuk menyimpan bilangan bulat (integer) yang akan dibandingkan.
	p := true
	q := false
	fmt.Println(p && q) // false
	fmt.Println(p || q) // true
	fmt.Println(!p)     // false menggabungkan kondisi boolean (true atau false) menggunakan operator logika AND (&&), OR (||), dan NOT (!). Variabel p dan q digunakan untuk menyimpan nilai boolean yang akan digabungkan.
	fmt.Println("Hello, World!")
}
