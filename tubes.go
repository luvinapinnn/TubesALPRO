package main

import (
	"bufio" //untuk memasukkan input satu baris penuh, termasuk yang mengandung spasi
	"fmt"
	"os" //untuk mengakses os.Stdin (untuk membaca inputan) sebagai sumber input dari keyboard
	"strings"
)

const NMAX = 100

type jadwal struct {
	matkul     string
	dosen      string
	ruangan    string
	hari       string
	jamMulai   string
	jamSelesai string
}
type tabJadwal [NMAX]jadwal

func clearScreen() {
	fmt.Print("\033[H\033[2J") //ANSI (kode unik untuk melakukan sesuatu)
}

func enter() {
	fmt.Println("\nKlik [ENTER] untuk ke menu utama ꫂ᭪݁")
	fmt.Scanln()
	fmt.Scanln()
}

func tampilMenu() {
	clearScreen()
	fmt.Println("╭───────────────────────────────────────── ⋆⋅☆⋅⋆ ─────────────────────────────────────────╮")
	fmt.Println("│                                         JADWALKU                                        │")
	fmt.Println("├─────────────────────────────────────────────────────────────────────────────────────────┤")
	fmt.Println("│ [1] ✰ Tampilkan Jadwal                                                                  │")
	fmt.Println("│ [2] ✰ Tambah Jadwal                                                                     │")
	fmt.Println("│ [3] ✰ Ubah Jadwal                                                                       │")
	fmt.Println("│ [4] ✰ Hapus Jadwal                                                                      │")
	fmt.Println("│ [5] ✰ Cari Jadwal                                                                       │")
	fmt.Println("│ [6] ✰ Urutan Jadwal                                                                     │")
	fmt.Println("│ [7] ✰ Statistik Jadwal                                                                  │")
	fmt.Println("│ [8] ✰ Keluar                                                                            │")
	fmt.Println("╰───────────────────────────────────────── ⋆⋅☆⋅⋆ ─────────────────────────────────────────╯")
}

func dataAwal(j *tabJadwal, n *int) {
	j[0] = jadwal{"Etika dalam AI", "WLR", "TULT 0701", "Senin", "08:30", "10:30"}
	j[1] = jadwal{"Organisasi dan Arsitektur Komputer", "SST", "KU1 0314", "Senin", "11:30", "14:30"}
	j[2] = jadwal{"Algoritma dan Pemrograman", "FFS", "E302", "Selasa", "08:30", "10:30"}
	j[3] = jadwal{"Permodelan Basis Data", "AYC", "KU3 0222", "Rabu", "07:30", "10:30"}
	j[4] = jadwal{"Bahasa Inggris", "SLY", "KU3 0519", "Rabu", "10:30", "12:30"}
	j[5] = jadwal{"Matriks dan Ruang Vektor", "DTO", "KU1 0207", "Rabu", "13:30", "16:30"}
	j[6] = jadwal{"Algoritma dan Pemrograman", "FFS", "TULT 0713", "Kamis", "12:30", "15:30"}
	j[7] = jadwal{"Algoritma dan Pemrograman", "FFS", "TULT 0703", "Jumat", "08:30", "11:30"}
	j[8] = jadwal{"Kalkulus", "ENT", "KU3 0502", "Jumat", "13:30", "15:30"}
	j[9] = jadwal{"Kalkulus", "ENT", "TULT 0707", "Sabtu", "06:30", "08:30"}
	*n = 10
}

func bentrok(j tabJadwal, n int, data jadwal) bool {
	var i int
	for i = 0; i < n; i++ {
		if j[i].hari == data.hari {
			if data.jamMulai < j[i].jamSelesai && data.jamSelesai > j[i].jamMulai {
				if j[i].dosen == data.dosen || j[i].ruangan == data.ruangan {
					return true
				}
			}
		}
	}
	return false
}

