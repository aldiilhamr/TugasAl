package main

import (
	"fmt"
	"sort"
)

// Riwayat Servis
type historyService struct {
	tanggal   string
	kerusakan string
	biaya     float64
}

// Kendaraan
type Kendaraan struct {
	Merk          string
	noPlat        string
	Model         string
	tahunProduksi int
	Owner         string
	noHP          string
	ListService   []historyService
}

var dbKendaraan []Kendaraan

func main() {
	dbKendaraan = []Kendaraan{}

	menuUtama()
}

func menuUtama() {
	var pil int
	for {
		fmt.Println("\n========================")
		fmt.Println("    AUTOCARE SERVICE    ")
		fmt.Println("========================")
		fmt.Println("1. TAMBAH DATA OWNER & KENDARAAN")
		fmt.Println("2. UBAH DATA OWNER & KENDARAAN")
		fmt.Println("3. HAPUS DATA OWNER & KENDARAAN")
		fmt.Println("4. TAMBAH RIWAYAT SERVICE KENDARAAN")
		fmt.Println("5. CARI KENDARAAN(DARI PLAT NOMOR)")
		fmt.Println("6. URUTKAN DATA KENDARAAN")
		fmt.Println("7. TAMPILKAN SEMUA KENDARAAN")
		fmt.Println("8. LIST DAN TOTAL SELURUH PERBAIKAN KENDARAAN")
		fmt.Println("0. EXIT")
		fmt.Print("Pilihan Anda: ")

		fmt.Scan(&pil)

		switch pil {
		case 1:
			tambahKendaraan()
		case 2:
			ubahDataOwner()
		case 3:
			deleteDataOwner()
		case 4:
			tambahRiwayat()
		case 5:
			cariKendaraan()
		case 6:
			urutkanNoPlat()
		case 7:
			tampilkanKendaraan()
		case 8:
			totalListService()
		case 0:
			fmt.Println("Terima Kasih Telah Menggunakan AutoCare")
			return
		default:
			fmt.Println("Pilihan Tidak Valid")
		}
	}
}

// Spesifikasi a: Tambah Data
func tambahKendaraan() {
	fmt.Println("\n--- SILAHKAN TAMBAH KENDARAAN DAN PEMILIK ---")
	var plat, nama, telp, merk, model string
	var tahun int

	fmt.Print("Masukkan Plat Nomor: ")
	fmt.Scan(&plat)

	for _, k := range dbKendaraan {
		if k.noPlat == plat {
			fmt.Println("ERROR: PLAT NOMOR SUDAH TERDAFTAR")
			return
		}
	}
	fmt.Print("Masukkan Merk Kendaraan: ")
	fmt.Scan(&merk)
	fmt.Print("Masukkan Model Kendaraan: ")
	fmt.Scan(&model)
	fmt.Print("Masukkan Tahun Kendaraan: ")
	fmt.Scan(&tahun)
	fmt.Print("Masukkan Nama Pemilik: ")
	fmt.Scan(&nama)
	fmt.Print("Masukkan Nomor Telepon: ")
	fmt.Scan(&telp)

	dbKendaraan = append(dbKendaraan, Kendaraan{
		noPlat:        plat,
		Merk:          merk,
		Model:         model,
		tahunProduksi: tahun,
		Owner:         nama,
		noHP:          telp,
	})
	fmt.Println("Data Kendaraan Telah Ditambahkan!")
}

// Spesifikasi a: Ubah Data
func ubahDataOwner() {
	fmt.Println("\n--- UBAH DATA OWNER & KENDARAAN ---")
	if len(dbKendaraan) == 0 {
		fmt.Println("Database kosong!")
		return
	}

	var plat string
	fmt.Print("Masukkan Plat Nomor yang ingin diubah: ")
	fmt.Scan(&plat)

	idx := -1
	for i := 0; i < len(dbKendaraan); i++ {
		if dbKendaraan[i].noPlat == plat {
			idx = i
			break
		}
	}

	if idx == -1 {
		fmt.Println("Data kendaraan tidak ditemukan!")
		return
	}

	fmt.Print("Masukkan Merk Baru: ")
	fmt.Scan(&dbKendaraan[idx].Merk)
	fmt.Print("Masukkan Model Baru: ")
	fmt.Scan(&dbKendaraan[idx].Model)
	fmt.Print("Masukkan Tahun Baru: ")
	fmt.Scan(&dbKendaraan[idx].tahunProduksi)
	fmt.Print("Masukkan Nama Pemilik Baru: ")
	fmt.Scan(&dbKendaraan[idx].Owner)
	fmt.Print("Masukkan Nomor Telepon Baru: ")
	fmt.Scan(&dbKendaraan[idx].noHP)

	fmt.Println("Data kendaraan berhasil diperbarui!")
}

