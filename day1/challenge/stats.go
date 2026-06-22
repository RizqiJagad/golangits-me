package challenge

import (
	"errors"
)

// CalculateStats menghitung mean, median, dan mode dari slice float64.
//
// Kewajiban Implementasi:
// 1. Gunakan multiple return values (mean, median, mode, error).
// 2. Gunakan defer statement untuk mencatat log penyelesaian fungsi (misal: mencetak "Statistik berhasil dihitung" atau sejenisnya).
// 3. Gunakan switch statement untuk validasi input (misal: jika slice nil atau kosong).
// 4. Perlu melakukan sorting untuk mencari median. Kamu bisa menggunakan package standar `sort` dari Go.
func CalculateStats(numbers []float64) (mean, median, mode float64, err error) {
	// TODO: Implementasi logika Anda di sini.
	//
	// Petunjuk:
	// - Mean: Rata-rata dari semua angka.
	// - Median: Nilai tengah setelah data diurutkan. Jika genap, rata-rata dari 2 nilai tengah.
	// - Mode: Angka yang paling sering muncul (jika ada lebih dari satu, ambil salah satu yang terkecil/terbesar,
	//          atau jika semua frekuensinya sama/hanya muncul 1x sedangkan panjang > 1, definisikan dengan bijak).
	//          Untuk test, jika numbers kosong, kembalikan error.
	
	return 0, 0, 0, errors.New("not implemented")
}
