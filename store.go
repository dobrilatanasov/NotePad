package main

// Everything that touches the disk: the notebook folder, page file names,
// reading and writing text in its original encoding, pins and settings.

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unicode/utf16"
	"unicode/utf8"
	"unsafe"
)

const maxEditable = 10 << 20 // files above 10 MB open read-only

// ---------- locations ----------

func notebookDir() string {
	if d := os.Getenv("NOTEPAD_HOME"); d != "" { // used for testing
		return d
	}
	docs := knownFolder(folderDocuments)
	if docs == "" {
		home, _ := os.UserHomeDir()
		docs = filepath.Join(home, "Documents")
	}
	return filepath.Join(docs, "NotePad")
}

func settingsPath() string {
	if d := os.Getenv("NOTEPAD_HOME"); d != "" {
		return filepath.Join(d, ".settings")
	}
	dir, err := os.UserConfigDir()
	if err != nil {
		return filepath.Join(notebookDir(), ".settings")
	}
	return filepath.Join(dir, "NotePad", "settings.ini")
}

// ensureNotebook creates the notebook folder and checks that a file can be
// written in it (Controlled folder access can block both).
func ensureNotebook() error {
	dir := notebookDir()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	probe := filepath.Join(dir, ".np-write-test")
	if err := os.WriteFile(probe, nil, 0o644); err != nil {
		return err
	}
	return os.Remove(probe)
}

func pinsPath() string { return filepath.Join(notebookDir(), ".pins") }

func samePath(a, b string) bool {
	if a == "" || b == "" {
		return false
	}
	return strings.EqualFold(filepath.Clean(a), filepath.Clean(b))
}

func inNotebook(path string) bool {
	return samePath(filepath.Dir(path), notebookDir())
}

// ---------- page names ----------

// splitName turns "2026-12-11 Meeting notes.txt" into its date and title.
// A file without the date prefix keeps its whole name as the title.
func splitName(base string) (date time.Time, title string, dated bool) {
	name := strings.TrimSuffix(base, filepath.Ext(base))
	if len(name) >= 10 {
		if t, err := time.ParseInLocation("2006-01-02", name[:10], time.Local); err == nil {
			rest := strings.TrimSpace(name[10:])
			return t, rest, true
		}
	}
	return time.Time{}, name, false
}

func cleanTitle(s string) string {
	var b strings.Builder
	for _, r := range s {
		if r < 32 || strings.ContainsRune(`\/:*?"<>|`, r) {
			continue
		}
		b.WriteRune(r)
	}
	t := strings.TrimRight(strings.TrimSpace(b.String()), ". ")
	if utf8.RuneCountInString(t) > 120 {
		t = string([]rune(t)[:120])
	}
	return t
}

// uniquePath returns dir\name.ext, or dir\name (2).ext and so on if taken.
// The file at `self` (the page being renamed) does not count as taken.
func uniquePath(dir, name, ext, self string) string {
	p := filepath.Join(dir, name+ext)
	for i := 2; ; i++ {
		if _, err := os.Stat(p); os.IsNotExist(err) || samePath(p, self) {
			return p
		}
		p = filepath.Join(dir, fmt.Sprintf("%s (%d)%s", name, i, ext))
	}
}

func longDate(t time.Time) string { return t.Format("02 January 2006") }

// ---------- encodings ----------

type encoding int

const (
	encUTF8 encoding = iota
	encUTF8BOM
	encUTF16LE
	encUTF16BE
	encANSI
)

type fileText struct {
	text     string // always with \r\n line breaks
	enc      encoding
	eol      string
	readOnly bool
}

func readText(path string) (fileText, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return fileText{}, err
	}
	ft := fileText{readOnly: len(data) > maxEditable}
	switch {
	case bytes.HasPrefix(data, []byte{0xEF, 0xBB, 0xBF}):
		ft.enc, ft.text = encUTF8BOM, string(data[3:])
	case bytes.HasPrefix(data, []byte{0xFF, 0xFE}):
		ft.enc, ft.text = encUTF16LE, decode16(data[2:], binary.LittleEndian)
	case bytes.HasPrefix(data, []byte{0xFE, 0xFF}):
		ft.enc, ft.text = encUTF16BE, decode16(data[2:], binary.BigEndian)
	case utf8.Valid(data):
		ft.enc, ft.text = encUTF8, string(data)
	default:
		ft.enc, ft.text = encANSI, fromANSI(data)
	}
	ft.eol = "\r\n"
	if i := strings.IndexAny(ft.text, "\r\n"); i >= 0 {
		switch {
		case strings.HasPrefix(ft.text[i:], "\r\n"):
		case ft.text[i] == '\n':
			ft.eol = "\n"
		default:
			ft.eol = "\r"
		}
	}
	ft.text = toCRLF(strings.ReplaceAll(ft.text, "\x00", ""))
	return ft, nil
}

