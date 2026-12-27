package main

import "fmt"

func main() {
	var user, pw string
	var loginUser bool = false

	fmt.Println("LOGIN PAGE | XXI on Go")
	fmt.Println("===========================")

	// While-loop versi Golang (menggunakan for dengan kondisi)
	for !loginUser {
		fmt.Print("Username : ")
		fmt.Scan(&user)
		fmt.Print("Password : ")
		fmt.Scan(&pw)

		if (user == "robi" && pw == "12345") || (user == "aldo" && pw == "56789") {
			loginUser = true
			fmt.Println("Login Success !")
		} else {
			fmt.Println("Login Failed ! Coba lagi.")
			fmt.Println("---------------------------")
		}
	}

	var choose int
	var namaFilm string
	var jumlahTiket int
	var pilihSeat string
	var daftarKursi string

	// Menu pilihan film
	fmt.Println("===========================")
	fmt.Println("Best Movies 2026")
	fmt.Println("1. Doomsday")
	fmt.Println("2. Spiderman No Way Home")
	fmt.Println("3. Wanda Vision")
	fmt.Print("Select (1-4) : ")
	fmt.Scan(&choose)

	// Seleksi menu menggunakan if & nested if
	if choose >= 1 && choose <= 4 {
		if choose == 1 {
			namaFilm = "Doomsday"
		} else if choose == 2 {
			namaFilm = "Spiderman No Way Home"
		} else if choose == 3 {
			namaFilm = "Wanda Vision"
		}	else if choose == 4 {
			namaFilm = "The Batman"
		} else {
			namaFilm = "Unknown"
		}

		fmt.Println("You choose " + namaFilm)

		// Cetak denah kursi pakai nested for-loop
		fmt.Println("===========================")
		fmt.Println("Available Seats:")
		for baris := 9; baris >= 1; baris-- {
			for kolom := 'A'; kolom <= 'F'; kolom++ {
				fmt.Printf("%c%d ", kolom, baris)
			}
			fmt.Println()
		}
		fmt.Println("\n| Cinema Screen |")

		// Input jumlah tiket (nested if)
		fmt.Print("\nHow Many Ticket (1-4) : ")
		fmt.Scan(&jumlahTiket)

		if jumlahTiket >= 1 && jumlahTiket <= 4 {
			// For-loop input kursi sesuai jumlah tiket
			for i := 1; i <= jumlahTiket; i++ {
				fmt.Printf("Select Seat #%d (A1 - F9) : ", i)
				fmt.Scan(&pilihSeat)

				if i == 1 {
					daftarKursi = pilihSeat
				} else {
					daftarKursi = daftarKursi + ", " + pilihSeat
				}
			}

			// Tampilan ringkasan akhir
			fmt.Println("\n========================================")
			fmt.Println("TIKET BERHASIL DIPESAN")
			fmt.Println("========================================")
			fmt.Println("Film         :", namaFilm)
			fmt.Println("Jumlah Tiket :", jumlahTiket)
			fmt.Println("Kursi        :", daftarKursi)
			fmt.Println("========================================")
		} else {
			fmt.Println("Invalid Input. Jumlah tiket harus 1-4.")
		}
	} else {
		fmt.Println("Invalid Input. Pilihan film harus 1-3.")
	}
}
