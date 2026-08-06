package main

import (
	"path/filepath"
	"testing"
)

func sampleRecords() [][]string {
	return [][]string{
		{"name", "score", "class"},
		{"Alice", "90", "A"},
		{"Bob", "75", "B"},
		{"Cara", "88", "A"},
	}
}

func writeSample(t *testing.T) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "s.csv")
	rows := sampleRecords()
	out := ""
	for i, r := range rows {
		if i > 0 {
			out += "\n"
		}
		out += r[0] + "," + r[1] + "," + r[2]
	}
	if err := writeFile(p, out); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestColIndex(t *testing.T) {
	h := []string{"name", "score", "class"}
	if got := colIndex(h, "score"); got != 1 {
		t.Errorf("by name: got %d", got)
	}
	if got := colIndex(h, "2"); got != 1 {
		t.Errorf("by number: got %d", got)
	}
	if got := colIndex(h, "nope"); got != -1 {
		t.Errorf("missing: got %d", got)
	}
	if got := colIndex(h, "9"); got != -1 {
		t.Errorf("out of range: got %d", got)
	}
}

func TestIsNumber(t *testing.T) {
	cases := map[string]bool{"90": true, "3.14": true, "  -5 ": true, "A": false, "": false}
	for in, want := range cases {
		if got := isNumber(in); got != want {
			t.Errorf("isNumber(%q)=%v want %v", in, got, want)
		}
	}
}

func TestNumericCol(t *testing.T) {
	recs := sampleRecords()
	vals, name, err := numericCol(recs, "score")
	if err != nil {
		t.Fatal(err)
	}
	if name != "score" {
		t.Errorf("name=%q", name)
	}
	if len(vals) != 3 || vals[0] != 90 {
		t.Errorf("vals=%v", vals)
	}
	if _, _, err := numericCol(recs, "class"); err == nil {
		t.Error("class should error (non-numeric)")
	}
	if _, _, err := numericCol(recs, "nope"); err == nil {
		t.Error("missing col should error")
	}
}

func TestReadRows(t *testing.T) {
	p := writeSample(t)
	recs, err := readRows(p)
	if err != nil {
		t.Fatal(err)
	}
	if len(recs) != 4 {
		t.Errorf("rows=%d", len(recs))
	}
}

func TestCmdSumMeanMaxMin(t *testing.T) {
	p := writeSample(t)
	recs := readFile(t, p)
	_ = cmdSum(recs, "score")
	_ = cmdMean(recs, "score")
	_ = cmdMax(recs, "score")
	_ = cmdMin(recs, "score")
}

func TestCmdFilter(t *testing.T) {
	p := writeSample(t)
	recs := readFile(t, p)
	if err := cmdFilter(recs, "class", "A"); err != nil {
		t.Fatal(err)
	}
	if err := cmdFilter(recs, "nope", "A"); err == nil {
		t.Error("should error on missing col")
	}
}

func TestCmdSort(t *testing.T) {
	p := writeSample(t)
	recs := readFile(t, p)
	if err := cmdSort(recs, "score", false); err != nil {
		t.Fatal(err)
	}
	if err := cmdSort(recs, "score", true); err != nil {
		t.Fatal(err)
	}
	if err := cmdSort(recs, "name", false); err != nil {
		t.Fatal(err)
	}
	if err := cmdSort(recs, "nope", false); err == nil {
		t.Error("should error on missing col")
	}
}
