package main

import (
	"fmt"
)

const MAX = 100
const KAS = 10000

type Mahasiswa struct {
	NIM          string
	Nama         string
	BulanDibayar int
	NominalBayar int
	TanggalBayar string
}

var dataMahasiswa [MAX]Mahasiswa
var jumlahData int

func isiDataAwal() {
	dataMahasiswa[0] = Mahasiswa{"101", "Andi", 3, 30000, "01-06-2026"}
	dataMahasiswa[1] = Mahasiswa{"102", "Budi", 1, 10000, "03-06-2026"}
	dataMahasiswa[2] = Mahasiswa{"103", "Citra", 6, 60000, "05-06-2026"}
	jumlahData = 3
}

func hitungTunggakan(m Mahasiswa) int {
	if m.BulanDibayar >= 6 {
		return 0
	}
	return (6 - m.BulanDibayar) * KAS
}

// ================= CRUD =================

// menambah data mahasiswa (Jeksen, Shandy)
func tambahMahasiswa() {
	if jumlahData >= MAX {
		fmt.Println("Data penuh")
		return
	}

	var nim, nama string

	fmt.Print("NIM  : ")
	fmt.Scan(&nim)

	// cek NIM duplikat (Jeksen, Shandy)
	for i := 0; i < jumlahData; i++ {
		if dataMahasiswa[i].NIM == nim {
			fmt.Println("NIM sudah digunakan")
			return
		}
	}

	fmt.Print("Nama : ")
	fmt.Scan(&nama)

	dataMahasiswa[jumlahData] = Mahasiswa{
		NIM:          nim,
		Nama:         nama,
		BulanDibayar: 0,
		NominalBayar: 0,
		TanggalBayar: "-",
	}

	jumlahData++
	fmt.Println("Data berhasil ditambah")
}

// menampilkan seluruh data mahasiswa (Jeksen, Shandy)
func tampilMahasiswa() {
	if jumlahData == 0 {
		fmt.Println("Data kosong")
		return
	}

	fmt.Println("\n===== DATA MAHASISWA =====")

	for i := 0; i < jumlahData; i++ {

		status := "Belum Lunas"
		if dataMahasiswa[i].BulanDibayar >= 6 {
			status = "Lunas"
		}

		fmt.Printf("%d. %s | %s | %d Bulan | %s | Tunggakan Rp%d | Bayar Rp%d | %s\n",
			i+1,
			dataMahasiswa[i].NIM,
			dataMahasiswa[i].Nama,
			dataMahasiswa[i].BulanDibayar,
			status,
			hitungTunggakan(dataMahasiswa[i]),
			dataMahasiswa[i].NominalBayar,
			dataMahasiswa[i].TanggalBayar)
	}
}

// mengubah nama mahasiswa (Jeksen, Shandy)
func ubahMahasiswa() {
	var nim string

	fmt.Print("Masukkan NIM : ")
	fmt.Scan(&nim)

	for i := 0; i < jumlahData; i++ {

		if dataMahasiswa[i].NIM == nim {

			fmt.Print("Nama Baru : ")
			fmt.Scan(&dataMahasiswa[i].Nama)

			fmt.Println("Data berhasil diubah")
			return
		}
	}

	fmt.Println("Data tidak ditemukan")
}

// menghapus data mahasiswa (Jeksen, Shandy)
func hapusMahasiswa() {
	var nim string

	fmt.Print("Masukkan NIM : ")
	fmt.Scan(&nim)

	for i := 0; i < jumlahData; i++ {

		if dataMahasiswa[i].NIM == nim {

			// menggeser data array (Jeksen, Shandy)
			for j := i; j < jumlahData-1; j++ {
				dataMahasiswa[j] = dataMahasiswa[j+1]
			}

			jumlahData--
			fmt.Println("Data berhasil dihapus")
			return
		}
	}

	fmt.Println("Data tidak ditemukan")
}

// ================= PEMBAYARAN =================

// mencatat pembayaran kas mahasiswa (Jeksen, Shandy, Arvin)
func bayarKas() {
	var nim string
	var bulan int
	var tanggal string

	fmt.Print("Masukkan NIM : ")
	fmt.Scan(&nim)

	for i := 0; i < jumlahData; i++ {

		if dataMahasiswa[i].NIM == nim {

			fmt.Print("Bayar berapa bulan : ")
			fmt.Scan(&bulan)

			if bulan <= 6 {
				fmt.Println("Input tidak valid")
				return
			}

			fmt.Print("Tanggal Bayar : ")
			fmt.Scan(&tanggal)

			dataMahasiswa[i].BulanDibayar += bulan
			dataMahasiswa[i].NominalBayar += bulan * KAS
			dataMahasiswa[i].TanggalBayar = tanggal

			fmt.Println("Pembayaran berhasil")
			return
		}
	}

	fmt.Println("Mahasiswa tidak ditemukan")
}

// ================= SEQUENTIAL SEARCH =================

// mencari mahasiswa yang belum lunas (Jeksen, Shandy)
func cariBelumLunas() {

	ketemu := false

	fmt.Println("\n=== MAHASISWA BELUM LUNAS ===")

	// pencarian satu per satu (Jeksen, Shandy, Arvin)
	for i := 0; i < jumlahData; i++ {

		if dataMahasiswa[i].BulanDibayar < 6 {

			fmt.Println(
				dataMahasiswa[i].NIM,
				"-",
				dataMahasiswa[i].Nama)

			ketemu = true
		}
	}

	if !ketemu {
		fmt.Println("Semua mahasiswa lunas")
	}
}

