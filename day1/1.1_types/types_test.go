package types

import (
	"testing"
)

func TestGetZeroValues(t *testing.T) {
	// Memanggil fungsi untuk menguji zero value
}

func TestZeroValues(t *testing.T) {
	i, f, s, b := GetZeroValues()

	if i != 0 {
		t.Errorf("Expected zero value of int to be 0, got %d", i)
	}
	if f != 0.0 {
		t.Errorf("Expected zero value of float64 to be 0.0, got %f", f)
	}
	if s != "" {
		t.Errorf("Expected zero value of string to be empty string, got %q", s)
	}
	if b != false {
		t.Errorf("Expected zero value of bool to be false, got %t", b)
	}
}

func TestConvertIntToFloat(t *testing.T) {
	val := 42
	result := ConvertIntToFloat(val)
	expected := 42.0

	if result != expected {
		t.Errorf("Expected %f, got %f", expected, result)
	}
}

func TestTypeAssertionDemo(t *testing.T) {
	// Kasus Sukses
	val, err := TypeAssertionDemo("Halo Taqiy")
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
	if val != "Halo Taqiy" {
		t.Errorf("Expected 'Halo Taqiy', got %q", val)
	}

	// Kasus Gagal
	_, err = TypeAssertionDemo(123)
	if err == nil {
		t.Errorf("Expected error for non-string type assertion, got nil")
	}
}

func TestIotaConstants(t *testing.T) {
	if Senin != 0 || Selasa != 1 || Rabu != 2 || Kamis != 3 || Jumat != 4 {
		t.Errorf("Iota constants not mapped correctly")
	}
}
