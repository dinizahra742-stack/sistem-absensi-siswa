package main

import "fmt"

const NMAX = 1000

// Tipe bentukan untuk data absensi siswa
type Absensi struct {
	Nama, Tanggal, Status string
}

// Tipe bentukan untuk data rekapitulasi kehadiran
type StatistikSiswa struct {
	Nama       string
	Hadir, Tot int
	Persentase float64
}

type TabAbsensi [NMAX]Absensi
type TabStatistik [NMAX]StatistikSiswa

var arrAbsen TabAbsensi
var nAbsen int

// --- 1. CRUD SEDERHANA ---

// Menambahkan data absensi ke array utama
func tambahData(nama, tanggal, status string) {
	if nAbsen < NMAX {
		arrAbsen[nAbsen] = Absensi{nama, tanggal, status}
		nAbsen++
		fmt.Println("Data ditambahkan!")
	}
}

// Mengubah status absensi menggunakan Binary Search Rekursif
func ubahData(nama, tanggal, statusBaru string) {
	insertionSortAbsen(true) // Array wajib terurut ascending
	idx := binarySearchRekursif(nama, tanggal, 0, nAbsen-1)
	if idx != -1 {
		arrAbsen[idx].Status = statusBaru
		fmt.Println("Data diubah!")
	} else {
		fmt.Println("Data tidak ditemukan")
	}
}

// Menghapus data absensi menggunakan Binary Search Rekursif
func hapusData(nama, tanggal string) {
	// Array wajib terurut ascending
	insertionSortAbsen(true)
	idx := binarySearchRekursif(nama, tanggal, 0, nAbsen-1)
	if idx != -1 {
		i := idx
		for i < nAbsen-1 {
			arrAbsen[i] = arrAbsen[i+1]
			i++
		}
		nAbsen--
		fmt.Println("Data dihapus!")
	} else {
		fmt.Println("Data tidak ditemukan.")
	}
}

// --- 2. SEARCHING ---

// Mencari indeks data menggunakan algoritma Sequential Search
func seqSearch(nama, tanggal string) int {
	idx := -1
	i := 0
	for i < nAbsen && idx == -1 {
		if arrAbsen[i].Nama == nama && arrAbsen[i].Tanggal == tanggal {
			idx = i
		}
		i++
	}
	return idx
}

// Mencari indeks data menggunakan Binary Search REKURSIF (Nilai Tambah)
func binarySearchRekursif(nama, tanggal string, kiri, kanan int) int {
	// Jika area pencarian habis dan data tidak ditemukan
	if kiri > kanan {
		return -1
	}

	tengah := (kiri + kanan) / 2

	// Jika data langsung ditemukan di titik tengah
	if arrAbsen[tengah].Nama == nama && arrAbsen[tengah].Tanggal == tanggal {
		return tengah
	}

	// Memecah area pencarian ke kiri atau ke kanan
	if arrAbsen[tengah].Nama > nama || (arrAbsen[tengah].Nama == nama && arrAbsen[tengah].Tanggal > tanggal) {
		return binarySearchRekursif(nama, tanggal, kiri, tengah-1)
	}
	return binarySearchRekursif(nama, tanggal, tengah+1, kanan)
}

// --- 3. SORTING ---

// Mengurutkan array absensi dengan Insertion Sort (Asc/Desc)
func insertionSortAbsen(isAsc bool) {
	i := 1
	for i < nAbsen {
		temp := arrAbsen[i]
		j := i - 1
		geser := false
		for j >= 0 && !geser {
			tukar := false
			if isAsc {
				tukar = arrAbsen[j].Nama > temp.Nama || (arrAbsen[j].Nama == temp.Nama && arrAbsen[j].Tanggal > temp.Tanggal)
			} else {
				tukar = arrAbsen[j].Nama < temp.Nama || (arrAbsen[j].Nama == temp.Nama && arrAbsen[j].Tanggal < temp.Tanggal)
			}

			if tukar {
				arrAbsen[j+1] = arrAbsen[j]
				j--
			} else {
				geser = true
			}
		}
		arrAbsen[j+1] = temp
		i++
	}
}