func tambahJadwal(j *tabJadwal, n *int, input *bufio.Reader) {
	input.ReadString('\n')
	fmt.Println("╭───────────────────────────────────────── ⋆⋅☆⋅⋆ ─────────────────────────────────────────╮")
	fmt.Println("│                                      TAMBAH JADWAL                                      │")
	fmt.Println("╰───────────────────────────────────────── ⋆⋅☆⋅⋆ ─────────────────────────────────────────╯")
	fmt.Printf("%-25s : ", "Nama Mata Kuliah ")
	j[*n].matkul, _ = input.ReadString('\n')
	j[*n].matkul = strings.TrimSpace(j[*n].matkul)
	fmt.Printf("%-25s : ", "Kode Dosen ")
	fmt.Scan(&j[*n].dosen)
	fmt.Printf("%-25s : ", "Hari ")
	fmt.Scan(&j[*n].hari)
	for j[*n].hari != "Senin" && j[*n].hari != "Selasa" && j[*n].hari != "Rabu" && j[*n].hari != "Kamis" && j[*n].hari != "Jumat" && j[*n].hari != "Sabtu" && j[*n].hari != "Minggu" {
		fmt.Println("⚠ Hari harus antara Senin - Minggu dan gunakan format yang tepat (Kapital di awal)!")
		fmt.Printf("%-25s : ", "Hari ")
		fmt.Scan(&j[*n].hari)
	}
	fmt.Printf("%-25s : ", "Waktu Mulai (HH:MM) ")
	fmt.Scan(&j[*n].jamMulai)
	for len(j[*n].jamMulai) != 5 || j[*n].jamMulai[2] != ':' {
		fmt.Println("⚠ Format jam salah ! Gunakan format HH:MM (contoh: 08:30)")
		fmt.Printf("%-25s : ", "Waktu Mulai (HH:MM) ")
		fmt.Scan(&j[*n].jamMulai)
	}
	fmt.Printf("%-25s : ", "Waktu Selesai (HH:MM) ")
	fmt.Scan(&j[*n].jamSelesai)
	for len(j[*n].jamSelesai) != 5 || j[*n].jamSelesai[2] != ':' {
		fmt.Println("⚠ Format jam salah ! Gunakan format HH:MM (contoh: 08:30)")
		fmt.Printf("%-25s : ", "Waktu Selesai (HH:MM) ")
		fmt.Scan(&j[*n].jamSelesai)
	}
	fmt.Printf("%-25s : ", "Ruangan ")
	input.ReadString('\n')
	j[*n].ruangan, _ = input.ReadString('\n')
	j[*n].ruangan = strings.TrimSpace(j[*n].ruangan)
	if bentrok(*j, *n, (*j)[*n]) {
		fmt.Println("Maaf, jadwal kamu bentrok ૮(◞ ‸ ◟)ა")
		fmt.Println("Silahkan input ulang ya!")
		tambahJadwal(j, n, input)
	} else {
		fmt.Println("Yeeyy, jadwal sudah ditambahkan ݁ ˖Ი𐑼⋆")
		*n++
	}
	tampilJadwal(*j, *n)
}

func tampilJadwal(j tabJadwal, n int) {
	clearScreen()
	var i int
	fmt.Println("╭───────────────────────────────────────── ⋆⋅☆⋅⋆ ─────────────────────────────────────────╮")
	fmt.Println("│                                      DAFTAR JADWAL                                      │")
	fmt.Println("├────┬──────────────────────────────────────┬────────┬────────┬──────────┬────────┬───────┤")
	if n == 0 {
		fmt.Println("Maaf saat ini belum ada jadwal ૮(◞ ‸ ◟)ა")
	} else {
		fmt.Printf("│%-4s│%-38s│%8s│%-8s│%-10s│%-8s│%-0s│\n", "No", "Mata Kuliah", "Dosen   ", "Hari", "Ruangan", "Mulai", "Selesai")
		fmt.Println("├────┼──────────────────────────────────────┼────────┼────────┼──────────┼────────┼───────┤")
		for i = 0; i < n; i++ {
			fmt.Printf("│%-4d│%-38s│%-8s│%-8s│%-10s│%-8s│%-7s│\n", i+1, j[i].matkul, j[i].dosen, j[i].hari, j[i].ruangan, j[i].jamMulai, j[i].jamSelesai)
		}
	}
	fmt.Println("├────┴──────────────────────────────────────┴────────┴────────┴──────────┴────────┴───────┤")
	fmt.Println("╰───────────────────────────────────────── ⋆⋅☆⋅⋆ ─────────────────────────────────────────╯")
}

