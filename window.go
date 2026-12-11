package main

import (
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

const (
	btnNew = iota
	btnIndex
	btnCopy
	btnTheme
	btnImport // only for files outside the notebook

	timerSave   = 1
	timerStatus = 2
	timerRain   = 3

	msgRefreshIndex = WM_APP + 1
)

type button struct {
	id    int
	glyph rune
	tip   string
	r     RECT
}

type pageWin struct {
	hwnd, title, body, filter, list, tip uintptr
	dpi                                  int32
	fonts                                fontSet
	bgBrush                              uintptr
	lastFocus                            uintptr

	// the open page
	path     string
	external bool
	created  time.Time
	dated    bool // file name starts with the date
	enc      encoding
	eol      string
	readOnly bool
	dirty    bool
	saveErr  error // last failed save, nil when saved
	loading  bool
	modTime  time.Time
	status   string

	buttons []button
	hover   int

	// index
	indexOpen bool
	entries   []entry
	shown     []int
	sel       int
	scroll    int32
	rowHover  int
	partHover int

	rain *rainState
}

func (w *pageWin) s(px int32) int32 { return px * w.dpi / 96 }

func (w *pageWin) th() theme { return themes[app.set.Theme] }

// ---------- creation ----------

var creating *pageWin

func newWindow(x, y, wd, ht int32) *pageWin {
	w := &pageWin{hover: -1, rowHover: -1, sel: 0, eol: "\r\n"}
	creating = w
	h := call(pCreateWindowExW, WS_EX_ACCEPTFILES,
		uintptr(unsafe.Pointer(u16(classMain))), uintptr(unsafe.Pointer(u16("NotePad"))),
		WS_OVERLAPPEDWINDOW|WS_CLIPCHILDREN,
		uintptr(x), uintptr(y), uintptr(wd), uintptr(ht), 0, 0, app.hinst, 0)
	creating = nil
	if h == 0 {
		return nil
	}
	return w
}

func (w *pageWin) onCreate() {
	w.dpi = int32(call(pGetDpiForWindow, w.hwnd))
	if w.dpi == 0 {
		w.dpi = 96
	}
	w.fonts = makeFonts(w.dpi)

	w.title = call(pCreateWindowExW, 0, uintptr(unsafe.Pointer(u16("EDIT"))), 0,
		WS_CHILD|WS_VISIBLE|WS_TABSTOP|ES_RIGHT|ES_AUTOHSCROLL, 0, 0, 10, 10, w.hwnd, 0, app.hinst, 0)
	sendMsg(w.title, EM_SETCUEBANNER, 1, uintptr(unsafe.Pointer(u16("Untitled"))))

	w.body = call(pCreateWindowExW, 0, uintptr(unsafe.Pointer(u16("RICHEDIT50W"))), 0,
		WS_CHILD|WS_VISIBLE|WS_VSCROLL|WS_TABSTOP|ES_MULTILINE|ES_AUTOVSCROLL|ES_WANTRETURN|ES_NOHIDESEL,
		0, 0, 10, 10, w.hwnd, 0, app.hinst, 0)
	sendMsg(w.body, EM_SETTEXTMODE, TM_PLAINTEXT|TM_MULTILEVELUNDO|TM_MULTICODEPAGE, 0)
	sendMsg(w.body, EM_EXLIMITTEXT, 0, 0x7FFFFFFE)
	sendMsg(w.body, EM_SETEVENTMASK, 0, ENM_CHANGE)
	sendMsg(w.body, EM_SETOPTIONS, ECOOP_AND, ^uintptr(ECO_AUTOWORDSELECTION))
	lang := sendMsg(w.body, EM_GETLANGOPTIONS, 0, 0)
	sendMsg(w.body, EM_SETLANGOPTIONS, 0, lang&^(IMF_AUTOFONT|IMF_DUALFONT|IMF_AUTOKEYBOARD))
	if app.set.ZoomNum > 0 && app.set.ZoomDen > 0 {
		sendMsg(w.body, EM_SETZOOM, uintptr(app.set.ZoomNum), uintptr(app.set.ZoomDen))
	}

	w.filter = call(pCreateWindowExW, 0, uintptr(unsafe.Pointer(u16("EDIT"))), 0,
		WS_CHILD|WS_TABSTOP|ES_LEFT|ES_AUTOHSCROLL, 0, 0, 10, 10, w.hwnd, 0, app.hinst, 0)
	sendMsg(w.filter, EM_SETCUEBANNER, 1, uintptr(unsafe.Pointer(u16("type to filter…"))))

	w.list = call(pCreateWindowExW, 0, uintptr(unsafe.Pointer(u16(classList))), 0,
		WS_CHILD|WS_VSCROLL, 0, 0, 10, 10, w.hwnd, 0, app.hinst, 0)

	w.tip = call(pCreateWindowExW, WS_EX_TOPMOST, uintptr(unsafe.Pointer(u16("tooltips_class32"))), 0,
		WS_POPUP|TTS_ALWAYSTIP|TTS_NOPREFIX, 0, 0, 0, 0, w.hwnd, 0, app.hinst, 0)

	w.buttons = []button{
		{id: btnNew, glyph: 0xE710, tip: "New page   Ctrl+N"},
		{id: btnIndex, glyph: 0xE8FD, tip: "Index   Ctrl+O"},
		{id: btnCopy, glyph: 0xE8C8, tip: "Copy page   Ctrl+Shift+C"},
		{id: btnTheme, glyph: 0xE706, tip: "Theme   Ctrl+T"},
		{id: btnImport, glyph: 0xE8B5, tip: "Add to notebook"},
	}
	for i, b := range w.buttons {
		ti := TOOLINFOW{UFlags: TTF_SUBCLASS, Hwnd: w.hwnd, UId: uintptr(i), LpszText: u16(b.tip)}
		ti.CbSize = uint32(unsafe.Sizeof(ti))
		sendMsg(w.tip, TTM_ADDTOOLW, 0, ptr(&ti))
	}

	w.applyFonts()
	w.applyTheme()
	call(pDragAcceptFiles, w.hwnd, 1)
}

func (w *pageWin) applyFonts() {
	sendMsg(w.title, WM_SETFONT, w.fonts.title, 1)
	sendMsg(w.filter, WM_SETFONT, w.fonts.filter, 1)
	sendMsg(w.title, EM_SETMARGINS, 3, 0)
	sendMsg(w.filter, EM_SETMARGINS, 3, 0)
	w.applyBodyFormat()
}

func (w *pageWin) applyBodyFormat() {
	t := w.th()
	cf := CHARFORMAT2W{
		DwMask:      CFM_FACE | CFM_SIZE | CFM_COLOR | CFM_CHARSET | CFM_BOLD | CFM_ITALIC | CFM_UNDERLINE,
		YHeight:     210, // 10.5 pt, about 14 px
		CrTextColor: t.fg,
		BCharSet:    1,
	}
	cf.CbSize = uint32(unsafe.Sizeof(cf))
	face, _ := syscall.UTF16FromString(textFace)
	copy(cf.SzFaceName[:31], face)
	sendMsg(w.body, EM_SETCHARFORMAT, SCF_DEFAULT, ptr(&cf))
	sendMsg(w.body, EM_SETCHARFORMAT, SCF_ALL, ptr(&cf))

	pf := PARAFORMAT2{DwMask: PFM_LINESPACING, BLineSpacingRule: 5, DyLineSpacing: 29} // 1.45 lines
	pf.CbSize = uint32(unsafe.Sizeof(pf))
	var cr CHARRANGE
	sendMsg(w.body, EM_EXGETSEL, 0, ptr(&cr))
	all := CHARRANGE{0, -1}
	sendMsg(w.body, EM_EXSETSEL, 0, ptr(&all))
	sendMsg(w.body, EM_SETPARAFORMAT, 0, ptr(&pf))
	sendMsg(w.body, EM_EXSETSEL, 0, ptr(&cr))
}

func (w *pageWin) applyTheme() {
	t := w.th()
	if w.bgBrush != 0 {
		call(pDeleteObject, w.bgBrush)
	}
	w.bgBrush = call(pCreateSolidBrush, uintptr(t.bg))
	sendMsg(w.body, EM_SETBKGNDCOLOR, 0, uintptr(t.bg))
	was := w.loading
	w.loading = true // formatting changes must not count as typing
	w.applyBodyFormat()
	w.loading = was
	scroll := "Explorer"
	if t.dark {
		scroll = "DarkMode_Explorer"
	}
	call(pSetWindowTheme, w.body, uintptr(unsafe.Pointer(u16(scroll))), 0)
	call(pSetWindowTheme, w.list, uintptr(unsafe.Pointer(u16(scroll))), 0)
	dark := uint32(0)
	if t.dark {
		dark = 1
	}
	dwmSet(w.hwnd, DWMWA_USE_IMMERSIVE_DARK_MODE, dark)
	dwmSet(w.hwnd, DWMWA_CAPTION_COLOR, t.caption)
	dwmSet(w.hwnd, DWMWA_TEXT_COLOR, t.capText)
	dwmSet(w.hwnd, DWMWA_BORDER_COLOR, t.line)
	w.buttons[btnTheme].glyph = t.glyph
	call(pInvalidateRect, w.hwnd, 0, 1)
	invalidate(w.title)
	invalidate(w.filter)
	invalidate(w.list)
	invalidate(w.body)
}

// ---------- layout and painting ----------

func (w *pageWin) headerH() int32 { return w.s(62) }

func (w *pageWin) layout() {
	rc := clientRect(w.hwnd)
	W, H := rc.Right, rc.Bottom
	x := w.s(12)
	for i := range w.buttons {
		b := &w.buttons[i]
		if b.id == btnImport && !w.external {
			b.r = RECT{}
		} else {
			b.r = RECT{x, w.s(13), x + w.s(30), w.s(13) + w.s(30)}
			x += w.s(32)
		}
		ti := TOOLINFOW{Hwnd: w.hwnd, UId: uintptr(i), Rect: b.r}
		ti.CbSize = uint32(unsafe.Sizeof(ti))
		sendMsg(w.tip, TTM_NEWTOOLRECTW, 0, ptr(&ti))
	}
	tl := x + w.s(16)
	call(pMoveWindow, w.title, uintptr(tl), uintptr(w.s(12)), uintptr(max32(W-w.s(18)-tl, 10)), uintptr(w.s(26)), 1)

	hh := w.headerH()
	call(pMoveWindow, w.body, 0, uintptr(hh), uintptr(W), uintptr(max32(H-hh, 1)), 1)
	br := clientRect(w.body)
	pad := RECT{w.s(22), w.s(12), br.Right - w.s(14), br.Bottom}
	if pad.Right < pad.Left+20 {
		pad.Right = pad.Left + 20
	}
	sendMsg(w.body, EM_SETRECT, 0, ptr(&pad))

	call(pMoveWindow, w.filter, uintptr(w.s(19)), uintptr(hh+w.s(11)), uintptr(max32(W-w.s(40), 10)), uintptr(w.s(20)), 1)
	lt := hh + w.s(41)
	call(pMoveWindow, w.list, 0, uintptr(lt), uintptr(W), uintptr(max32(H-lt, 1)), 1)
	w.updateListScroll()
	if w.rain != nil {
		call(pMoveWindow, w.rain.hwnd, 0, 0, uintptr(W), uintptr(H), 1)
	}
	call(pInvalidateRect, w.hwnd, 0, 1)
}

func max32(a, b int32) int32 {
	if a > b {
		return a
	}
	return b
}

func (w *pageWin) dateLine() string {
	if w.external {
		s := filepath.Base(filepath.Dir(w.path)) + " · " + longDate(w.modTime)
		if w.readOnly {
			s += " · read-only"
		}
		return s
	}
	return longDate(w.created)
}

func (w *pageWin) paint() {
	var ps PAINTSTRUCT
	hdc := call(pBeginPaint, w.hwnd, ptr(&ps))
	rc := clientRect(w.hwnd)
	t := w.th()

	mem := call(pCreateCompatibleDC, hdc)
	bmp := call(pCreateCompatibleBitmap, hdc, uintptr(rc.Right), uintptr(rc.Bottom))
	oldBmp := call(pSelectObject, mem, bmp)

	fillRect(mem, rc, t.bg)
	call(pSetBkMode, mem, TRANSPARENT)

	oldFont := call(pSelectObject, mem, w.fonts.icon)
	for i, b := range w.buttons {
		if b.r.Right == 0 {
			continue
		}
		g := string(b.glyph)
		if b.id == btnIndex && w.indexOpen {
			g = string(rune(0xE72B))
		}
		col := t.mut
		if i == w.hover {
			roundRect(mem, b.r, w.s(7), t.hi)
			col = t.fg
		}
		call(pSetTextColor, mem, uintptr(col))
		drawText(mem, g, b.r, DT_CENTER|DT_VCENTER|DT_SINGLELINE|DT_NOPREFIX)
	}

	// date under the title, right-aligned with it
	call(pSelectObject, mem, w.fonts.date)
	call(pSetTextColor, mem, uintptr(t.mut))
	dr := RECT{w.s(150), w.s(40), rc.Right - w.s(21), w.s(57)}
	line := w.dateLine()
	drawText(mem, line, dr, DT_RIGHT|DT_SINGLELINE|DT_NOPREFIX|DT_END_ELLIPSIS)
	if w.external {
		tw := textWidth(mem, line)
		call(pSelectObject, mem, w.fonts.iconSmall)
		gr := RECT{dr.Right - tw - w.s(20), dr.Top, dr.Right - tw - w.s(5), dr.Bottom}
		drawText(mem, string(rune(0xE8B7)), gr, DT_RIGHT|DT_SINGLELINE|DT_NOPREFIX)
	}

	hh := w.headerH()
	fillRect(mem, RECT{0, hh - 1, rc.Right, hh}, t.line)
	if w.indexOpen {
		y := hh + w.s(40)
		fillRect(mem, RECT{0, y, rc.Right, y + 1}, t.line)
	}

	call(pBitBlt, hdc, 0, 0, uintptr(rc.Right), uintptr(rc.Bottom), mem, 0, 0, 0x00CC0020)
	call(pSelectObject, mem, oldFont)
	call(pSelectObject, mem, oldBmp)
	call(pDeleteObject, bmp)
	call(pDeleteDC, mem)
	call(pEndPaint, w.hwnd, ptr(&ps))
}

func (w *pageWin) buttonAt(x, y int32) int {
	for i, b := range w.buttons {
		if x >= b.r.Left && x < b.r.Right && y >= b.r.Top && y < b.r.Bottom {
			return i
		}
	}
	return -1
}

// ---------- status in the title bar ----------

func (w *pageWin) setStatus(s string) {
	w.status = s
	setText(w.hwnd, "NotePad · "+s)
}

func (w *pageWin) flash(s string) {
	w.setStatus(s)
	call(pSetTimer, w.hwnd, timerStatus, 1500, 0)
}

func (w *pageWin) restStatus() string {
	switch {
	case w.readOnly:
		return "read-only"
	case w.dirty:
		return "…"
	case w.path == "":
		return "new page"
	}
	return "saved"
}

// ---------- page text ----------

func (w *pageWin) bodyText() string {
	gl := GETTEXTLENGTHEX{Flags: GTL_USECRLF | GTL_PRECISE | GTL_NUMCHARS, Codepage: 1200}
	n := sendMsg(w.body, EM_GETTEXTLENGTHEX, ptr(&gl), 0)
	if n == 0 {
		return ""
	}
	buf := make([]uint16, n+1)
	gt := GETTEXTEX{Cb: uint32((n + 1) * 2), Flags: GT_USECRLF, Codepage: 1200}
	sendMsg(w.body, EM_GETTEXTEX, ptr(&gt), uintptr(unsafe.Pointer(&buf[0])))
	return syscall.UTF16ToString(buf)
}

func (w *pageWin) setBody(s string) {
	w.loading = true
	call(pSetWindowTextW, w.body, uintptr(unsafe.Pointer(u16(s))))
	w.applyBodyFormat()
	sendMsg(w.body, EM_SETSEL, 0, 0)
	sendMsg(w.body, EM_EMPTYUNDOBUFFER, 0, 0)
	sendMsg(w.body, EM_SETREADONLY, boolPtr(w.readOnly), 0)
	sendMsg(w.title, EM_SETREADONLY, boolPtr(w.readOnly), 0)
	w.loading = false
}

func boolPtr(b bool) uintptr {
	if b {
		return 1
	}
	return 0
}

func (w *pageWin) setTitleText(s string) {
	w.loading = true
	setText(w.title, s)
	w.loading = false
}

// newPage clears the window for a fresh page. Nothing is written to disk
// until something is typed.
func (w *pageWin) newPage() {
	w.save()
	w.resetPage()
	w.showIndex(false)
	call(pSetFocus, w.title)
}

func (w *pageWin) resetPage() {
	w.path, w.external, w.readOnly, w.dirty = "", false, false, false
	w.created, w.dated, w.enc, w.eol = time.Now(), true, encUTF8, "\r\n"
	w.setTitleText("")
	w.setBody("")
	w.layout()
	w.setStatus(w.restStatus())
}

func (w *pageWin) open(path string) bool {
	ft, err := readText(path)
	if err != nil {
		messageBox(w.hwnd, "Can't open "+path+".\n\n"+err.Error(), "NotePad", MB_OK|MB_ICONWARNING)
		return false
	}
	w.save()
	info, _ := os.Stat(path)
	w.path = path
	w.external = !inNotebook(path)
	w.enc, w.eol, w.readOnly, w.dirty = ft.enc, ft.eol, ft.readOnly, false
	if info != nil {
		w.modTime = info.ModTime()
	}
	d, title, dated := splitName(filepath.Base(path))
	w.dated = dated && !w.external
	if w.external {
		title = strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
	}
	if w.dated {
		w.created = d
	} else {
		w.created = w.modTime
	}
	w.setTitleText(title)
	w.setBody(ft.text)
	w.showIndex(false)
	w.layout()
	w.setStatus(w.restStatus())
	app.set.Last = path
	call(pSetFocus, w.body)
	return true
}

// reloadIfChanged picks up edits made to the file by another program,
// as long as nothing has been typed here since the last save.
func (w *pageWin) reloadIfChanged() {
	if w.path == "" || w.dirty {
		return
	}
	info, err := os.Stat(w.path)
	if err != nil || info.ModTime().Equal(w.modTime) {
		return
	}
	ft, err := readText(w.path)
	if err != nil {
		return
	}
	var cr CHARRANGE
	sendMsg(w.body, EM_EXGETSEL, 0, ptr(&cr))
	w.enc, w.eol, w.readOnly, w.modTime = ft.enc, ft.eol, ft.readOnly, info.ModTime()
	w.setBody(ft.text)
	sendMsg(w.body, EM_EXSETSEL, 0, ptr(&cr))
	sendMsg(w.body, EM_SCROLLCARET, 0, 0)
	w.flash("reloaded")
}

func (w *pageWin) changed() {
	if w.loading || w.readOnly {
		return
	}
	w.dirty = true
	w.setStatus("…")
	call(pSetTimer, w.hwnd, timerSave, 500, 0)
}

// save writes the page if it changed, renaming the file when the title changed.
func (w *pageWin) save() {
	call(pKillTimer, w.hwnd, timerSave)
	if !w.dirty || w.readOnly {
		return
	}
	text := w.bodyText()
	title := cleanTitle(getText(w.title))

	if w.path == "" && text == "" && title == "" {
		w.dirty = false
		return
	}

	var target string
	if w.external {
		dir, ext := filepath.Dir(w.path), filepath.Ext(w.path)
		cur := strings.TrimSuffix(filepath.Base(w.path), ext)
		if title == "" || title == cur {
			target = w.path
		} else {
			target = uniquePath(dir, title, ext, w.path)
		}
	} else {
		name := title
		if name == "" {
			name = "Untitled " + w.created.Format("15-04")
		}
		if w.dated {
			name = w.created.Format("2006-01-02") + " " + name
		}
		dir := notebookDir()
		if w.path != "" {
			dir = filepath.Dir(w.path)
		}
		if w.path != "" && filepath.Base(w.path) == name+".txt" {
			target = w.path
		} else {
			target = uniquePath(dir, name, ".txt", w.path)
		}
	}

	if w.path != "" && target != w.path {
		if err := os.Rename(w.path, target); err != nil {
			target = w.path // keep the old name rather than lose text
		} else {
			renamePin(w.path, target)
		}
	}
	enc, err := writeText(target, text, w.enc, w.eol)
	if err != nil {
		w.saveErr = err
		w.setStatus("not saved — " + shortErr(err))
		call(pSetTimer, w.hwnd, timerSave, 3000, 0) // try again
		if !w.external && !app.warnedBlocked {
			app.warnedBlocked = true // explain once, not on every retry
			if unblockNotebook(w.hwnd, selfExe(), err) == nil {
				app.warnedBlocked = false
				call(pSetTimer, w.hwnd, timerSave, 200, 0) // save right away
			}
		}
		return
	}
	w.saveErr = nil
	created := w.path == ""
	renamed := w.path != target
	w.path, w.enc, w.dirty = target, enc, false
	if info, err := os.Stat(target); err == nil {
		w.modTime = info.ModTime()
	}
	app.set.Last = target
	if w.status == "…" || strings.HasPrefix(w.status, "not saved") {
		w.setStatus("saved")
	}
	if created || renamed {
		app.refreshIndexes()
	}
}

func shortErr(err error) string {
	s := err.Error()
	if i := strings.LastIndex(s, ": "); i >= 0 {
		s = s[i+2:]
	}
	return s
}

// importPage copies an outside file into the notebook as today's page.
func (w *pageWin) importPage() {
	if !w.external {
		return
	}
	w.save()
	title := cleanTitle(getText(w.title))
	if title == "" {
		title = "Untitled " + time.Now().Format("15-04")
	}
	now := time.Now()
	target := uniquePath(notebookDir(), now.Format("2006-01-02")+" "+title, ".txt", "")
	if _, err := writeText(target, w.bodyText(), encUTF8, "\r\n"); err != nil {
		w.flash("couldn't add — " + shortErr(err))
		return
	}
	w.open(target)
	w.flash("added to notebook")
	app.refreshIndexes()
}

func (w *pageWin) copyPage() {
	if setClipboardText(w.hwnd, w.bodyText()) {
		w.flash("copied")
	}
}

// ---------- commands ----------

func (w *pageWin) click(id int) {
	switch id {
	case btnNew:
		w.newPage()
	case btnIndex:
		w.showIndex(!w.indexOpen)
	case btnCopy:
		w.copyPage()
	case btnTheme:
		app.cycleTheme(w)
	case btnImport:
		w.importPage()
	}
}

// handleKey runs before the focused control sees a key. It returns true
// when the key was used here.
func (w *pageWin) handleKey(m *MSG) bool {
	if m.Message != WM_KEYDOWN && m.Message != WM_SYSKEYDOWN {
		return false
	}
	vk := m.WParam
	ctrl, shift, alt := keyDown(VK_CONTROL), keyDown(VK_SHIFT), keyDown(VK_MENU)
	focus := call(pGetFocus)

	if ctrl && !alt {
		switch vk {
		case 'N':
			if shift {
				app.openWindow("", w)
			} else {
				w.newPage()
			}
			return true
		case 'O':
			w.showIndex(!w.indexOpen)
			return true
		case 'T':
			app.cycleTheme(w)
			return true
		case 'S':
			w.save()
			w.flash("saved")
			return true
		case 'W':
			sendMsg(w.hwnd, WM_CLOSE, 0, 0)
			return true
		case 'C':
			if shift {
				w.copyPage()
				return true
			}
		case '0':
			sendMsg(w.body, EM_SETZOOM, 0, 0)
			return true
		}
		// The editor is plain text: block the rich-text shortcuts
		// (bold, alignment, line spacing, font size …).
		if focus == w.body {
			switch vk {
			case 'A', 'C', 'V', 'X', 'Z', 'Y', VK_BACK, VK_DELETE, VK_INSERT,
				VK_LEFT, VK_RIGHT, VK_UP, VK_DOWN, VK_HOME, VK_END, VK_PRIOR, VK_NEXT:
				return false
			}
			return true
		}
	}

	switch focus {
	case w.title:
		if vk == VK_RETURN || vk == VK_DOWN || vk == VK_TAB {
			call(pSetFocus, w.body)
			return true
		}
	case w.filter:
		switch vk {
		case VK_DOWN:
			w.moveSel(1)
			return true
		case VK_UP:
			w.moveSel(-1)
			return true
		case VK_NEXT:
			w.moveSel(8)
			return true
		case VK_PRIOR:
			w.moveSel(-8)
			return true
		case VK_RETURN:
			w.openSelected(shift)
			return true
		}
	}
	if vk == VK_ESCAPE && w.indexOpen {
		w.showIndex(false)
		return true
	}
	return false
}

func (w *pageWin) close() {
	w.save()
	if w.dirty && w.saveErr != nil {
		// never throw away text that only exists in this window
		if messageBox(w.hwnd, "This page couldn't be saved:\n"+w.saveErr.Error()+
			"\n\nClose it anyway and lose what's on it?\n\n"+
			"Choose No to keep the window open. Ctrl+Shift+C copies the whole page.",
			"NotePad", MB_YESNO|MB_ICONWARNING|MB_DEFBUTTON2) != IDYES {
			return
		}
	}
	if w.path != "" {
		app.set.Last = w.path
	}
	var r RECT
	call(pGetWindowRect, w.hwnd, ptr(&r))
	if call(pIsIconic, w.hwnd) == 0 {
		app.set.X, app.set.Y = int(r.Left), int(r.Top)
		app.set.W, app.set.H = int(r.Right-r.Left), int(r.Bottom-r.Top)
	}
	var num, den int32
	sendMsg(w.body, EM_GETZOOM, uintptr(unsafe.Pointer(&num)), uintptr(unsafe.Pointer(&den)))
	app.set.ZoomNum, app.set.ZoomDen = int(num), int(den)
	app.set.save()
	call(pDestroyWindow, w.hwnd)
}

// ---------- window procedure ----------

func mainProc(hwnd uintptr, msg uint32, wp, lp uintptr) uintptr {
	w := app.wins[hwnd]
	if w == nil && creating != nil {
		w = creating
		w.hwnd = hwnd
		app.wins[hwnd] = w
	}
	if w == nil {
		return call(pDefWindowProcW, hwnd, uintptr(msg), wp, lp)
	}

	switch msg {
	case WM_CREATE:
		w.onCreate()
		return 0
	case WM_SIZE:
		w.layout()
		return 0
	case WM_ERASEBKGND:
		return 1
	case WM_PAINT:
		w.paint()
		return 0
	case WM_CTLCOLOREDIT, WM_CTLCOLORSTATIC:
		t := w.th()
		call(pSetTextColor, wp, uintptr(t.fg))
		call(pSetBkColor, wp, uintptr(t.bg))
		return w.bgBrush
	case WM_COMMAND:
		if hiword(wp) == EN_CHANGE {
			switch lp {
			case w.body, w.title:
				w.changed()
			case w.filter:
				w.applyFilter()
			}
		}
		return 0
	case WM_TIMER:
		switch wp {
		case timerSave:
			w.save()
		case timerStatus:
			call(pKillTimer, hwnd, timerStatus)
			w.setStatus(w.restStatus())
		}
		return 0
	case WM_MOUSEMOVE:
		h := w.buttonAt(int32(loword(lp)), int32(hiword(lp)))
		if h != w.hover {
			w.hover = h
			call(pInvalidateRect, hwnd, 0, 0)
			tme := TRACKMOUSEEVENT{DwFlags: TME_LEAVE, HwndTrack: hwnd}
			tme.CbSize = uint32(unsafe.Sizeof(tme))
			call(pTrackMouseEvent, ptr(&tme))
		}
		return 0
	case WM_MOUSELEAVE:
		if w.hover != -1 {
			w.hover = -1
			call(pInvalidateRect, hwnd, 0, 0)
		}
		return 0
	case WM_SETCURSOR:
		if w.hover >= 0 && loword(lp) == 1 /*HTCLIENT*/ {
			call(pSetCursor, app.handCursor)
			return 1
		}
	case WM_LBUTTONUP:
		if i := w.buttonAt(int32(loword(lp)), int32(hiword(lp))); i >= 0 {
			w.click(w.buttons[i].id)
		}
		return 0
	case WM_ACTIVATE:
		if loword(wp) == 0 {
			w.lastFocus = call(pGetFocus)
			w.save()
		} else {
			w.reloadIfChanged()
			if w.indexOpen {
				w.loadEntries()
			}
			f := w.lastFocus
			if f == 0 {
				f = w.body
				if w.indexOpen {
					f = w.filter
				}
			}
			call(pSetFocus, f)
			app.active = w
		}
		return 0
	case WM_DROPFILES:
		w.dropFiles(wp)
		return 0
	case WM_GETMINMAXINFO:
		mi := (*[5]POINT)(unsafe.Pointer(lp))
		mi[3] = POINT{w.s(380), w.s(260)}
		return 0
	case WM_DPICHANGED:
		w.dpi = int32(hiword(wp))
		w.fonts.free()
		w.fonts = makeFonts(w.dpi)
		w.applyFonts()
		r := (*RECT)(unsafe.Pointer(lp))
		call(pSetWindowPos, hwnd, 0, uintptr(r.Left), uintptr(r.Top), uintptr(r.Right-r.Left), uintptr(r.Bottom-r.Top), SWP_NOZORDER|SWP_NOACTIVATE)
		w.layout()
		return 0
	case msgRefreshIndex:
		if w.indexOpen {
			w.loadEntries()
		}
		return 0
	case WM_CLOSE:
		w.close()
		return 0
	case WM_DESTROY:
		w.fonts.free()
		call(pDeleteObject, w.bgBrush)
		delete(app.wins, hwnd)
		if app.active == w {
			app.active = nil
		}
		if len(app.wins) == 0 {
			call(pPostQuitMessage, 0)
		}
		return 0
	}
	return call(pDefWindowProcW, hwnd, uintptr(msg), wp, lp)
}

func (w *pageWin) dropFiles(hdrop uintptr) {
	n := int(call(pDragQueryFileW, hdrop, 0xFFFFFFFF, 0, 0))
	var paths []string
	for i := 0; i < n; i++ {
		l := call(pDragQueryFileW, hdrop, uintptr(i), 0, 0)
		buf := make([]uint16, l+1)
		call(pDragQueryFileW, hdrop, uintptr(i), uintptr(unsafe.Pointer(&buf[0])), l+1)
		paths = append(paths, syscall.UTF16ToString(buf))
	}
	call(pDragFinish, hdrop)
	for i, p := range paths {
		if fi, err := os.Stat(p); err != nil || fi.IsDir() {
			continue
		}
		if other := app.findOpen(p); other != nil {
			other.focus()
			continue
		}
		if i == 0 {
			w.open(p)
		} else {
			app.openWindow(p, w)
		}
	}
}

func (w *pageWin) focus() {
	if call(pIsIconic, w.hwnd) != 0 {
		call(pShowWindow, w.hwnd, SW_RESTORE)
	}
	call(pSetForegroundWindow, w.hwnd)
}