// ================= SELECTION SORT =================

// mengurutkan nama A-Z (Jeksen, Shandy)
// mengurutkan nama A-Z menggunakan Selection Sort (Jeksen, Shandy)
func urutNamaSelection() {

	for i := 0; i < jumlahData-1; i++ {

		min := i

		for j := i + 1; j < jumlahData; j++ {

			if dataMahasiswa[j].Nama < dataMahasiswa[min].Nama {

				min = i
			}
		}

		dataMahasiswa[i], dataMahasiswa[min] =
			dataMahasiswa[min], dataMahasiswa[i]
	}

	fmt.Println("Data berhasil diurutkan berdasarkan nama")
}

// ================= BINARY SEARCH =================

// mencari mahasiswa berdasarkan NIM (Jeksen, Shandy)
func cariNIMBinary() {

	// mengurutkan NIM terlebih dahulu (Jeksen, Shandy)
	for i := 0; i < jumlahData-1; i++ {
		for j := i + 1; j < jumlahData; j++ {

			if dataMahasiswa[i].NIM >
				dataMahasiswa[j].NIM {

				dataMahasiswa[i],
					dataMahasiswa[j] =
					dataMahasiswa[j],
					dataMahasiswa[i]
			}
		}
	}

	var cari string

	fmt.Print("Masukkan NIM : ")
	fmt.Scan(&cari)

	kiri := 0
	kanan := jumlahData - 1

	for kiri <= kanan {

		tengah := (kiri + kanan) / 2

		if dataMahasiswa[tengah].NIM == cari {

			fmt.Println("Data Ditemukan")
			fmt.Println("NIM            :", dataMahasiswa[tengah].NIM)
			fmt.Println("Nama           :", dataMahasiswa[tengah].Nama)
			fmt.Println("Bulan Dibayar  :", dataMahasiswa[tengah].BulanDibayar)
			fmt.Println("Nominal Bayar  :", dataMahasiswa[tengah].NominalBayar)
			fmt.Println("Tanggal Bayar  :", dataMahasiswa[tengah].TanggalBayar)

			return

		} else if cari > dataMahasiswa[tengah].NIM {

			kiri = tengah + 1

		} else {

			kanan = tengah - 1
		}
	}

	fmt.Println("Data tidak ditemukan")
}

// ================= INSERTION SORT =================

// mengurutkan tunggakan terbesar (Jeksen, Shandy)
func urutTunggakanInsertion() {

	for i := 1; i < jumlahData; i++ {

		temp := dataMahasiswa[i]
		j := i - 1

		for j >= 0 &&
			hitungTunggakan(dataMahasiswa[j]) > 60000
				hitungTunggakan(temp) {

			dataMahasiswa[j+1] = dataMahasiswa[j]
			j--
		}

		dataMahasiswa[j+1] = temp
	}

	fmt.Println("Data berhasil diurutkan berdasarkan tunggakan")
}

// ================= STATISTIK =================

// menghitung statistik kas (Jeksen, Shandy)
func tampilStatistik() {

	totalKas := 0
	jumlahLunas := 0

	for i := 0; i < jumlahData; i++ {

		totalKas += dataMahasiswa[i].NominalBayar

		if dataMahasiswa[i].BulanDibayar >= 6 {
			jumlahLunas++
		}
	}

	fmt.Println("\n+++ SIKAS +++")
	fmt.Println("Total Saldo Kas : Rp", totalKas)
	fmt.Println("Mahasiswa Lunas :", jumlahLunas)
	fmt.Println("Total Mahasiswa :", jumlahData)
}

// ================= MENU =================

func menu() {

	var pilih int

	for {

		fmt.Println("\n+++ SIKAS +++")
		fmt.Println("1. Tambah Mahasiswa")
		fmt.Println("2. Tampilkan Mahasiswa")
		fmt.Println("3. Ubah Mahasiswa")
		fmt.Println("4. Hapus Mahasiswa")
		fmt.Println("5. Bayar Kas")
		fmt.Println("6. Cari Belum Lunas (Sequential Search)")
		fmt.Println("7. Cari NIM (Binary Search)")
		fmt.Println("8. Urut Nama (Selection Sort)")
		fmt.Println("9. Urut Tunggakan (Insertion Sort)")
		fmt.Println("10. Statistik")
		fmt.Println("0. Keluar")

		fmt.Print("Pilih Menu : ")
		fmt.Scan(&pilih)

		switch pilih {

		case 1:
			tambahMahasiswa()

		case 2:
			tampilMahasiswa()

		case 3:
			ubahMahasiswa()

		case 4:
			hapusMahasiswa()

		case 5:
			bayarKas()

		case 6:
			cariBelumLunas()

		case 7:
			cariNIMBinary()

		case 8:
			urutNamaSelection()

		case 9:
			urutTunggakanInsertion()

		case 10:
			tampilStatistik()

		case 0:
			fmt.Println("Program selesai")
			return

		default:
			fmt.Println("Menu tidak tersedia")
		}
	}
}

func main() {
	isiDataAwal()
	menu()
}
