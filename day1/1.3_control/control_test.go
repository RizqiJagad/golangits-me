package control

import (
	"reflect"
	"testing"
)

func TestDemoIfInitialization(t *testing.T) {
	// Kasus Sukses
	res, err := DemoIfInitialization(1)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
	if res != "User: Taqiy" {
		t.Errorf("Expected 'User: Taqiy', got %q", res)
	}

	// Kasus Gagal
	_, err = DemoIfInitialization(99)
	if err == nil {
		t.Errorf("Expected error for unknown userID, got nil")
	}
}

func TestDemoForLoop(t *testing.T) {
	sum, n := DemoForLoop()
	if sum != 10 {
		t.Errorf("Expected sum to be 10, got %d", sum)
	}
	if n != 5 {
		t.Errorf("Expected n to be 5, got %d", n)
	}
}

func TestDemoSwitchTagless(t *testing.T) {
	tests := []struct {
		score    int
		expected string
	}{
		{95, "A"},
		{85, "B"},
		{75, "C"},
		{50, "D"},
	}

	for _, tt := range tests {
		res := DemoSwitchTagless(tt.score)
		if res != tt.expected {
			t.Errorf("Score %d: expected %s, got %s", tt.score, tt.expected, res)
		}
	}
}

func TestDemoDefer(t *testing.T) {
	// Memverifikasi urutan penulisan logs dan eksekusi defer.
	// Kita akan membuat test helper atau melihat efek defer pada named returns.
	logs := DemoDefer()
	expected := []string{"Mulai", "Selesai"}
	if !reflect.DeepEqual(logs, expected) {
		t.Errorf("Expected slice %v, got %v (defer executes after the return statement evaluation)", expected, logs)
	}
}

func TestDemoDeferNamedReturn(t *testing.T) {
	res := DemoDeferNamedReturn()
	if res != 15 {
		t.Errorf("Expected named return value to be modified by defer to 15, got %d", res)
	}
}