func ubahJadwal(j *tabJadwal, n int, input *bufio.Reader) {
	clearScreen()
	var no int
	tampilJadwal(*j, n)
	fmt.Print("Masukkan no jadwal yang ingin diubah : ")
	fmt.Scan(&no)
	no = no - 1
	input.ReadString('\n')
	fmt.Println("╭───────────────────────────────────────── ⋆⋅☆⋅⋆ ─────────────────────────────────────────╮")
	fmt.Println("│                                       UBAH JADWAL                                       │")
	fmt.Println("╰───────────────────────────────────────── ⋆⋅☆⋅⋆ ─────────────────────────────────────────╯")
	fmt.Printf("%-25s : ", "Nama Mata Kuliah ")
	j[no].matkul, _ = input.ReadString('\n')
	j[no].matkul = strings.TrimSpace(j[no].matkul)
	fmt.Printf("%-25s : ", "Kode Dosen ")
	fmt.Scan(&j[no].dosen)
	fmt.Printf("%-25s : ", "Hari ")
	fmt.Scan(&j[no].hari)
	for j[no].hari != "Senin" && j[no].hari != "Selasa" && j[no].hari != "Rabu" && j[no].hari != "Kamis" && j[no].hari != "Jumat" && j[no].hari != "Sabtu" && j[no].hari != "Minggu" {
		fmt.Println("⚠ Hari harus antara Senin - Minggu dan gunakan format yang tepat (Kapital di awal)!")
		fmt.Printf("%-25s : ", "Hari ")
		fmt.Scan(&j[no].hari)
	}
	fmt.Printf("%-25s : ", "Waktu Mulai (HH:MM) ")
	fmt.Scan(&j[no].jamMulai)
	for len(j[no].jamMulai) != 5 || j[no].jamMulai[2] != ':' {
		fmt.Println("⚠ Format jam salah ! Gunakan format HH:MM (contoh: 08:30)")
		fmt.Printf("%-25s : ", "Waktu Mulai (HH:MM) ")
		fmt.Scan(&j[no].jamMulai)
	}
	fmt.Printf("%-25s : ", "Waktu Selesai (HH:MM) ")
	fmt.Scan(&j[no].jamSelesai)
	for len(j[no].jamSelesai) != 5 || j[no].jamSelesai[2] != ':' {
		fmt.Println("⚠ Format jam salah ! Gunakan format HH:MM (contoh: 08:30)")
		fmt.Printf("%-25s : ", "Waktu Selesai (HH:MM) ")
		fmt.Scan(&j[no].jamSelesai)
	}
	fmt.Printf("%-25s : ", "Ruangan ")
	input.ReadString('\n')
	j[no].ruangan, _ = input.ReadString('\n')
	j[no].ruangan = strings.TrimSpace(j[no].ruangan)
	fmt.Println()
	fmt.Println("Yeeyy, jadwal berhasil diubah ݁ ˖Ი𐑼⋆")
	tampilJadwal(*j, n)
}

func hapusJadwal(j *tabJadwal, n *int) {
	clearScreen()
	var no, i int
	tampilJadwal(*j, *n)
	fmt.Print("Masukkan no jadwal yang ingin dihapus : ")
	fmt.Scan(&no)
	no = no - 1
	for i = no; i < *n; i++ {
		j[i] = j[i+1]
	}
	*n--
	fmt.Println("Yeeyy, jadwal berhasil dihapus ݁ ˖Ი𐑼⋆")
}

func cariJadwal(j tabJadwal, n int) {
	var cari int
	clearScreen()
	fmt.Println("╭───────────────────────────────────────── ⋆⋅☆⋅⋆ ─────────────────────────────────────────╮")
	fmt.Println("│                                       CARI JADWAL                                       │")
	fmt.Println("╰───────────────────────────────────────── ⋆⋅☆⋅⋆ ─────────────────────────────────────────╯")
	fmt.Println("[1] ✰ Sequential Search")
	fmt.Println("[2] ✰ Binary Search")
	fmt.Print("Mau cari dengan metode apa nih? ")
	fmt.Scan(&cari)
	if cari == 1 {
		sequentialSearch(j, n)
	} else {
		binarySearch(j, n)
	}
}

