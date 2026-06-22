package variables

// DemoVarVsShortDec membedakan deklarasi var dan :=
// var digunakan untuk: deklarasi level paket, deklarasi tanpa inisialisasi awal (mengandalkan zero value), atau ketika ingin menentukan tipe secara eksplisit yang berbeda dari default compiler.
// := digunakan untuk inisialisasi lokal dalam function secara ringkas.
func DemoVarVsShortDec() (int, string) {
	var count int // count bernilai 0 (zero value)
	name := "Taqiy" // short declaration, tipe dideteksi otomatis sebagai string

	count = 10
	return count, name
}

// DemoShadowingBug mendemonstrasikan shadowing variable yang sering menjadi bug bagi developer JS.
// Di Go, := dalam scope if/for akan membuat variabel baru yang menutupi (shadow) variabel di scope luar.
func DemoShadowingBug() (int, int) {
	x := 10
	shadowed := 0

	if x > 5 {
		// CARA SALAH: short declaration := di sini membuat variabel baru 'shadowed' yang hanya hidup di dalam blok if!
		// Variabel 'shadowed' di scope luar tidak terupdate.
		shadowed := 100 
		_ = shadowed // membungkam error unused variable
	}

	// CARA BENAR: meng-assign ulang (re-assignment) menggunakan = tanpa :
	correct := 0
	if x > 5 {
		correct = 100
	}

	return shadowed, correct // return (0, 100)
}

// DemoMultipleDeclaration menunjukkan cara mendeklarasikan banyak variabel sekaligus.
func DemoMultipleDeclaration() (int, string, bool) {
	var (
		a = 1
		b = "Go"
		c = true
	)
	return a, b, c
}
