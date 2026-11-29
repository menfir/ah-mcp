package main

import (
	"strings"
	"testing"
)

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

func TestTrimToFirstPeriod(t *testing.T) {
	in := `{"periods":[{"bonusStartDate":"2026-11-23"},{"bonusStartDate":"2026-11-30"}],"x":1}`
	out, err := trimToFirstPeriod([]byte(in))
	if err != nil {
		t.Fatal(err)
	}
	if got := string(out); !strings.Contains(got, "2026-11-23") || strings.Contains(got, "2026-11-30") || !strings.Contains(got, `"x":1`) {
		t.Fatalf("trimToFirstPeriod = %s", got)
	}
}
