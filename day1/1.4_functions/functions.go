package functions

import "errors"

// User struct sederhana untuk mendemonstrasikan Method
type User struct {
	FirstName string
	LastName  string
}

// 1. Multiple Return Values & Named Return Values
// Go tidak menggunakan exception (try-catch) melainkan return error.
// Named return values secara implisit mendeklarasikan variabel yang akan di-return di awal fungsi.
func Divide(a, b float64) (result float64, err error) {
	if b == 0 {
		err = errors.New("pembagian dengan nol")
		return // Naked return: otomatis mengembalikan nilai dari variabel 'result' (0) dan 'err'
	}
	result = a / b
	return // Naked return
}

// 2. Variadic Function
// Menerima jumlah argumen bertipe sama yang dinamis (mirip rest parameter ... di JS).
func SumAll(numbers ...int) int {
	total := 0
	for _, num := range numbers {
		total += num
	}
	return total
}

// 3. Closure (Anonymous Function)
// Fungsi yang menangkap state dari scope luar.
func SequenceGenerator() func() int {
	i := 0
	return func() int {
		i++
		return i
	}
}

// 4. Methods
// Fungsi yang terikat ke struct tertentu menggunakan Receiver.
// Value receiver: tidak mengubah struct asli (bekerja pada salinan).
func (u User) GetFullName() string {
	return u.FirstName + " " + u.LastName
}

// Pointer receiver: bisa mengubah field di struct asli (akan dipelajari lebih dalam di Hari 2,
// namun di sini kita berikan contoh dasar).
func (u *User) ChangeLastName(newLastName string) {
	u.LastName = newLastName
}
