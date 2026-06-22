package types

import "fmt"

// ZeroValueDemo menunjukkan zero value di Go.
// Di Go, variabel yang dideklarasikan tanpa nilai awal otomatis mendapatkan "Zero Value", bukan undefined/null.
func GetZeroValues() (int, float64, string, bool) {
	var i int
	var f float64
	var s string
	var b bool
	return i, f, s, b
}

// ConvertIntToFloat mengonversi int ke float64 secara eksplisit.
// Go tidak mengenal implicit conversion (misal: int + float64 tidak bisa langsung dijumlahkan).
func ConvertIntToFloat(a int) float64 {
	return float64(a)
}

// TypeAssertionDemo menunjukkan cara aman mengambil tipe asli dari empty interface (interface{}).
func TypeAssertionDemo(val interface{}) (string, error) {
	// Type assertion: val.(string)
	str, ok := val.(string)
	if !ok {
		return "", fmt.Errorf("nilai bukan bertipe string")
	}
	return str, nil
}

// Konstanta menggunakan iota untuk mendefinisikan enum hari kerja.
const (
	Senin = iota // 0
	Selasa       // 1
	Rabu         // 2
	Kamis        // 3
	Jumat        // 4
)
