package main

import (
	"fmt"
	"strings"
)

type Pengguna struct {
	Minat    string
	Keahlian string
}

type Karier struct {
	Nama     string
	Industri string
	Keahlian string
	Gaji     int
	Cocok    float64
}

var user Pengguna

var daftarKarier = []Karier{
	{"SoftwareDeveloper", "Teknologi", "Programming", 8000000, 0},
	{"DataAnalyst", "Teknologi", "SQL", 7000000, 0},
	{"GraphicDesigner", "Kreatif", "Design", 6000000, 0},
	{"DigitalMarketing", "Pemasaran", "Marketing", 6500000, 0},
	{"UIUXDesigner", "Teknologi", "Design", 7500000, 0},
}

func tampilkanPanduanInput() {
	fmt.Println("\n--- PANDUAN PENGISIAN ---")
	fmt.Println(">> Pilihan Minat (Industri) : Teknologi, Kreatif, Pemasaran")
	fmt.Println(">> Pilihan Keahlian         : Programming, SQL, Design, Marketing")
	fmt.Println("-------------------------")
}

func tampilkanPanduanKarier() {
	fmt.Println("\n--- DAFTAR KARIER ---")
	fmt.Println("1. SoftwareDeveloper")
	fmt.Println("2. DataAnalyst")
	fmt.Println("3. GraphicDesigner")
	fmt.Println("4. DigitalMarketing")
	fmt.Println("5. UIUXDesigner")
	fmt.Println("-----------------------------------")
}

func tambahData() {
	tampilkanPanduanInput()
	fmt.Print("Masukkan Minat Anda: ")
	fmt.Scan(&user.Minat)
	fmt.Print("Masukkan Keahlian Anda: ")
	fmt.Scan(&user.Keahlian)
	fmt.Println("\n[SUKSES] Data profil berhasil ditambahkan!")
}

func ubahData() {
	tampilkanPanduanInput()
	fmt.Print("Masukkan Minat Baru: ")
	fmt.Scan(&user.Minat)
	fmt.Print("Masukkan Keahlian Baru: ")
	fmt.Scan(&user.Keahlian)
	fmt.Println("\n[SUKSES] Data profil berhasil diperbarui!")
}

func hapusData() {
	user.Minat = ""
	user.Keahlian = ""
	fmt.Println("\n[SUKSES] Data profil berhasil dihapus!")
}

func hitungKecocokan() {
	for i := 0; i < len(daftarKarier); i++ {
		minatUser := strings.ToLower(user.Minat)
		skillUser := strings.ToLower(user.Keahlian)
		industriKarier := strings.ToLower(daftarKarier[i].Industri)
		skillKarier := strings.ToLower(daftarKarier[i].Keahlian)

		score := 0.0

		if minatUser == industriKarier {
			score += 50.0
		}
		if skillUser == skillKarier {
			score += 50.0
		}

		daftarKarier[i].Cocok = score
	}
}

func tampilRekomendasi() {
	if user.Keahlian == "" {
		fmt.Println("\n[PERINGATAN] Isi data profil di menu 1 terlebih dahulu.")
		return
	}
	hitungKecocokan()
	fmt.Println("\n===== REKOMENDASI KARIER =====")
	fmt.Println("Profil Anda | Minat:", user.Minat, "| Keahlian:", user.Keahlian)
	fmt.Println("-----------------------------------------")
	for i := 0; i < len(daftarKarier); i++ {
		fmt.Println("Nama Karier  :", daftarKarier[i].Nama)
		fmt.Println("Industri     :", daftarKarier[i].Industri)
		fmt.Println("Keahlian     :", daftarKarier[i].Keahlian)
		fmt.Println("Gaji         : Rp", daftarKarier[i].Gaji)
		fmt.Printf("Kecocokan    : %.0f%%\n", daftarKarier[i].Cocok)
		fmt.Println()
	}
}

