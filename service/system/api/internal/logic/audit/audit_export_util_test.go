package audit

import "testing"

func TestParseExportRange(t *testing.T) {
	_, _, err := ParseExportRange("", "")
	if err == nil {
		t.Fatal("want error for empty")
	}
	_, _, err = ParseExportRange("2026-01-01 00:00:00", "2026-01-01 00:00:00")
	if err == nil {
		t.Fatal("want error when to==from")
	}
	_, _, err = ParseExportRange("2026-01-01 00:00:00", "2026-03-01 00:00:00")
	if err == nil {
		t.Fatal("want error for span>31d")
	}
	from, to, err := ParseExportRange("2026-01-01 00:00:00", "2026-01-02 00:00:00")
	if err != nil {
		t.Fatal(err)
	}
	if !to.After(from) {
		t.Fatalf("to should be after from")
	}
}

func TestWriteCSV(t *testing.T) {
	data, err := WriteCSV([]string{"a", "b"}, [][]string{{"1", "2"}})
	if err != nil {
		t.Fatal(err)
	}
	if len(data) < 3 || data[0] != 0xEF {
		t.Fatalf("expect utf8 bom, got %v", data[:3])
	}
}
