package configure

import "testing"

func TestVMessInboundClientIDGenerationAndValidation(t *testing.T) {
	first, err := NewVMessInboundClientID()
	if err != nil {
		t.Fatal(err)
	}
	second, err := NewVMessInboundClientID()
	if err != nil {
		t.Fatal(err)
	}
	if first == second {
		t.Fatal("generated VMess client IDs must be unique")
	}
	if !IsValidVMessInboundClientID(first) || !IsValidVMessInboundClientID(second) {
		t.Fatalf("generated VMess client IDs must be valid UUIDs: %q, %q", first, second)
	}
	if !IsValidVMessInboundClientID("26A59650-F7E4-4466-A63D-64737DE720B0") {
		t.Fatal("uppercase UUID spelling should remain valid")
	}
	for _, value := range []string{"", "not-a-uuid", "26a59650f7e44466a63d64737de720b0", "00000000-0000-0000-0000-000000000000"} {
		if IsValidVMessInboundClientID(value) {
			t.Errorf("invalid client ID %q was accepted", value)
		}
	}
}