func sequentialSearch(j tabJadwal, n int) {
	var cari, i int
	var matkul, dosen string
	var ketemu bool
	clearScreen()
	fmt.Println("╭───────────────────────────────────────── ⋆⋅☆⋅⋆ ─────────────────────────────────────────╮")
	fmt.Println("│                                       CARI JADWAL                                       │")
	fmt.Println("╰───────────────────────────────────────── ⋆⋅☆⋅⋆ ─────────────────────────────────────────╯")
	fmt.Println("[1] ✰ Cari Mata Kuliah")
	fmt.Println("[2] ✰ Cari Dosen")
	fmt.Print("Mau cari apa disini? ")
	fmt.Scan(&cari)
	clearScreen()
	fmt.Println("╭───────────────────────────────────────── ⋆⋅☆⋅⋆ ─────────────────────────────────────────╮")
	fmt.Println("│                                       CARI JADWAL                                       │")
	fmt.Println("╰───────────────────────────────────────── ⋆⋅☆⋅⋆ ─────────────────────────────────────────╯")
	if cari == 1 {
		fmt.Print("Masukkan mata kuliah yang ingin dicari : ")
		fmt.Scan(&matkul)
		ketemu = false
		for i = 0; i < n; i++ {
			if matkul == j[i].matkul {
				if !ketemu {
					fmt.Println("Yeeyy, mata kuliah yang kamu cari ketemu ݁ ˖Ი𐑼⋆")
					fmt.Println()
					fmt.Println("╭────┬──────────────────────────────────────┬────────┬────────┬──────────┬────────┬───────╮")
					fmt.Printf("│%-4s│%-38s│%8s│%-8s│%-10s│%-8s│%-0s│\n", "No", "Mata Kuliah", "Dosen   ", "Hari", "Ruangan", "Mulai", "Selesai")
					fmt.Println("├────┼──────────────────────────────────────┼────────┼────────┼──────────┼────────┼───────┤")
				}
				fmt.Printf("│%-4d│%-38s│%-8s│%-8s│%-10s│%-8s│%-7s│\n", i+1, j[i].matkul, j[i].dosen, j[i].hari, j[i].ruangan, j[i].jamMulai, j[i].jamSelesai)
				ketemu = true
			}
		}
		fmt.Println("╰────┴──────────────────────────────────────┴────────┴────────┴──────────┴────────┴───────╯")
		if ketemu == false {
			fmt.Println("Maaf saat ini jadwal yang kamu cari belum ada ૮(◞ ‸ ◟)ა")
		}
	}
	if cari == 2 {
		fmt.Print("Masukkan kode dosen yang ingin dicari : ")
		fmt.Scan(&dosen)
		ketemu = false
		for i = 0; i < n; i++ {
			if dosen == j[i].dosen {
				if !ketemu {
					fmt.Println("Yeeyy, kode dosen yang kamu cari ketemu ݁ ˖Ი𐑼⋆")
					fmt.Println()
					fmt.Println("╭────┬──────────────────────────────────────┬────────┬────────┬──────────┬────────┬───────╮")
					fmt.Printf("│%-4s│%-38s│%8s│%-8s│%-10s│%-8s│%-0s│\n", "No", "Mata Kuliah", "Dosen   ", "Hari", "Ruangan", "Mulai", "Selesai")
					fmt.Println("├────┼──────────────────────────────────────┼────────┼────────┼──────────┼────────┼───────┤")
				}
				fmt.Printf("│%-4d│%-38s│%-8s│%-8s│%-10s│%-8s│%-7s│\n", i+1, j[i].matkul, j[i].dosen, j[i].hari, j[i].ruangan, j[i].jamMulai, j[i].jamSelesai)
				ketemu = true
			}
		}
		fmt.Println("╰────┴──────────────────────────────────────┴────────┴────────┴──────────┴────────┴───────╯")
		if ketemu == false {
			fmt.Println("Maaf saat ini jadwal yang kamu cari belum ada ૮(◞ ‸ ◟)ა")
		}
	}
}