// Spesifikasi a: Hapus Data
func deleteDataOwner() {
	fmt.Println("\n--- HAPUS DATA OWNER & KENDARAAN ---")
	if len(dbKendaraan) == 0 {
		fmt.Println("Database kosong!")
		return
	}

	var plat string
	fmt.Print("Masukkan Plat Nomor yang ingin dihapus: ")
	fmt.Scan(&plat)

	idx := -1
	for i := 0; i < len(dbKendaraan); i++ {
		if dbKendaraan[i].noPlat == plat {
			idx = i
			break
		}
	}

	if idx == -1 {
		fmt.Println("Data tidak ditemukan!")
		return
	}

	dbKendaraan = append(dbKendaraan[:idx], dbKendaraan[idx+1:]...)
	fmt.Println("Data kendaraan berhasil dihapus dari sistem!")
}

// Spesifikasi b: Tambah Riwayat Servis
func tambahRiwayat() {
	fmt.Println("\n--- TAMBAH RIWAYAT SERVICE ---")
	if len(dbKendaraan) == 0 {
		fmt.Println("Database kosong! Daftarkan kendaraan terlebih dahulu.")
		return
	}

	var plat, tgl, rusak string
	var harga float64

	fmt.Print("Masukkan Plat Nomor Kendaraan: ")
	fmt.Scan(&plat)

	idx := -1
	for i := 0; i < len(dbKendaraan); i++ {
		if dbKendaraan[i].noPlat == plat {
			idx = i
			break
		}
	}

	if idx == -1 {
		fmt.Println("Plat nomor tidak ditemukan di sistem!")
		return
	}

	fmt.Print("Masukkan Tanggal Servis (YYYY-MM-DD): ")
	fmt.Scan(&tgl)
	fmt.Print("Masukkan Jenis Kerusakan: ")
	fmt.Scan(&rusak)
	fmt.Print("Masukkan Biaya Servis: ")
	fmt.Scan(&harga)

	servisBaru := historyService{tanggal: tgl, kerusakan: rusak, biaya: harga}
	dbKendaraan[idx].ListService = append(dbKendaraan[idx].ListService, servisBaru)
	fmt.Println("Riwayat servis berhasil ditambahkan!")
}

// Spesifikasi c: Pencarian (Sequential & Binary Search)
func cariKendaraan() {
	if len(dbKendaraan) == 0 {
		fmt.Println("Database kosong!")
		return
	}

	var metode int
	var plat string
	fmt.Println("\n--- CARI KENDARAAN ---")
	fmt.Println("1. Sequential Search\n2. Binary Search (Urut Otomatis)")
	fmt.Print("Pilih metode (1-2): ")
	fmt.Scan(&metode)
	fmt.Print("Masukkan Plat Nomor yang dicari: ")
	fmt.Scan(&plat)

	idx := -1

	if metode == 1 {
		for i := 0; i < len(dbKendaraan); i++ {
			if dbKendaraan[i].noPlat == plat {
				idx = i
				break
			}
		}
	} else if metode == 2 {
		sort.Slice(dbKendaraan, func(i, j int) bool {
			return dbKendaraan[i].noPlat < dbKendaraan[j].noPlat
		})

		low, high := 0, len(dbKendaraan)-1
		for low <= high {
			mid := (low + high) / 2
			if dbKendaraan[mid].noPlat == plat {
				idx = mid
				break
			} else if dbKendaraan[mid].noPlat < plat {
				low = mid + 1
			} else {
				high = mid - 1
			}
		}
	}

	if idx != -1 {
		k := dbKendaraan[idx]
		fmt.Printf("\n[DATA FOUND] Plat: %s | Pemilik: %s | Unit: %s %s (%d)\n", k.noPlat, k.Owner, k.Merk, k.Model, k.tahunProduksi)
		fmt.Println("Riwayat Servis:")
		if len(k.ListService) == 0 {
			fmt.Println(" - Belum ada riwayat servis.")
		} else {
			for _, s := range k.ListService {
				fmt.Printf(" * [%s] %s -> Rp %.2f\n", s.tanggal, s.kerusakan, s.biaya)
			}
		}
	} else {
		fmt.Println("Data kendaraan tidak ditemukan.")
	}
}

