package main

import "fmt"

// fungsi format rupiah 
func formatRupiah(n int) string {
	return fmt.Sprintf("Rp.%d", n)
}

func main() {
	// daftar produk
	products := []string{"Pulpen", "Pensil", "Buku", "Spidol", "Map Plastik", "Penghapus"}
	prices := []int{3000, 2000, 5000, 7000, 4000, 1500}

	// keranjang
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
			fmt.Println("Menu tidak valid!")
			continue
		}

		if menu == 1 {
			fmt.Println("\nDaftar Produk:")
			for i := 0; i < len(products); i++ {
				fmt.Printf("%d. %-15s %s\n", i+1, products[i], formatRupiah(prices[i]))
			}

		} else if menu == 2 {
			for {
				fmt.Println("\nPilih produk:")
				for i := 0; i < len(products); i++ {
					fmt.Printf("%d. %-15s %s\n", i+1, products[i], formatRupiah(prices[i]))
				}

				fmt.Print("Masukkan nomor produk: ")
				fmt.Scan(&pilih)

				if pilih < 1 || pilih > len(products) {
					fmt.Println("Input salah!")
					continue
				}

				fmt.Print("Masukkan jumlah: ")
				fmt.Scan(&jumlah)

				if jumlah < 1 {
					fmt.Println("Jumlah tidak valid!")
					continue
				}

				cartProduk = append(cartProduk, products[pilih-1])
				cartJumlah = append(cartJumlah, jumlah)
				total += prices[pilih-1] * jumlah

				fmt.Println("Produk berhasil ditambahkan.")
				break
			}

		} else if menu == 3 {
			fmt.Println("\n================================")
			fmt.Println("        STRUK PEMBELIAN         ")
			fmt.Println("   E-Commerce Alat Tulis Kampus ")
			fmt.Println("================================")

			if len(cartProduk) == 0 {
				fmt.Println("Keranjang kosong.")
			} else {
				fmt.Println("Barang        Qty   Subtotal")
				fmt.Println("--------------------------------")

				for i := 0; i < len(cartProduk); i++ {
					harga := prices[getIndex(products, cartProduk[i])]
					subtotal := harga * cartJumlah[i]
					fmt.Printf("%-13s %3d   %s\n",
						cartProduk[i],
						cartJumlah[i],
						formatRupiah(subtotal))
				}

				fmt.Println("--------------------------------")
				fmt.Printf("TOTAL BELANJA : %s\n", formatRupiah(total))
				fmt.Println("================================")
				fmt.Println("Terima kasih telah berbelanja!")
			}

		} else if menu == 4 {
			fmt.Println("Terima kasih sudah menggunakan aplikasi!")
			break
		}
	}
}

// fungsi mencari index produk
func getIndex(arr []string, target string) int {
	for i, v := range arr {
		if v == target {
			return i
		}
	}
	return -1
}
