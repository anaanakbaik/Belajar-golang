	package main

	import "fmt"

	func main() {
	nilai := 85

	if nilai >= 90 {
    fmt.Println("Nilai A")
	} else if nilai >= 80 {
    fmt.Println("Nilai B")
	} else {
    fmt.Println("Nilai C atau di bawahnya")
	} //menjalankan blok code tertentu berdasarkan kondisi yang diberikan. Variabel nilai digunakan untuk menyimpan nilai yang akan dievaluasi dalam percabangan if-else if-else.
	hari := "Senin"

	switch hari {
	case "Senin":
    fmt.Println("Awal minggu")
	case "Sabtu", "Minggu":
    fmt.Println("Weekend!")
	default:
    fmt.Println("Hari biasa")
	} //mencetak satu nilai berdasarkan kondisi yang diberikan. Variabel hari digunakan untuk menyimpan nama hari yang akan dievaluasi dalam percabangan switch-case.
	for i := 0; i < 5; i++ {
    fmt.Println(i)
	}
	for {
    fmt.Println("Terus jalan...")
    break // keluar dari loop
	}
	angka := []int{1, 2, 3, 4}

	for index, value := range angka {
    fmt.Println(index, value)
	}
	for _, value := range angka {
    fmt.Println(value) 
	} //hanya punya satu kata kunci untuk perulangan, yaitu for. Variabel i digunakan sebagai penghitung dalam perulangan pertama, sedangkan variabel index dan value digunakan untuk menyimpan indeks dan nilai dari elemen dalam slice angka pada perulangan kedua dan ketiga.

    fmt.Println("Hello, World!")
	}
