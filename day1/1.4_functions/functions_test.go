package functions

import "testing"

func TestDivide(t *testing.T) {
	// Kasus Sukses
	res, err := Divide(10, 2)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
	if res != 5 {
		t.Errorf("Expected 5, got %f", res)
	}

	// Kasus Gagal (Pembagian 0)
	_, err = Divide(10, 0)
	if err == nil {
		t.Errorf("Expected error when dividing by zero, got nil")
	}
}

func TestSumAll(t *testing.T) {
	total := SumAll(1, 2, 3, 4, 5)
	if total != 15 {
		t.Errorf("Expected 15, got %d", total)
	}

	totalEmpty := SumAll()
	if totalEmpty != 0 {
		t.Errorf("Expected 0 for empty args, got %d", totalEmpty)
	}
}

func TestSequenceGenerator(t *testing.T) {
	next := SequenceGenerator()

	if v1 := next(); v1 != 1 {
		t.Errorf("Expected first call to return 1, got %d", v1)
	}
	if v2 := next(); v2 != 2 {
		t.Errorf("Expected second call to return 2, got %d", v2)
	}
}

func TestUserMethods(t *testing.T) {
	u := User{FirstName: "Taqiy", LastName: "Yuddin"}

	// Test Value Receiver
	fullName := u.GetFullName()
	if fullName != "Taqiy Yuddin" {
		t.Errorf("Expected 'Taqiy Yuddin', got %s", fullName)
	}

	// Test Pointer Receiver (Modify state)
	u.ChangeLastName("Jagad")
	if u.LastName != "Jagad" {
		t.Errorf("Expected LastName to be changed to 'Jagad', got %s", u.LastName)
	}
	
	fullNameNew := u.GetFullName()
	if fullNameNew != "Taqiy Jagad" {
		t.Errorf("Expected 'Taqiy Jagad', got %s", fullNameNew)
	}
}
