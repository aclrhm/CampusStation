//PSEUDOCODE
// START

// FUNCTION formatRupiah(n):
//     ubah n menjadi string str
//     buat list kosong result

//     // proses membalik digit dan menambahkan titik tiap 3 angka
//     FOR i dari index terakhir str hingga 0:
//         tambahkan karakter str[i] ke result
//         jika jumlah digit yang sudah ditambahkan kelipatan 3
//             dan i bukan digit pertama:
//             tambahkan "." ke result
//     END FOR

//     balik isi result agar kembali normal
//     gabungkan isi result menjadi satu string
//     RETURN "Rp " + hasil gabungan

// END FUNCTION

// MAIN PROGRAM:

//     // daftar produk dan harga
//     products = ["Pulpen", "Pensil", "Buku", "Spidol", "Map Plastik", "Penghapus"]
//     prices = [3000, 2000, 5000, 7000, 4000, 1500]

//     // keranjang belanja
//     cartProduk = []
//     cartJumlah = []
//     total = 0

//     LOOP selamanya:

//         TAMPILKAN menu:
//             1. Lihat Produk
//             2. Tambah ke Keranjang
//             3. Checkout
//             4. Keluar

//         INPUT menu

//         JIKA menu tidak antara 1 dan 4:
//             tampilkan "Menu tidak valid"
//             CONTINUE ke awal loop

//         JIKA menu == 1:
//             tampilkan daftar produk dan harga dalam format rupiah


//         ELSE IF menu == 2:     // tambah ke keranjang
//             LOOP:
//                 tampilkan daftar produk
//                 INPUT pilih (nomor produk)

//                 jika pilih tidak valid:
//                     tampilkan "Input salah"
//                     ulangi loop

//                 INPUT jumlah barang

//                 jika jumlah < 1:
//                     tampilkan "Jumlah tidak valid"
//                     ulangi loop

//                 tambahkan products[pilih-1] ke cartProduk
//                 tambahkan jumlah ke cartJumlah
//                 total = total + (harga produk * jumlah)

//                 tampilkan "Produk berhasil ditambahkan"
//                 BREAK dari loop input produk


//         ELSE IF menu == 3:     // checkout
//             jika keranjang kosong:
//                 tampilkan "Keranjang kosong"
//             else:
//                 tampilkan "Detail belanja:"
//                 untuk setiap barang dalam cart:
//                     cari index produk berdasarkan nama
//                     hitung subtotal = harga * jumlah
//                     tampilkan: nama barang, jumlah, subtotal dalam rupiah

//                 tampilkan total belanja dalam format rupiah


//         ELSE IF menu == 4:     // keluar
//             tampilkan "Terima kasih sudah menggunakan aplikasi"
//             BREAK dari loop utama

//     END LOOP

// END PROGRAM

// HELPER FUNCTION:
// FUNCTION getIndex(arr, target):
//     FOR i dari 0 sampai panjang arr:
//         jika arr[i] == target:
//             return i
//     return -1
// END FUNCTION


package main

import (
	"fmt"
	"strings"
)

// fungsi format rupiah
func formatRupiah(n int) string {
	str := fmt.Sprintf("%d", n)
	var result []string

	for i, j := len(str)-1, 0; i >= 0; i, j = i-1, j+1 {
		result = append(result, string(str[i]))
		if j%3 == 2 && i != 0 {
			result = append(result, ".")
		}
	}

	// balik string
	for i, j := 0, len(result)-1; i < j; i, j = i+1, j-1 {
		result[i], result[j] = result[j], result[i]
	}

	return "Rp " + string(strings.Join(result, ""))
}

func main() {
	// daftar produk
	products := []string{"Pulpen", "Pensil", "Buku", "Spidol", "Map Plastik", "Penghapus"}
	prices := []int{3000, 2000, 5000, 7000, 4000, 1500}

	// keranjang (nama barang + jumlah)
	cartProduk := []string{}
	cartJumlah := []int{}
	total := 0

	var menu, pilih, jumlah int

	for {
		fmt.Println("\n=== E-Commerce Alat Tulis Kampus ===")
		fmt.Println("1. Lihat Produk")
		fmt.Println("2. Tambah ke Keranjang")
		fmt.Println("3. Checkout")
		fmt.Println("4. Keluar")
		fmt.Print("Pilih menu: ")
		fmt.Scan(&menu)

		// validasi menu
		if menu < 1 || menu > 4 {
			fmt.Println("Menu tidak valid! Coba lagi.")
			continue
		}

		if menu == 1 {
			fmt.Println("\nDaftar Produk:")
			for i := 0; i < len(products); i++ {
				fmt.Printf("%d. %s - %s\n", i+1, products[i], formatRupiah(prices[i]))
			}

		} else if menu == 2 {
			for {
				fmt.Println("\nPilih produk yang ingin dibeli:")
				for i := 0; i < len(products); i++ {
					fmt.Printf("%d. %s - %s\n", i+1, products[i], formatRupiah(prices[i]))
				}
				fmt.Print("Masukkan nomor produk: ")
				fmt.Scan(&pilih)

				if pilih < 1 || pilih > len(products) {
					fmt.Println("Input salah! Coba lagi.")
					continue
				}

				fmt.Print("Masukkan jumlah barang: ")
				fmt.Scan(&jumlah)

				if jumlah < 1 {
					fmt.Println("Jumlah tidak valid!")
					continue
				}

				// masukkan ke keranjang
				cartProduk = append(cartProduk, products[pilih-1])
				cartJumlah = append(cartJumlah, jumlah)
				total += prices[pilih-1] * jumlah

				fmt.Println("Produk berhasil ditambahkan!")
				break
			}

		} else if menu == 3 {
			fmt.Println("\n=== Checkout ===")
			if len(cartProduk) == 0 {
				fmt.Println("Keranjang kosong.")
			} else {
				fmt.Println("Detail belanja:")
				for i := 0; i < len(cartProduk); i++ {
					sub := prices[getIndex(products, cartProduk[i])] * cartJumlah[i]
					fmt.Printf("- %s x%d = %s\n", cartProduk[i], cartJumlah[i], formatRupiah(sub))
				}
				fmt.Printf("\nTotal: %s\n", formatRupiah(total))
			}

		} else if menu == 4 {
			fmt.Println("Terima kasih sudah menggunakan aplikasi!")
			break
		}
	}
}

// helper untuk mencari index produk berdasarkan nama
func getIndex(arr []string, target string) int {
	for i, v := range arr {
		if v == target {
			return i
		}
	}
	return -1
}