func sequentialSearch() {
	var pilihan int
	var cari string
	ditemukan := false

	fmt.Println("\n=== PENCARIAN SEQUENTIAL ===")
	fmt.Println("1. Cari berdasarkan Nama Karier")
	fmt.Println("2. Cari berdasarkan Industri")
	fmt.Print("Pilihan: ")
	fmt.Scan(&pilihan)

	if pilihan == 1 {
		fmt.Print("Masukkan Nama Karier: ")
	} else if pilihan == 2 {
		fmt.Print("Masukkan Nama Industri: ")
	}

	fmt.Scan(&cari)
	cariLower := strings.ToLower(cari)

	for i := 0; i < len(daftarKarier); i++ {
		if pilihan == 1 && strings.ToLower(daftarKarier[i].Nama) == cariLower {
			fmt.Println("\n[DATA DITEMUKAN]")
			fmt.Println("Nama Karier :", daftarKarier[i].Nama)
			fmt.Println("Industri    :", daftarKarier[i].Industri)
			fmt.Println("Keahlian    :", daftarKarier[i].Keahlian)
			fmt.Println("Gaji        : Rp", daftarKarier[i].Gaji)
			ditemukan = true
		}

		if pilihan == 2 && strings.ToLower(daftarKarier[i].Industri) == cariLower {
			fmt.Println("\n[DATA DITEMUKAN]")
			fmt.Println("Nama Karier :", daftarKarier[i].Nama)
			fmt.Println("Industri    :", daftarKarier[i].Industri)
			fmt.Println("Keahlian    :", daftarKarier[i].Keahlian)
			fmt.Println("Gaji        : Rp", daftarKarier[i].Gaji)
			ditemukan = true
		}
	}

	if !ditemukan {
		fmt.Println("\nData tidak ditemukan.")
	}
}

func urutNama() {
	n := len(daftarKarier)
	for i := 0; i < n-1; i++ {
		min := i
		for j := i + 1; j < n; j++ {
			if strings.ToLower(daftarKarier[j].Nama) < strings.ToLower(daftarKarier[min].Nama) {
				min = j
			}
		}
		daftarKarier[i], daftarKarier[min] = daftarKarier[min], daftarKarier[i]
	}
}

func urutIndustri() {
	n := len(daftarKarier)
	for i := 0; i < n-1; i++ {
		min := i
		for j := i + 1; j < n; j++ {
			if strings.ToLower(daftarKarier[j].Industri) < strings.ToLower(daftarKarier[min].Industri) {
				min = j
			}
		}
		daftarKarier[i], daftarKarier[min] = daftarKarier[min], daftarKarier[i]
	}
}

func binarySearch() {
	var pilihan int
	var cari string
	ditemukan := false

	fmt.Println("\n=== PENCARIAN BINARY ===")
	fmt.Println("1. Cari berdasarkan Nama Karier")
	fmt.Println("2. Cari berdasarkan Industri")
	fmt.Print("Pilihan: ")
	fmt.Scan(&pilihan)

	if pilihan == 1 {
		fmt.Print("Masukkan Nama Karier: ")
	} else if pilihan == 2 {
		fmt.Print("Masukkan Nama Industri: ")
	}

	fmt.Scan(&cari)
	cariLower := strings.ToLower(cari)

	if pilihan == 1 {
		urutNama()
		low := 0
		high := len(daftarKarier) - 1

		for low <= high {
			mid := (low + high) / 2
			namaMid := strings.ToLower(daftarKarier[mid].Nama)

			if namaMid == cariLower {
				fmt.Println("\n[DATA DITEMUKAN]")
				fmt.Println("Nama Karier :", daftarKarier[mid].Nama)
				fmt.Println("Industri    :", daftarKarier[mid].Industri)
				fmt.Println("Keahlian    :", daftarKarier[mid].Keahlian)
				fmt.Println("Gaji        : Rp", daftarKarier[mid].Gaji)
				ditemukan = true
				break
			}

			if cariLower > namaMid {
				low = mid + 1
			} else {
				high = mid - 1
			}
		}

	} else if pilihan == 2 {
		urutIndustri()
		low := 0
		high := len(daftarKarier) - 1

		for low <= high {
			mid := (low + high) / 2
			industriMid := strings.ToLower(daftarKarier[mid].Industri)

			if industriMid == cariLower {
				ditemukan = true
				kiri := mid
				for kiri >= 0 && strings.ToLower(daftarKarier[kiri].Industri) == cariLower {
					fmt.Println("\n[DATA DITEMUKAN]")
					fmt.Println("Nama Karier :", daftarKarier[kiri].Nama)
					fmt.Println("Industri    :", daftarKarier[kiri].Industri)
					fmt.Println("Keahlian    :", daftarKarier[kiri].Keahlian)
					fmt.Println("Gaji        : Rp", daftarKarier[kiri].Gaji)
					kiri--
				}
				kanan := mid + 1
				for kanan < len(daftarKarier) && strings.ToLower(daftarKarier[kanan].Industri) == cariLower {
					fmt.Println("\n[DATA DITEMUKAN]")
					fmt.Println("Nama Karier :", daftarKarier[kanan].Nama)
					fmt.Println("Industri    :", daftarKarier[kanan].Industri)
					fmt.Println("Keahlian    :", daftarKarier[kanan].Keahlian)
					fmt.Println("Gaji        : Rp", daftarKarier[kanan].Gaji)
					kanan++
				}
				break
			}

			if cariLower > industriMid {
				low = mid + 1
			} else {
				high = mid - 1
			}
		}
	}

	if !ditemukan {
		fmt.Println("\nData tidak ditemukan.")
	}
}