func toCRLF(s string) string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	s = strings.ReplaceAll(s, "\r", "\n")
	return strings.ReplaceAll(s, "\n", "\r\n")
}

func decode16(b []byte, order binary.ByteOrder) string {
	u := make([]uint16, len(b)/2)
	for i := range u {
		u[i] = order.Uint16(b[i*2:])
	}
	return string(utf16.Decode(u))
}

func encode16(s string, order binary.AppendByteOrder, bom []byte) []byte {
	u := utf16.Encode([]rune(s))
	out := make([]byte, len(bom), len(bom)+len(u)*2)
	copy(out, bom)
	for _, c := range u {
		out = order.AppendUint16(out, c)
	}
	return out
}

func fromANSI(b []byte) string {
	if len(b) == 0 {
		return ""
	}
	n := call(pMultiByteToWideChar, 0 /*CP_ACP*/, 0, uintptr(unsafe.Pointer(&b[0])), uintptr(len(b)), 0, 0)
	if n == 0 {
		return string(b)
	}
	w := make([]uint16, n)
	call(pMultiByteToWideChar, 0, 0, uintptr(unsafe.Pointer(&b[0])), uintptr(len(b)), uintptr(unsafe.Pointer(&w[0])), n)
	return string(utf16.Decode(w))
}

// toANSI returns ok=false when some characters do not exist in the
// system code page; the caller then saves as UTF-8 so nothing is lost.
func toANSI(s string) ([]byte, bool) {
	if s == "" {
		return nil, true
	}
	w := utf16.Encode([]rune(s))
	var lossy int32
	n := call(pWideCharToMultiByte, 0, 0, uintptr(unsafe.Pointer(&w[0])), uintptr(len(w)), 0, 0, 0, uintptr(unsafe.Pointer(&lossy)))
	if n == 0 || lossy != 0 {
		return nil, false
	}
	b := make([]byte, n)
	call(pWideCharToMultiByte, 0, 0, uintptr(unsafe.Pointer(&w[0])), uintptr(len(w)), uintptr(unsafe.Pointer(&b[0])), n, 0, 0)
	return b, true
}

// writeText saves text (with \r\n breaks) in the given encoding and line
// ending. It writes a temporary file first, so a crash never leaves half a page.
func writeText(path, text string, enc encoding, eol string) (encoding, error) {
	if eol != "\r\n" {
		text = strings.ReplaceAll(text, "\r\n", eol)
	}
	var data []byte
	switch enc {
	case encUTF8BOM:
		data = append([]byte{0xEF, 0xBB, 0xBF}, text...)
	case encUTF16LE:
		data = encode16(text, binary.LittleEndian, []byte{0xFF, 0xFE})
	case encUTF16BE:
		data = encode16(text, binary.BigEndian, []byte{0xFE, 0xFF})
	case encANSI:
		if b, ok := toANSI(text); ok {
			data = b
		} else {
			enc = encUTF8BOM
			data = append([]byte{0xEF, 0xBB, 0xBF}, text...)
		}
	default:
		data = []byte(text)
	}
	tmp := path + ".np-tmp"
	if err := os.WriteFile(tmp, data, 0o644); err == nil {
		if err = os.Rename(tmp, path); err == nil {
			return enc, nil
		}
		os.Remove(tmp)
	}
	return enc, os.WriteFile(path, data, 0o644) // e.g. folder not writable for new files
}

// ---------- index ----------

type entry struct {
	path   string
	title  string
	date   time.Time
	pinned bool
}

func listPages() []entry {
	dir := notebookDir()
	items, _ := os.ReadDir(dir)
	pins := loadPins()
	var out []entry
	for _, it := range items {
		name := it.Name()
		if it.IsDir() || !strings.EqualFold(filepath.Ext(name), ".txt") {
			continue
		}
		d, title, dated := splitName(name)
		if !dated {
			if info, err := it.Info(); err == nil {
				d = info.ModTime()
			}
		}
		if title == "" {
			title = "Untitled"
		}
		out = append(out, entry{path: filepath.Join(dir, name), title: title, date: d, pinned: pins[strings.ToLower(name)]})
	}
	sort.SliceStable(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if a.pinned != b.pinned {
			return a.pinned
		}
		if !a.date.Equal(b.date) {
			return a.date.After(b.date)
		}
		return strings.ToLower(a.title) < strings.ToLower(b.title)
	})
	return out
}

// ---------- pins (stored next to the pages, so they travel with the folder) ----------

