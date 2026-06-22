package control

import (
	"errors"
	"fmt"
)

// DemoIfInitialization menunjukkan if dengan initialization statement.
// Variabel 'err' hanya memiliki scope di dalam blok if-else tersebut (mengurangi polusi namespace).
func DemoIfInitialization(userID int) (string, error) {
	// Pattern idiomatic Go: jalankan fungsi, inisialisasi hasilnya, lalu langsung cek kondisinya.
	if name, err := getUserName(userID); err != nil {
		return "", err
	} else {
		// 'name' aman digunakan di sini atau di block if utama.
		return fmt.Sprintf("User: %s", name), nil
	}
	// 'name' tidak bisa diakses di luar scope block if-else ini.
}

func getUserName(userID int) (string, error) {
	if userID == 1 {
		return "Taqiy", nil
	}
	return "", errors.New("user tidak ditemukan")
}

// DemoForLoop menunjukkan loop tunggal di Go.
func DemoForLoop() (int, int) {
	// 1. Standard C-style loop (untuk perulangan indeks)
	sum := 0
	for i := 0; i < 5; i++ {
		sum += i
	}

	// 2. Loop bertindak sebagai while loop (kondisi saja)
	n := 1
	for n < 5 {
		n += 1
	}

	return sum, n // return (10, 5)
}

// DemoSwitchTagless menunjukkan switch statement tanpa tag (tagless) dan tanpa break (tidak fallthrough secara default).
func DemoSwitchTagless(score int) string {
	switch {
	case score >= 90:
		return "A"
	case score >= 80:
		return "B"
	case score >= 70:
		return "C"
	default:
		return "D"
	}
}

// DemoDefer menunjukkan defer statement.
// defer menunda eksekusi suatu fungsi sampai fungsi pembungkusnya selesai dieksekusi (LIFO order).
func DemoDefer() []string {
	var logs []string

	logs = append(logs, "Mulai")

	// defer akan dieksekusi tepat sebelum DemoDefer mengembalikan nilai.
	defer func() {
		logs = append(logs, "Defer 1 (Dijalankan Terakhir)")
	}()
	defer func() {
		logs = append(logs, "Defer 2 (Dijalankan Kedua)")
	}()

	logs = append(logs, "Selesai")

	return logs // logs akan berisi ["Mulai", "Selesai"] saat dievaluasi, tetapi defer akan berjalan setelah itu.
	// Catatan: Karena logs di-return by value (slice/pointer internals), untuk melihat defer memodifikasi data return
	// kita biasanya menggunakan named return value atau memanipulasi pointer. Mari kita test perilakunya.
}

// DemoDeferNamedReturn menunjukkan defer memodifikasi Named Return Value.
func DemoDeferNamedReturn() (result int) {
	defer func() {
		result += 10 // Defer bisa membaca dan memodifikasi named return value sebelum dikembalikan ke pemanggil!
	}()
	return 5 // result diinisialisasi 5, lalu defer menambahkan 10 -> mengembalikan 15
}
