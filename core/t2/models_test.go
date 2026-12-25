package t2

import "testing"

func TestIsModel_MacBookPro154(t *testing.T) {
	if !IsModel("MacBookPro15,4") {
		t.Fatal("MacBookPro15,4 must be T2")
	}
	if IsModel("MacBookPro9,2") {
		t.Fatal("MacBookPro9,2 must not be T2")
	}
}

func TestFirmwareClass(t *testing.T) {
	if FirmwareClass("MacBookPro15,4") != "t2" {
		t.Fatalf("want t2")
	}
	if FirmwareClass("MacBookPro9,2") != "none" {
		t.Fatalf("want none")
	}
}

func TestCSRActiveConfig(t *testing.T) {
	b := CSRActiveConfig()
	if len(b) != 4 || b[0] != 0x03 || b[1] != 0x08 {
		t.Fatalf("unexpected csr bytes % x", b)
	}
}