func binarySearch(j tabJadwal, n int) {
	var cari, kiri, kanan, tengah, awal, akhir int
	var matkul, dosen string
	var ketemu bool
	var i, idx, pass int
	var temp jadwal
	for pass = 0; pass < n-1; pass++ {
		idx = pass
		for i = pass + 1; i < n; i++ {
			if j[i].matkul < j[idx].matkul {
				idx = i
			}
		}
		temp = j[pass]
		j[pass] = j[idx]
		j[idx] = temp
	}
	clearScreen()
	fmt.Println("╭───────────────────────────────────────── ⋆⋅☆⋅⋆ ─────────────────────────────────────────╮")
	fmt.Println("│                                       CARI JADWAL                                       │")
	fmt.Println("╰───────────────────────────────────────── ⋆⋅☆⋅⋆ ─────────────────────────────────────────╯")
	fmt.Println("[1] ✰ Cari Mata Kuliah")
	fmt.Println("[2] ✰ Cari Dosen")
	fmt.Print("Mau cari apa disini? ")
	fmt.Scan(&cari)
	clearScreen()
	fmt.Println("╭───────────────────────────────────────── ⋆⋅☆⋅⋆ ─────────────────────────────────────────╮")
	fmt.Println("│                                       CARI JADWAL                                       │")
	fmt.Println("╰───────────────────────────────────────── ⋆⋅☆⋅⋆ ─────────────────────────────────────────╯")
	if cari == 1 {
		fmt.Print("Masukkan mata kuliah yang ingin dicari : ")
		fmt.Scan(&matkul)
		kiri = 0
		kanan = n - 1
		ketemu = false
		for kiri <= kanan && !ketemu {
			tengah = (kiri + kanan) / 2
			if matkul == j[tengah].matkul {
				ketemu = true
				fmt.Println("Yeeyy, mata kuliah yang kamu cari ketemu ݁ ˖Ი𐑼⋆")
				fmt.Println()
				fmt.Println("╭────┬──────────────────────────────────────┬────────┬────────┬──────────┬────────┬───────╮")
				fmt.Printf("│%-4s│%-38s│%8s│%-8s│%-10s│%-8s│%-0s│\n", "No", "Mata Kuliah", "Dosen   ", "Hari", "Ruangan", "Mulai", "Selesai")
				fmt.Println("├────┼──────────────────────────────────────┼────────┼────────┼──────────┼────────┼───────┤")
				//cari batas kanan
				awal = tengah
				for awal >= 0 && j[awal].matkul == matkul {
					awal--
				}
				awal++
				//cari batas kiri
				akhir = tengah
				for akhir < n && j[akhir].matkul == matkul {
					akhir++
				}
				akhir--
				//menampilkan data
				for i = awal; i <= akhir; i++ {
					fmt.Printf("│%-4d│%-38s│%-8s│%-8s│%-10s│%-8s│%-7s│\n", i+1, j[i].matkul, j[i].dosen, j[i].hari, j[i].ruangan, j[i].jamMulai, j[i].jamSelesai)
				}
			} else if matkul < j[tengah].matkul {
				kanan = tengah - 1
			} else {
				kiri = tengah + 1
			}
		}
		fmt.Println("╰────┴──────────────────────────────────────┴────────┴────────┴──────────┴────────┴───────╯")
	}

	if cari == 2 {
		fmt.Print("Masukkan kode dosen yang ingin dicari : ")
		fmt.Scan(&dosen)
		kiri = 0
		kanan = n - 1
		ketemu = false
		for kiri <= kanan && !ketemu {
			tengah = (kiri + kanan) / 2
			if dosen == j[tengah].dosen {
				ketemu = true
				fmt.Println("Yeeyy, kode dosen yang kamu cari ketemu ݁ ˖Ი𐑼⋆")
				fmt.Println()
				fmt.Println("╭────┬──────────────────────────────────────┬────────┬────────┬──────────┬────────┬───────╮")
				fmt.Printf("│%-4s│%-38s│%8s│%-8s│%-10s│%-8s│%-0s│\n", "No", "Mata Kuliah", "Dosen   ", "Hari", "Ruangan", "Mulai", "Selesai")
				fmt.Println("├────┼──────────────────────────────────────┼────────┼────────┼──────────┼────────┼───────┤")
				//cari batas kiri
				awal = tengah
				for awal >= 0 && j[awal].dosen == dosen {
					awal--
				}
				awal++
				//cari batas kanan
				akhir = tengah
				for akhir < n && j[akhir].dosen == dosen {
					akhir++
				}
				akhir--
				//menampilkan data
				for i = awal; i <= akhir; i++ {
					fmt.Printf("│%-4d│%-38s│%-8s│%-8s│%-10s│%-8s│%-7s│\n", i+1, j[i].matkul, j[i].dosen, j[i].hari, j[i].ruangan, j[i].jamMulai, j[i].jamSelesai)
				}
			} else if dosen < j[tengah].dosen {
				kanan = tengah - 1
			} else {
				kiri = tengah + 1
			}
		}
		fmt.Println("╰────┴──────────────────────────────────────┴────────┴────────┴──────────┴────────┴───────╯")
	}
}

