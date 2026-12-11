package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestRoundTripKeepsEncodingAndLineEndings(t *testing.T) {
	dir := t.TempDir()
	cases := []struct {
		name string
		raw  []byte
		enc  encoding
		eol  string
	}{
		{"utf8-lf", []byte("a\nб\n"), encUTF8, "\n"},
		{"utf8bom-crlf", append([]byte{0xEF, 0xBB, 0xBF}, "a\r\nб\r\n"...), encUTF8BOM, "\r\n"},
		{"utf16le", []byte{0xFF, 0xFE, 'h', 0, 'i', 0, '\r', 0, '\n', 0}, encUTF16LE, "\r\n"},
		{"ansi-cr", []byte("caf\xe9\rx"), encANSI, "\r"}, // not valid UTF-8
	}
	for _, c := range cases {
		p := filepath.Join(dir, c.name+".txt")
		os.WriteFile(p, c.raw, 0o644)
		ft, err := readText(p)
		if err != nil {
			t.Fatal(err)
		}
		if ft.enc != c.enc || ft.eol != c.eol {
			t.Errorf("%s: got enc %d eol %q", c.name, ft.enc, ft.eol)
		}
		if _, err := writeText(p, ft.text, ft.enc, ft.eol); err != nil {
			t.Fatal(err)
		}
		back, _ := os.ReadFile(p)
		if string(back) != string(c.raw) {
			t.Errorf("%s: file changed after open+save: %q -> %q", c.name, c.raw, back)
		}
	}
}

func TestANSIFallsBackToUTF8WhenLossy(t *testing.T) {
	p := filepath.Join(t.TempDir(), "x.txt")
	enc, err := writeText(p, "emoji 😀", encANSI, "\r\n")
	if err != nil || enc != encUTF8BOM {
		t.Fatalf("enc %d err %v", enc, err)
	}
}

func TestNames(t *testing.T) {
	d, title, dated := splitName("2026-12-11 Meeting notes.txt")
	if !dated || title != "Meeting notes" || d.Format("2006-01-02") != "2026-12-11" {
		t.Errorf("got %v %q %v", d, title, dated)
	}
	if _, title, dated := splitName("shopping.txt"); dated || title != "shopping" {
		t.Errorf("undated: %q %v", title, dated)
	}
	if got := cleanTitle(` a/b:c*?"<>| . `); got != "abc" {
		t.Errorf("cleanTitle: %q", got)
	}
	if got := longDate(time.Date(2026, 12, 1, 0, 0, 0, 0, time.Local)); got != "01 December 2026" {
		t.Errorf("longDate: %q", got)
	}
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "a.txt"), nil, 0o644)
	if got := filepath.Base(uniquePath(dir, "a", ".txt", "")); got != "a (2).txt" {
		t.Errorf("uniquePath: %q", got)
	}
	if got := filepath.Base(uniquePath(dir, "a", ".txt", filepath.Join(dir, "a.txt"))); got != "a.txt" {
		t.Errorf("uniquePath self: %q", got)
	}
}

func TestPinnedFirst(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("NOTEPAD_HOME", dir)
	for _, n := range []string{"2026-12-01 Old.txt", "2026-12-10 New.txt", "2026-11-01 Pinned.txt", "notes.md"} {
		os.WriteFile(filepath.Join(dir, n), []byte("x"), 0o644)
	}
	setPinned(filepath.Join(dir, "2026-11-01 Pinned.txt"), true)
	got := listPages()
	want := []string{"Pinned", "New", "Old"}
	if len(got) != len(want) {
		t.Fatalf("got %d pages", len(got))
	}
	for i, w := range want {
		if got[i].title != w {
			t.Errorf("row %d: %q, want %q", i, got[i].title, w)
		}
	}
	renamePin(filepath.Join(dir, "2026-11-01 Pinned.txt"), filepath.Join(dir, "2026-11-01 Renamed.txt"))
	if !loadPins()["2026-11-01 renamed.txt"] {
		t.Error("pin did not follow the rename")
	}
}

func TestSettingsRoundTripAndBOM(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("NOTEPAD_HOME", dir)
	s := loadSettings()
	s.Theme, s.Welcomed, s.Asked = 2, true, true
	s.save()
	if got := loadSettings(); got.Theme != 2 || !got.Welcomed || !got.Asked {
		t.Fatalf("round trip: %+v", got)
	}
	// edited in Windows Notepad: saved with a BOM
	os.WriteFile(settingsPath(), []byte("\xEF\xBB\xBFtheme=1\r\n"), 0o644)
	if got := loadSettings(); got.Theme != 1 || got.Welcomed {
		t.Fatalf("BOM: %+v", got)
	}
}

func TestEnsureNotebookReportsBlockedFolder(t *testing.T) {
	file := filepath.Join(t.TempDir(), "afile")
	os.WriteFile(file, nil, 0o644)
	t.Setenv("NOTEPAD_HOME", filepath.Join(file, "nb")) // can't be created
	if ensureNotebook() == nil {
		t.Fatal("expected an error")
	}
	t.Setenv("NOTEPAD_HOME", t.TempDir())
	if err := ensureNotebook(); err != nil {
		t.Fatal(err)
	}
}