// Helper untuk mengambil tanggal servis terakhir
func fungsiAmbilTanggalAkhir(k Kendaraan) string {
	if len(k.ListService) == 0 {
		return "0000-00-00"
	}
	return k.ListService[len(k.ListService)-1].tanggal
}

// Spesifikasi d: Pengurutan (Selection & Insertion Sort)
func urutkanNoPlat() {
	if len(dbKendaraan) == 0 {
		fmt.Println("Database kosong!")
		return
	}

	var metode int
	fmt.Println("\n--- URUTKAN DATA KENDARAAN ---")
	fmt.Println("1. Berdasarkan Tahun Produksi (Selection Sort)")
	fmt.Println("2. Berdasarkan Tanggal Servis Terakhir (Insertion Sort)")
	fmt.Print("Pilihan Anda: ")
	fmt.Scan(&metode)

	n := len(dbKendaraan)

	// Diubah menggunakan Switch Case sesuai best practice Golang
	switch metode {
	case 1:
		for i := 0; i < n-1; i++ {
			minIdx := i
			for j := i + 1; j < n; j++ {
				if dbKendaraan[j].tahunProduksi < dbKendaraan[minIdx].tahunProduksi {
					minIdx = j
				}
			}
			dbKendaraan[i], dbKendaraan[minIdx] = dbKendaraan[minIdx], dbKendaraan[i]
		}
		fmt.Println("Data berhasil diurutkan lewat Selection Sort!")
	case 2:
		for i := 1; i < n; i++ {
			key := dbKendaraan[i]
			j := i - 1
			for j >= 0 && fungsiAmbilTanggalAkhir(dbKendaraan[j]) > fungsiAmbilTanggalAkhir(key) {
				dbKendaraan[j+1] = dbKendaraan[j]
				j--
			}
			dbKendaraan[j+1] = key
		}
		fmt.Println("Data berhasil diurutkan lewat Insertion Sort!")
	default:
		fmt.Println("Pilihan tidak valid!")
		return
	}

	tampilkanKendaraan()
}

// Spesifikasi standar: Menampilkan Semua Data
func tampilkanKendaraan() {
	fmt.Println("\n--- DATA ALL KENDARAAN DI SISTEM ---")
	if len(dbKendaraan) == 0 {
		fmt.Println("Tidak ada data kendaraan.")
		return
	}
	for _, k := range dbKendaraan {
		tglServis := fungsiAmbilTanggalAkhir(k)
		if tglServis == "0000-00-00" {
			tglServis = "Belum Pernah"
		}
		fmt.Printf("Plat: %s | Owner: %s (%s) | Unit: %s %s | Tahun: %d | Servis Terakhir: %s\n",
			k.noPlat, k.Owner, k.noHP, k.Merk, k.Model, k.tahunProduksi, tglServis)
	}
}

// Tampilkan Riwayat Service
func totalListService() {
	fmt.Println("\n--- LIHAT RIWAYAT SERVICE ---")
	if len(dbKendaraan) == 0 {
		fmt.Println("Database kosong! Belum ada data kendaraan.")
		return
	}

	var plat string
	fmt.Print("Masukkan Plat Nomor Kendaraan: ")
	fmt.Scan(&plat)

	idx := -1
	for i := 0; i < len(dbKendaraan); i++ {
		if dbKendaraan[i].noPlat == plat {
			idx = i
			break
		}
	}

	if idx == -1 {
		fmt.Println("Plat nomor tidak ditemukan di sistem!")
		return
	}
	kendaraan := dbKendaraan[idx]
	if len(kendaraan.ListService) == 0 {
		fmt.Printf("Kendaraan dengan plat %s belum memiliki riwayat servis.\n", plat)
		return
	}
	fmt.Printf("\nRiwayat Servis untuk Kendaraan: %s\n", kendaraan.noPlat)
	fmt.Println("=========================================================")
	fmt.Printf("%-12s | %-25s | %s\n", "Tanggal", "Jenis Kerusakan", "Biaya")
	fmt.Println("=========================================================")
	var totalBiaya float64 = 0
	for _, svc := range kendaraan.ListService {
		fmt.Printf("%-12s | %-25s | Rp %.2f\n", svc.tanggal, svc.kerusakan, svc.biaya)
		totalBiaya += svc.biaya
	}
	fmt.Println("=========================================================")
	fmt.Printf("%-40s | Rp %.2f\n", "TOTAL SELURUH BIAYA", totalBiaya)
	fmt.Println("=========================================================")
}