func urutJadwal(j *tabJadwal, n int) {
	var urut, metode int
	clearScreen()
	fmt.Println("╭───────────────────────────────────────── ⋆⋅☆⋅⋆ ─────────────────────────────────────────╮")
	fmt.Println("│                                      URUTAN JADWAL                                      │")
	fmt.Println("╰───────────────────────────────────────── ⋆⋅☆⋅⋆ ─────────────────────────────────────────╯")
	fmt.Println("[1] ✰ Selection Sort")
	fmt.Println("[2] ✰ Insertion Sort")
	fmt.Print("Mau urutan data dengan metode apa nih? ")
	fmt.Scan(&metode)
	if metode == 1 {
		clearScreen()
		fmt.Println("╭───────────────────────────────────────── ⋆⋅☆⋅⋆ ─────────────────────────────────────────╮")
		fmt.Println("│                                      URUTAN JADWAL                                      │")
		fmt.Println("╰───────────────────────────────────────── ⋆⋅☆⋅⋆ ─────────────────────────────────────────╯")
		fmt.Println("[1] 📈 Ascending")
		fmt.Println("[2] 📉 Descending")
		fmt.Print("Urutan data nya mau seperti apa nih? ")
		fmt.Scan(&urut)
		if urut == 1 {
			selectionSortAscending(j, n)
		} else if urut == 2 {
			selectionSortDescending(j, n)
		}
	} else if metode == 2 {
		clearScreen()
		fmt.Println("╭───────────────────────────────────────── ⋆⋅☆⋅⋆ ─────────────────────────────────────────╮")
		fmt.Println("│                                      URUTAN JADWAL                                      │")
		fmt.Println("╰───────────────────────────────────────── ⋆⋅☆⋅⋆ ─────────────────────────────────────────╯")
		fmt.Println("[1] 📈 Ascending")
		fmt.Println("[2] 📉 Descending")
		fmt.Print("Urutan data nya mau seperti apa nih? ")
		fmt.Scan(&urut)
		if urut == 1 {
			insertionSortAscending(j, n)
		} else if urut == 2 {
			insertionSortDescending(j, n)
		}
	}
}

func selectionSortAscending(j *tabJadwal, n int) {
	var pass, idx, i int
	var temp jadwal
	for pass = 0; pass < n-1; pass++ {
		idx = pass
		for i = pass + 1; i < n; i++ {
			if j[i].jamMulai == j[idx].jamMulai {
				if j[i].jamSelesai < j[idx].jamSelesai {
					idx = i
				}
			} else if j[i].jamMulai < j[idx].jamMulai {
				idx = i
			}
		}
		temp = j[pass]
		j[pass] = j[idx]
		j[idx] = temp
	}
}

func selectionSortDescending(j *tabJadwal, n int) {
	var pass, idx, i int
	var temp jadwal
	for pass = 0; pass < n-1; pass++ {
		idx = pass
		for i = pass + 1; i < n; i++ {
			if j[i].jamMulai == j[idx].jamMulai {
				if j[i].jamSelesai > j[idx].jamSelesai {
					idx = i
				}
			} else if j[i].jamMulai > j[idx].jamMulai {
				idx = i
			}
		}
		temp = j[pass]
		j[pass] = j[idx]
		j[idx] = temp
	}
}

func insertionSortAscending(j *tabJadwal, n int) {
	var pass, i int
	var temp jadwal
	for pass = 1; pass < n; pass++ {
		temp = j[pass]
		i = pass
		for i > 0 && (temp.jamMulai < (*j)[i-1].jamMulai || (temp.jamMulai == (*j)[i-1].jamMulai && temp.jamSelesai < (*j)[i-1].jamSelesai)) {
			(*j)[i] = (*j)[i-1]
			i--
		}
		j[i] = temp
	}
}

func insertionSortDescending(j *tabJadwal, n int) {
	var pass, i int
	var temp jadwal
	for pass = 1; pass < n; pass++ {
		temp = j[pass]
		i = pass
		for i > 0 && (temp.jamMulai > (*j)[i-1].jamMulai || (temp.jamMulai == (*j)[i-1].jamMulai && temp.jamSelesai > (*j)[i-1].jamSelesai)) {
			(*j)[i] = (*j)[i-1]
			i--
		}
		j[i] = temp
	}
}