func selectionSort() {
	hitungKecocokan()
	n := len(daftarKarier)
	for i := 0; i < n-1; i++ {
		max := i
		for j := i + 1; j < n; j++ {
			if daftarKarier[j].Cocok > daftarKarier[max].Cocok {
				max = j
			}
		}
		daftarKarier[i], daftarKarier[max] = daftarKarier[max], daftarKarier[i]
	}
	fmt.Println("\n[SUKSES] Daftar karier berhasil diurutkan berdasarkan KECOCOKAN!")
	tampilRekomendasi()
}

func insertionSort() {
	for i := 1; i < len(daftarKarier); i++ {
		key := daftarKarier[i]
		j := i - 1
		for j >= 0 && daftarKarier[j].Gaji < key.Gaji {
			daftarKarier[j+1] = daftarKarier[j]
			j--
		}
		daftarKarier[j+1] = key
	}
	fmt.Println("\n[SUKSES] Daftar karier berhasil diurutkan berdasarkan GAJI!")
	fmt.Println("\n===== URUTAN KARIER BERDASARKAN GAJI =====")
	for i := 0; i < len(daftarKarier); i++ {
		fmt.Printf("%d. %s - Rp %d\n", i+1, daftarKarier[i].Nama, daftarKarier[i].Gaji)
	}
}

func statistik() {
	if user.Keahlian == "" {
		fmt.Println("\n[PERINGATAN] Isi data profil terlebih dahulu pada menu 1.")
		return
	}
	hitungKecocokan()
	fmt.Println("\n===== STATISTIK KECOCOKAN =====")
	for i := 0; i < len(daftarKarier); i++ {
		fmt.Printf("- %s : %.0f%%\n", daftarKarier[i].Nama, daftarKarier[i].Cocok)
	}
}

func main() {
	var pilih int
	for {
		fmt.Println("\n=======================================")
		fmt.Println("   APLIKASI REKOMENDASI KARIER")
		fmt.Println("=======================================")
		fmt.Println("1. Tambah Data Profil")
		fmt.Println("2. Ubah Data Profil")
		fmt.Println("3. Hapus Data Profil")
		fmt.Println("4. Tampilkan Rekomendasi")
		fmt.Println("5. Cari Karier (Sequential)")
		fmt.Println("6. Cari Karier (Binary)")
		fmt.Println("7. Sortir Kecocokan (Selection)")
		fmt.Println("8. Sortir Gaji (Insertion)")
		fmt.Println("9. Statistik Kecocokan")
		fmt.Println("0. Keluar Aplikasi")
		fmt.Print("Pilih Menu (0-9): ")
		_, err := fmt.Scan(&pilih)
		if err != nil {
			fmt.Println("\n[ERROR] Harap masukkan ANGKA saja!")
			var bersihkanBuffer string
			fmt.Scanln(&bersihkanBuffer)
			continue
		}
		switch pilih {
		case 1: tambahData()
		case 2: ubahData()
		case 3: hapusData()
		case 4: tampilRekomendasi()
		case 5: sequentialSearch()
		case 6: binarySearch()
		case 7: selectionSort()
		case 8: insertionSort()
		case 9: statistik()
		case 0:
			fmt.Println("\nProgram selesai.")
			return
		default:
			fmt.Println("\n[ERROR] Pilihan tidak tersedia.")
		}
	}
}