package main

import "testing"

func TestLoadCountry(t *testing.T) {
	defer func() { ah = sites["NL"] }()

	t.Setenv("AH_COUNTRY", "be")
	if err := loadCountry(); err != nil || ah.apiBase != "https://api.ah.be" {
		t.Fatalf("be: ah=%+v err=%v", ah, err)
	}
	t.Setenv("AH_COUNTRY", "DE")
	if err := loadCountry(); err == nil {
		t.Fatal("expected error for DE")
	}
}

