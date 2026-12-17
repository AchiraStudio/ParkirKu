package main

import "fmt"

// ParkirKu - Sistem Manajemen Parkir (console)
// Hanya memakai: fmt, variabel, if-else, switch-case, for, operator aritmatika.
// TIDAK memakai array, slice, map, struct, atau function buatan sendiri.
// Data kendaraan disimpan di 30 variabel slot tetap:
//   motor1..motor20 (slot posisi 1-20) dan mobil1..mobil10 (slot posisi 21-30).
// Slot berisi "" (string kosong) artinya slot kosong.

func main() {
	// ===== SLOT PARKIR =====
	var motor1, motor2, motor3, motor4, motor5, motor6, motor7, motor8, motor9, motor10, motor11, motor12, motor13, motor14, motor15, motor16, motor17, motor18, motor19, motor20 string
	var mobil1, mobil2, mobil3, mobil4, mobil5, mobil6, mobil7, mobil8, mobil9, mobil10 string

	// ===== TARIF DAN KAPASITAS =====
	var tarifMotor int = 2000
	var tarifMobil int = 5000
	var kapasitasMotor int = 20
	var kapasitasMobil int = 10

	// ===== PENCACAH DAN LAPORAN =====
	var motorTerisi int = 0
	var mobilTerisi int = 0
	var transaksiMotor int = 0
	var transaksiMobil int = 0
	var pendapatanMotor int = 0
	var pendapatanMobil int = 0

	// ===== VARIABEL BANTU =====
	var pilihan string // pilihan menu (dibaca sebagai string agar input huruf tidak membuat error)
	var jenis string   // pilihan jenis kendaraan
	var plat string    // nomor plat yang diinput
	var buang string   // menampung input salah agar tidak menyangkut
	var jalan bool = true
	var duplikat bool
	var posisi int // posisi slot ketemu: 1-20 motor, 21-30 mobil, 0 = tidak ketemu
	var jam, menit, totalMenit, jamTagih, biaya int
	var err error
	var nomor int

	fmt.Println("Selamat datang di ParkirKu!")

	// ===== PERULANGAN MENU UTAMA =====
	for jalan {
		fmt.Println()
		fmt.Println("========================================")
		fmt.Println("              PARKIRKU")
		fmt.Println("        SISTEM MANAJEMEN PARKIR")
		fmt.Println("========================================")
		fmt.Println("1. Kendaraan Masuk")
		fmt.Println("2. Kendaraan Keluar")
		fmt.Println("3. Lihat Kendaraan Parkir")
		fmt.Println("4. Lihat Kapasitas Parkir")
		fmt.Println("5. Laporan Pendapatan")
		fmt.Println("6. Keluar")
		fmt.Print("Pilih Menu: ")
		fmt.Scan(&pilihan)

		switch pilihan {

		// ---------------------------------------------------------
		case "1": // KENDARAAN MASUK
			fmt.Println()
			fmt.Println("========================================")
			fmt.Println("            KENDARAAN MASUK")
			fmt.Println("========================================")
			fmt.Println("Jenis Kendaraan:")
			fmt.Println("1. Motor")
			fmt.Println("2. Mobil")
			fmt.Print("Pilih jenis: ")
			fmt.Scan(&jenis)

			if jenis != "1" && jenis != "2" {
				fmt.Println("[GAGAL] Jenis kendaraan tidak valid. Pilih 1 atau 2.")
			} else {
				fmt.Print("Masukkan nomor plat (tanpa spasi, contoh B1234XYZ): ")
				fmt.Scan(&plat)

				if plat == "" {
					fmt.Println("[GAGAL] Nomor plat tidak boleh kosong.")
				} else {
					// Cek plat duplikat di semua 30 slot
					duplikat = false
					if motor1 == plat {
						duplikat = true
					}
					if motor2 == plat {
						duplikat = true
					}
					if motor3 == plat {
						duplikat = true
					}
					if motor4 == plat {
						duplikat = true
					}
					if motor5 == plat {
						duplikat = true
					}
					if motor6 == plat {
						duplikat = true
					}
					if motor7 == plat {
						duplikat = true
					}
					if motor8 == plat {
						duplikat = true
					}
					if motor9 == plat {
						duplikat = true
					}
					if motor10 == plat {
						duplikat = true
					}
					if motor11 == plat {
						duplikat = true
					}
					if motor12 == plat {
						duplikat = true
					}
					if motor13 == plat {
						duplikat = true
					}
					if motor14 == plat {
						duplikat = true
					}
					if motor15 == plat {
						duplikat = true
					}
					if motor16 == plat {
						duplikat = true
					}
					if motor17 == plat {
						duplikat = true
					}
					if motor18 == plat {
						duplikat = true
					}
					if motor19 == plat {
						duplikat = true
					}
					if motor20 == plat {
						duplikat = true
					}
					if mobil1 == plat {
						duplikat = true
					}
					if mobil2 == plat {
						duplikat = true
					}
					if mobil3 == plat {
						duplikat = true
					}
					if mobil4 == plat {
						duplikat = true
					}
					if mobil5 == plat {
						duplikat = true
					}
					if mobil6 == plat {
						duplikat = true
					}
					if mobil7 == plat {
						duplikat = true
					}
					if mobil8 == plat {
						duplikat = true
					}
					if mobil9 == plat {
						duplikat = true
					}
					if mobil10 == plat {
						duplikat = true
					}

					if duplikat {
						fmt.Println("[GAGAL] Plat", plat, "sudah terdaftar di parkiran.")
					} else if jenis == "1" && motorTerisi >= kapasitasMotor {
						fmt.Println("[GAGAL] Parkir motor penuh.")
					} else if jenis == "2" && mobilTerisi >= kapasitasMobil {
						fmt.Println("[GAGAL] Parkir mobil penuh.")
					} else {
						// Simpan ke slot kosong pertama (switch tanpa ekspresi: case pertama yang benar dijalankan)
						if jenis == "1" {
							switch {
							case motor1 == "":
								motor1 = plat
							case motor2 == "":
								motor2 = plat
							case motor3 == "":
								motor3 = plat
							case motor4 == "":
								motor4 = plat
							case motor5 == "":
								motor5 = plat
							case motor6 == "":
								motor6 = plat
							case motor7 == "":
								motor7 = plat
							case motor8 == "":
								motor8 = plat
							case motor9 == "":
								motor9 = plat
							case motor10 == "":
								motor10 = plat
							case motor11 == "":
								motor11 = plat
							case motor12 == "":
								motor12 = plat
							case motor13 == "":
								motor13 = plat
							case motor14 == "":
								motor14 = plat
							case motor15 == "":
								motor15 = plat
							case motor16 == "":
								motor16 = plat
							case motor17 == "":
								motor17 = plat
							case motor18 == "":
								motor18 = plat
							case motor19 == "":
								motor19 = plat
							case motor20 == "":
								motor20 = plat
							}
							motorTerisi = motorTerisi + 1
						} else {
							switch {
							case mobil1 == "":
								mobil1 = plat
							case mobil2 == "":
								mobil2 = plat
							case mobil3 == "":
								mobil3 = plat
							case mobil4 == "":
								mobil4 = plat
							case mobil5 == "":
								mobil5 = plat
							case mobil6 == "":
								mobil6 = plat
							case mobil7 == "":
								mobil7 = plat
							case mobil8 == "":
								mobil8 = plat
							case mobil9 == "":
								mobil9 = plat
							case mobil10 == "":
								mobil10 = plat
							}
							mobilTerisi = mobilTerisi + 1
						}
						fmt.Println("----------------------------------------")
						fmt.Println("[BERHASIL] Kendaraan masuk.")
						fmt.Println("Plat  :", plat)
						if jenis == "1" {
							fmt.Println("Jenis : Motor")
						} else {
							fmt.Println("Jenis : Mobil")
						}
						fmt.Println("----------------------------------------")
					}
				}
			}

		// ---------------------------------------------------------
		case "2": // KENDARAAN KELUAR
			fmt.Println()
			fmt.Println("========================================")
			fmt.Println("            KENDARAAN KELUAR")
			fmt.Println("========================================")
			fmt.Print("Masukkan nomor plat: ")
			fmt.Scan(&plat)

			// Cari plat di semua slot. posisi 1-20 = motor, 21-30 = mobil
			posisi = 0
			switch {
			case motor1 == plat:
				posisi = 1
			case motor2 == plat:
				posisi = 2
			case motor3 == plat:
				posisi = 3
			case motor4 == plat:
				posisi = 4
			case motor5 == plat:
				posisi = 5
			case motor6 == plat:
				posisi = 6
			case motor7 == plat:
				posisi = 7
			case motor8 == plat:
				posisi = 8
			case motor9 == plat:
				posisi = 9
			case motor10 == plat:
				posisi = 10
			case motor11 == plat:
				posisi = 11
			case motor12 == plat:
				posisi = 12
			case motor13 == plat:
				posisi = 13
			case motor14 == plat:
				posisi = 14
			case motor15 == plat:
				posisi = 15
			case motor16 == plat:
				posisi = 16
			case motor17 == plat:
				posisi = 17
			case motor18 == plat:
				posisi = 18
			case motor19 == plat:
				posisi = 19
			case motor20 == plat:
				posisi = 20
			case mobil1 == plat:
				posisi = 21
			case mobil2 == plat:
				posisi = 22
			case mobil3 == plat:
				posisi = 23
			case mobil4 == plat:
				posisi = 24
			case mobil5 == plat:
				posisi = 25
			case mobil6 == plat:
				posisi = 26
			case mobil7 == plat:
				posisi = 27
			case mobil8 == plat:
				posisi = 28
			case mobil9 == plat:
				posisi = 29
			case mobil10 == plat:
				posisi = 30
			}

			if plat == "" || posisi == 0 {
				fmt.Println("[GAGAL] Kendaraan dengan plat", plat, "tidak terdaftar.")
			} else {
				fmt.Print("Durasi parkir - jam   : ")
				_, err = fmt.Scan(&jam)
				if err != nil {
					fmt.Scan(&buang) // buang input salah supaya program tidak macet
					jam = -1
				}
				fmt.Print("Durasi parkir - menit : ")
				_, err = fmt.Scan(&menit)
				if err != nil {
					fmt.Scan(&buang)
					menit = -1
				}

				if jam < 0 || menit < 0 || menit > 59 {
					fmt.Println("[GAGAL] Durasi tidak valid (jam >= 0, menit 0-59, angka bulat).")
					fmt.Println("Kendaraan tetap parkir. Silakan ulangi dari menu.")
				} else {
					totalMenit = jam*60 + menit
					if totalMenit <= 0 {
						fmt.Println("[GAGAL] Durasi tidak boleh nol atau negatif.")
						fmt.Println("Kendaraan tetap parkir. Silakan ulangi dari menu.")
					} else {
						// Pembulatan ke atas: (totalMenit + 59) / 60 memakai pembagian bilangan bulat
						jamTagih = (totalMenit + 59) / 60

						fmt.Println("----------------------------------------")
						fmt.Println("           RINCIAN PEMBAYARAN")
						fmt.Println("----------------------------------------")
						fmt.Println("Plat           :", plat)
						if posisi <= 20 {
							biaya = jamTagih * tarifMotor
							fmt.Println("Jenis          : Motor")
							fmt.Println("Tarif per jam  : Rp", tarifMotor)
							transaksiMotor = transaksiMotor + 1
							pendapatanMotor = pendapatanMotor + biaya
							motorTerisi = motorTerisi - 1
						} else {
							biaya = jamTagih * tarifMobil
							fmt.Println("Jenis          : Mobil")
							fmt.Println("Tarif per jam  : Rp", tarifMobil)
							transaksiMobil = transaksiMobil + 1
							pendapatanMobil = pendapatanMobil + biaya
							mobilTerisi = mobilTerisi - 1
						}
						fmt.Println("Durasi         :", jam, "jam", menit, "menit")
						fmt.Println("Jam ditagihkan :", jamTagih, "jam")
						fmt.Println("TOTAL BIAYA    : Rp", biaya)
						fmt.Println("----------------------------------------")

						// Kosongkan slot sesuai posisi
						switch posisi {
						case 1:
							motor1 = ""
						case 2:
							motor2 = ""
						case 3:
							motor3 = ""
						case 4:
							motor4 = ""
						case 5:
							motor5 = ""
						case 6:
							motor6 = ""
						case 7:
							motor7 = ""
						case 8:
							motor8 = ""
						case 9:
							motor9 = ""
						case 10:
							motor10 = ""
						case 11:
							motor11 = ""
						case 12:
							motor12 = ""
						case 13:
							motor13 = ""
						case 14:
							motor14 = ""
						case 15:
							motor15 = ""
						case 16:
							motor16 = ""
						case 17:
							motor17 = ""
						case 18:
							motor18 = ""
						case 19:
							motor19 = ""
						case 20:
							motor20 = ""
						case 21:
							mobil1 = ""
						case 22:
							mobil2 = ""
						case 23:
							mobil3 = ""
						case 24:
							mobil4 = ""
						case 25:
							mobil5 = ""
						case 26:
							mobil6 = ""
						case 27:
							mobil7 = ""
						case 28:
							mobil8 = ""
						case 29:
							mobil9 = ""
						case 30:
							mobil10 = ""
						}
						fmt.Println("[BERHASIL] Transaksi selesai, kendaraan keluar.")
					}
				}
			}

		// ---------------------------------------------------------
		case "3": // LIHAT KENDARAAN PARKIR
			fmt.Println()
			fmt.Println("========================================")
			fmt.Println("          DAFTAR KENDARAAN PARKIR")
			fmt.Println("========================================")
			nomor = 0
			if motor1 != "" {
				nomor = nomor + 1
				fmt.Println(nomor, "-", motor1, "(Motor)")
			}
			if motor2 != "" {
				nomor = nomor + 1
				fmt.Println(nomor, "-", motor2, "(Motor)")
			}
			if motor3 != "" {
				nomor = nomor + 1
				fmt.Println(nomor, "-", motor3, "(Motor)")
			}
			if motor4 != "" {
				nomor = nomor + 1
				fmt.Println(nomor, "-", motor4, "(Motor)")
			}
			if motor5 != "" {
				nomor = nomor + 1
				fmt.Println(nomor, "-", motor5, "(Motor)")
			}
			if motor6 != "" {
				nomor = nomor + 1
				fmt.Println(nomor, "-", motor6, "(Motor)")
			}
			if motor7 != "" {
				nomor = nomor + 1
				fmt.Println(nomor, "-", motor7, "(Motor)")
			}
			if motor8 != "" {
				nomor = nomor + 1
				fmt.Println(nomor, "-", motor8, "(Motor)")
			}
			if motor9 != "" {
				nomor = nomor + 1
				fmt.Println(nomor, "-", motor9, "(Motor)")
			}
			if motor10 != "" {
				nomor = nomor + 1
				fmt.Println(nomor, "-", motor10, "(Motor)")
			}
			if motor11 != "" {
				nomor = nomor + 1
				fmt.Println(nomor, "-", motor11, "(Motor)")
			}
			if motor12 != "" {
				nomor = nomor + 1
				fmt.Println(nomor, "-", motor12, "(Motor)")
			}
			if motor13 != "" {
				nomor = nomor + 1
				fmt.Println(nomor, "-", motor13, "(Motor)")
			}
			if motor14 != "" {
				nomor = nomor + 1
				fmt.Println(nomor, "-", motor14, "(Motor)")
			}
			if motor15 != "" {
				nomor = nomor + 1
				fmt.Println(nomor, "-", motor15, "(Motor)")
			}
			if motor16 != "" {
				nomor = nomor + 1
				fmt.Println(nomor, "-", motor16, "(Motor)")
			}
			if motor17 != "" {
				nomor = nomor + 1
				fmt.Println(nomor, "-", motor17, "(Motor)")
			}
			if motor18 != "" {
				nomor = nomor + 1
				fmt.Println(nomor, "-", motor18, "(Motor)")
			}
			if motor19 != "" {
				nomor = nomor + 1
				fmt.Println(nomor, "-", motor19, "(Motor)")
			}
			if motor20 != "" {
				nomor = nomor + 1
				fmt.Println(nomor, "-", motor20, "(Motor)")
			}
			if mobil1 != "" {
				nomor = nomor + 1
				fmt.Println(nomor, "-", mobil1, "(Mobil)")
			}
			if mobil2 != "" {
				nomor = nomor + 1
				fmt.Println(nomor, "-", mobil2, "(Mobil)")
			}
			if mobil3 != "" {
				nomor = nomor + 1
				fmt.Println(nomor, "-", mobil3, "(Mobil)")
			}
			if mobil4 != "" {
				nomor = nomor + 1
				fmt.Println(nomor, "-", mobil4, "(Mobil)")
			}
			if mobil5 != "" {
				nomor = nomor + 1
				fmt.Println(nomor, "-", mobil5, "(Mobil)")
			}
			if mobil6 != "" {
				nomor = nomor + 1
				fmt.Println(nomor, "-", mobil6, "(Mobil)")
			}
			if mobil7 != "" {
				nomor = nomor + 1
				fmt.Println(nomor, "-", mobil7, "(Mobil)")
			}
			if mobil8 != "" {
				nomor = nomor + 1
				fmt.Println(nomor, "-", mobil8, "(Mobil)")
			}
			if mobil9 != "" {
				nomor = nomor + 1
				fmt.Println(nomor, "-", mobil9, "(Mobil)")
			}
			if mobil10 != "" {
				nomor = nomor + 1
				fmt.Println(nomor, "-", mobil10, "(Mobil)")
			}
			if nomor == 0 {
				fmt.Println("Belum ada kendaraan yang parkir.")
			}
			fmt.Println("----------------------------------------")
			fmt.Println("Jumlah kendaraan aktif :", motorTerisi+mobilTerisi)

		// ---------------------------------------------------------
		case "4": // LIHAT KAPASITAS
			fmt.Println()
			fmt.Println("========================================")
			fmt.Println("           KAPASITAS PARKIR")
			fmt.Println("========================================")
			fmt.Println("MOTOR")
			fmt.Println("  Kapasitas maksimal :", kapasitasMotor)
			fmt.Println("  Slot terisi        :", motorTerisi)
			fmt.Println("  Slot tersedia      :", kapasitasMotor-motorTerisi)
			fmt.Println("MOBIL")
			fmt.Println("  Kapasitas maksimal :", kapasitasMobil)
			fmt.Println("  Slot terisi        :", mobilTerisi)
			fmt.Println("  Slot tersedia      :", kapasitasMobil-mobilTerisi)
			fmt.Println("TOTAL")
			fmt.Println("  Kapasitas maksimal :", kapasitasMotor+kapasitasMobil)
			fmt.Println("  Slot terisi        :", motorTerisi+mobilTerisi)
			fmt.Println("  Slot tersedia      :", (kapasitasMotor-motorTerisi)+(kapasitasMobil-mobilTerisi))

		// ---------------------------------------------------------
		case "5": // LAPORAN PENDAPATAN
			fmt.Println()
			fmt.Println("========================================")
			fmt.Println("          LAPORAN PENDAPATAN")
			fmt.Println("========================================")
			fmt.Println("Transaksi kendaraan keluar :", transaksiMotor+transaksiMobil)
			fmt.Println("  - Motor                  :", transaksiMotor)
			fmt.Println("  - Mobil                  :", transaksiMobil)
			fmt.Println("----------------------------------------")
			fmt.Println("Pendapatan motor : Rp", pendapatanMotor)
			fmt.Println("Pendapatan mobil : Rp", pendapatanMobil)
			fmt.Println("TOTAL PENDAPATAN : Rp", pendapatanMotor+pendapatanMobil)

		// ---------------------------------------------------------
		case "6": // KELUAR
			fmt.Println()
			fmt.Println("Terima kasih telah menggunakan ParkirKu. Sampai jumpa!")
			jalan = false

		default:
			fmt.Println("[GAGAL] Pilihan menu tidak tersedia. Pilih angka 1-6.")
		}
	}
}