// Mengurutkan persentase statistik dengan Selection Sort (Asc/Desc)
func selectionSortStats(stats *TabStatistik, n int, isAsc bool) {
	i := 0
	for i < n-1 {
		pilihIdx := i
		j := i + 1
		for j < n {
			if isAsc && stats[j].Persentase < stats[pilihIdx].Persentase {
				pilihIdx = j
			} else if !isAsc && stats[j].Persentase > stats[pilihIdx].Persentase {
				pilihIdx = j
			}
			j++
		}
		temp := stats[i]
		stats[i] = stats[pilihIdx]
		stats[pilihIdx] = temp
		i++
	}
}

// --- 4. STATISTIK & TAMPILAN ---

// Menghitung jumlah hadir dan persentase kehadiran setiap siswa
func hitungStatistik() (TabStatistik, int) {
	var stats TabStatistik
	nStats := 0
	i := 0
	for i < nAbsen {
		idxStat := -1
		j := 0
		for j < nStats && idxStat == -1 {
			if stats[j].Nama == arrAbsen[i].Nama {
				idxStat = j
			}
			j++
		}
		if idxStat == -1 {
			stats[nStats].Nama = arrAbsen[i].Nama
			idxStat = nStats
			nStats++
		}
		stats[idxStat].Tot++
		if arrAbsen[i].Status == "Hadir" {
			stats[idxStat].Hadir++
		}
		stats[idxStat].Persentase = (float64(stats[idxStat].Hadir) / float64(stats[idxStat].Tot)) * 100.0
		i++
	}
	return stats, nStats
}

// --- 5. MAIN MENU ---

// Program utama yang berisi menu dan perulangan aplikasi
func main() {
	nAbsen = 0
	berjalan := true
	for berjalan {
		fmt.Println("\n=== MENU ABSENSI ===")
		fmt.Println("1. Tambah")
		fmt.Println("2. Ubah")
		fmt.Println("3. Hapus")
		fmt.Println("4. Tampil (Sort)")
		fmt.Println("5. Cari")
		fmt.Println("6. Statistik")
		fmt.Println("0. Keluar")
		fmt.Print("Pilih: ")
		var pilihan, nama, tanggal, status, urut string
		fmt.Scan(&pilihan)

		if pilihan == "1" || pilihan == "2" || pilihan == "3" || pilihan == "5" {
			fmt.Print("Nama: ")
			fmt.Scan(&nama)
			fmt.Print("Tanggal (YYYY-MM-DD): ")
			fmt.Scan(&tanggal)
		}

		switch pilihan {
		case "1":
			fmt.Print("Status (Hadir/Alpa): ")
			fmt.Scan(&status)
			tambahData(nama, tanggal, status)
		case "2":
			fmt.Print("Status Baru: ")
			fmt.Scan(&status)
			ubahData(nama, tanggal, status)
		case "3":
			hapusData(nama, tanggal)
		case "4":
			fmt.Print("Urutkan? (1)Asc (2)Desc: ")
			fmt.Scan(&urut)
			insertionSortAbsen(urut == "1")
			for i := 0; i < nAbsen; i++ {
				fmt.Printf("%s | %s | %s\n", arrAbsen[i].Nama, arrAbsen[i].Tanggal, arrAbsen[i].Status)
			}
		case "5":
			idx := seqSearch(nama, tanggal)
			if idx != -1 {
				fmt.Printf("Ketemu! %s, %s\n", arrAbsen[idx].Tanggal, arrAbsen[idx].Status)
			} else {
				fmt.Println("Tidak ada.")
			}
		case "6":
			fmt.Print("Urutkan Persentase? (1)Asc (2)Desc: ")
			fmt.Scan(&urut)
			stats, nStats := hitungStatistik()
			selectionSortStats(&stats, nStats, urut == "1")
			for i := 0; i < nStats; i++ {
				fmt.Printf("%s | Hadir: %d/%d | %.2f%%\n", stats[i].Nama, stats[i].Hadir, stats[i].Tot, stats[i].Persentase)
			}
		case "0":
			berjalan = false
		}
	}
}