func menit(time string) int {
	var jam, menit int
	fmt.Sscanf(time, "%d:%d", &jam, &menit)
	return jam*60 + menit
}

func visualisasi(selesai, total int) string {
	var i int
	var bar string
	for i = 0; i < total; i++ {
		if i < selesai {
			bar += "■"
		} else {
			bar += "□"
		}
	}
	return bar
}

func statistik(j tabJadwal, n int) {
	var day, hour string
	var i, mulai, selesai, jamKuliah, total, sekarang, kuliah, done int
	clearScreen()
	fmt.Println("╭───────────────────────────────────────── ⋆⋅☆⋅⋆ ─────────────────────────────────────────╮")
	fmt.Println("│                                    STATISTIK JADWAL                                     │")
	fmt.Println("╰───────────────────────────────────────── ⋆⋅☆⋅⋆ ─────────────────────────────────────────╯")
	fmt.Printf("%-25s : ", "Hari saat ini ")
	fmt.Scan(&day)
	for day != "Senin" && day != "Selasa" && day != "Rabu" && day != "Kamis" && day != "Jumat" && day != "Sabtu" && day != "Minggu" {
		fmt.Println("⚠ Hari harus antara Senin - Minggu dan gunakan format yang tepat (Kapital di awal)!")
		fmt.Printf("%-25s : ", "Hari saat ini ")
		fmt.Scan(&day)
	}
	fmt.Printf("%-25s : ", "Waktu saat ini (HH:MM) ")
	fmt.Scan(&hour)
	for len(hour) != 5 || hour[2] != ':' {
		fmt.Println("⚠ Format jam salah ! Gunakan format HH:MM (contoh: 08:30)")
		fmt.Printf("%-25s : ", "Waktu saat ini (HH:MM) ")
		fmt.Scan(&hour)
	}
	clearScreen()
	fmt.Println("╭───────────────────────────────────────── ⋆⋅☆⋅⋆ ─────────────────────────────────────────╮")
	fmt.Println("│                                    STATISTIK JADWALKU                                   │")
	fmt.Println("├─────────────────────────────────────────────────────────────────────────────────────────┤")
	for i = 0; i < n; i++ {
		mulai = menit(j[i].jamMulai)
		selesai = menit(j[i].jamSelesai)
		jamKuliah = selesai - mulai
		total += jamKuliah
	}
	total = total / 60
	sekarang = menit(hour)
	for i = 0; i < n; i++ {
		if j[i].hari == day {
			kuliah++
			if menit(j[i].jamSelesai) <= sekarang {
				done++
			}
		}
	}
	fmt.Printf("│%-40s : %-3d jam %-38s│\n", "Total jam kuliah minggu ini", total, "")
	fmt.Printf("│%-40s : %-5s %-2d/ %-2d %-33s│\n", "Mata kuliah yang telah selesai saat ini", visualisasi(done, kuliah), done, kuliah, "")
	fmt.Println("╰───────────────────────────────────────── ⋆⋅☆⋅⋆ ─────────────────────────────────────────╯")
}

func main() {
	var menu, n int
	var j tabJadwal
	var input = bufio.NewReader(os.Stdin)
	dataAwal(&j, &n)
	tampilMenu()
	fmt.Print("Pilihan Menu : ")
	fmt.Scan(&menu)
	for menu != 8 {
		if menu == 1 {
			tampilJadwal(j, n)
		} else if menu == 2 {
			clearScreen()
			tambahJadwal(&j, &n, input)
		} else if menu == 3 {
			ubahJadwal(&j, n, input)
		} else if menu == 4 {
			hapusJadwal(&j, &n)
		} else if menu == 5 {
			cariJadwal(j, n)
		} else if menu == 6 {
			urutJadwal(&j, n)
			tampilJadwal(j, n)
		} else {
			statistik(j, n)
		}
		enter()
		tampilMenu()
		fmt.Print("Pilihan Menu : ")
		fmt.Scan(&menu)
	}
	clearScreen()
	fmt.Println("╭───────────────────────────────────────── ⋆⋅☆⋅⋆ ─────────────────────────────────────────╮")
	fmt.Println("│                       TERIMAKASIH SUDAH MENGGUNAKAN JADWALKU ⋆. 𐙚 ̊                      │")
	fmt.Println("╰───────────────────────────────────────── ⋆⋅☆⋅⋆ ─────────────────────────────────────────╯")
}
