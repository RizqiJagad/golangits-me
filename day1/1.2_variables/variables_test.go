package variables

import "testing"

func TestDemoVarVsShortDec(t *testing.T) {
	count, name := DemoVarVsShortDec()
	if count != 10 {
		t.Errorf("Expected count to be 10, got %d", count)
	}
	if name != "Taqiy" {
		t.Errorf("Expected name to be 'Taqiy', got %s", name)
	}
}

func TestDemoShadowingBug(t *testing.T) {
	shadowed, correct := DemoShadowingBug()

	if shadowed != 0 {
		t.Errorf("Expected shadowed to be 0 due to shadowing scope bug, got %d", shadowed)
	}

	if correct != 100 {
		t.Errorf("Expected correct to be 100, got %d", correct)
	}
}

func TestDemoMultipleDeclaration(t *testing.T) {
	a, b, c := DemoMultipleDeclaration()
	if a != 1 || b != "Go" || c != true {
		t.Errorf("Multiple declaration variables not set correctly")
	}
}