func loadPins() map[string]bool {
	m := map[string]bool{}
	data, err := os.ReadFile(pinsPath())
	if err != nil {
		return m
	}
	for _, l := range strings.Split(string(data), "\n") {
		if l = strings.TrimSpace(l); l != "" {
			m[strings.ToLower(l)] = true
		}
	}
	return m
}

func savePins(m map[string]bool) {
	var names []string
	for n, on := range m {
		if on {
			names = append(names, n)
		}
	}
	sort.Strings(names)
	p := pinsPath()
	if len(names) == 0 {
		os.Remove(p)
		return
	}
	pw, _ := syscall.UTF16PtrFromString(p)
	syscall.SetFileAttributes(pw, syscall.FILE_ATTRIBUTE_NORMAL)
	os.WriteFile(p, []byte(strings.Join(names, "\r\n")+"\r\n"), 0o644)
	syscall.SetFileAttributes(pw, syscall.FILE_ATTRIBUTE_HIDDEN)
}

func setPinned(path string, on bool) {
	m := loadPins()
	m[strings.ToLower(filepath.Base(path))] = on
	savePins(m)
}

func renamePin(oldPath, newPath string) {
	m := loadPins()
	k := strings.ToLower(filepath.Base(oldPath))
	if m[k] {
		delete(m, k)
		m[strings.ToLower(filepath.Base(newPath))] = true
		savePins(m)
	}
}

// recycle moves a file to the Recycle Bin.
func recycle(path string) bool {
	from := append(utf16.Encode([]rune(path)), 0, 0)
	op := SHFILEOPSTRUCTW{
		WFunc:  FO_DELETE,
		PFrom:  &from[0],
		FFlags: FOF_ALLOWUNDO | FOF_NOCONFIRMATION | FOF_SILENT | FOF_NOERRORUI,
	}
	return call(pSHFileOperationW, ptr(&op)) == 0
}

// ---------- settings ----------

type settings struct {
	Theme    int
	ZoomNum  int
	ZoomDen  int
	Last     string
	X, Y     int
	W, H     int
	Asked    bool // install question already answered
	Welcomed bool // the Welcome page was written once
}

func loadSettings() settings {
	s := settings{W: 760, H: 560, X: -1, Y: -1}
	data, err := os.ReadFile(settingsPath())
	if err != nil {
		return s
	}
	data = bytes.TrimPrefix(data, []byte{0xEF, 0xBB, 0xBF}) // e.g. after editing in Notepad
	for _, l := range strings.Split(string(data), "\n") {
		k, v, ok := strings.Cut(strings.TrimSpace(l), "=")
		if !ok {
			continue
		}
		n, _ := strconv.Atoi(v)
		switch k {
		case "theme":
			if n >= 0 && n < 3 {
				s.Theme = n
			}
		case "zoom":
			a, b, _ := strings.Cut(v, "/")
			s.ZoomNum, _ = strconv.Atoi(a)
			s.ZoomDen, _ = strconv.Atoi(b)
		case "last":
			s.Last = v
		case "x":
			s.X = n
		case "y":
			s.Y = n
		case "w":
			s.W = n
		case "h":
			s.H = n
		case "asked":
			s.Asked = n == 1
		case "welcomed":
			s.Welcomed = n == 1
		}
	}
	return s
}

func (s settings) save() {
	p := settingsPath()
	os.MkdirAll(filepath.Dir(p), 0o755)
	b := func(v bool) int {
		if v {
			return 1
		}
		return 0
	}
	out := fmt.Sprintf("theme=%d\r\nzoom=%d/%d\r\nlast=%s\r\nx=%d\r\ny=%d\r\nw=%d\r\nh=%d\r\nasked=%d\r\nwelcomed=%d\r\n",
		s.Theme, s.ZoomNum, s.ZoomDen, s.Last, s.X, s.Y, s.W, s.H, b(s.Asked), b(s.Welcomed))
	os.WriteFile(p, []byte(out), 0o644)
}

const welcomeText = `This is your notebook. Every page is a plain .txt file in
Documents\NotePad, named by its date and title.

Pages save themselves while you type. There is no save button.

  Ctrl+N          new page
  Ctrl+Shift+N    new window
  Ctrl+O          index of all pages (type to filter, Enter to open)
  Ctrl+T          switch theme: light, dark, matrix
  Ctrl+Shift+C    copy the whole page
  Ctrl+wheel      zoom text, Ctrl+0 resets
  Esc             back from the index to the page

In the index, hover a page to pin it to the top or move it to the
Recycle Bin. Middle-click a page to open it in a new window.

Drop any .txt file on the window to edit it where it is.

You can delete this page.
`
