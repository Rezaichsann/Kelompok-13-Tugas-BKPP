package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	reader := bufio.NewReader(os.Stdin)

	var namaKategori, namaKelas string
	var kategori, kelas, jumlahTiket int
	var hargaFilm, biayaKelas int

	fmt.Println("==========================================")
	fmt.Println("     SISTEM RESERVASI TIKET BIOSKOP       ")
	fmt.Println("==========================================")

	// Input nama dengan spasi
	fmt.Print("Masukkan Nama Pemesan : ")
	nama, _ := reader.ReadString('\n')
	nama = strings.TrimSpace(nama)

	// Pilihan Kategori Film
	fmt.Println("\nPilih Kategori Film:")
	fmt.Println("1. Reguler (2D) - Rp 40.000")
	fmt.Println("2. 3D           - Rp 55.000")
	fmt.Println("3. IMAX         - Rp 75.000")
	fmt.Print("Masukkan pilihan (1-3): ")
	fmt.Scan(&kategori)

	switch kategori {
	case 1:
		namaKategori = "Reguler (2D)"
		hargaFilm = 40000
	case 2:
		namaKategori = "3D"
		hargaFilm = 55000
	case 3:
		namaKategori = "IMAX"
		hargaFilm = 75000
	default:
		fmt.Println("\n[Error] Kategori film tidak valid. Program dihentikan.")
		return
	}

	// Pilihan Kelas Tempat Duduk
	fmt.Println("\nPilih Kelas Tempat Duduk:")
	fmt.Println("1. Regular Seat   (+ Rp 0)")
	fmt.Println("2. Sweetbox       (+ Rp 25.000)")
	fmt.Println("3. Premiere / VIP (+ Rp 50.000)")
	fmt.Print("Masukkan pilihan (1-3): ")
	fmt.Scan(&kelas)

	switch kelas {
	case 1:
		namaKelas = "Regular Seat"
		biayaKelas = 0
	case 2:
		namaKelas = "Sweetbox"
		biayaKelas = 25000
	case 3:
		namaKelas = "Premiere / VIP"
		biayaKelas = 50000
	default:
		fmt.Println("\n[Error] Kelas tempat duduk tidak valid. Program dihentikan.")
		return
	}

	// Input Jumlah Tiket
	fmt.Print("\nMasukkan Jumlah Tiket : ")
	fmt.Scan(&jumlahTiket)

	if jumlahTiket <= 0 {
		fmt.Println("\n[Error] Jumlah tiket minimal 1.")
		return
	}

	// Kalkulasi Biaya
	subtotal := float64((hargaFilm + biayaKelas) * jumlahTiket)
	var diskon float64

	if jumlahTiket >= 4 {
		diskon = subtotal * 0.10
	} else {
		diskon = 0
	}

	totalBayar := subtotal - diskon

	// Output Struk
	fmt.Println("\n==========================================")
	fmt.Println("          STRUK RESERVASI TIKET           ")
	fmt.Println("==========================================")
	fmt.Printf("Nama Pemesan  : %s\n", nama)
	fmt.Printf("Kategori Film : %s\n", namaKategori)
	fmt.Printf("Kelas Kursi   : %s\n", namaKelas)
	fmt.Printf("Jumlah Tiket  : %d tiket\n", jumlahTiket)
	fmt.Println("------------------------------------------")
	fmt.Printf("Subtotal      : Rp %.0f\n", subtotal)
	fmt.Printf("Diskon (10%%)  : Rp %.0f\n", diskon)
	fmt.Printf("Total Bayar   : Rp %.0f\n", totalBayar)
	fmt.Println("==========================================")
}
