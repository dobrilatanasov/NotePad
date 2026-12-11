package main

import (
	"strings"
	"unsafe"
)

// Row parts the mouse can be over.
const (
	partRow = iota
	partPin
	partDelete
)

func (w *pageWin) showIndex(on bool) {
	if on == w.indexOpen {
		if on {
			call(pSetFocus, w.filter)
		}
		return
	}
	w.indexOpen = on
	if on {
		w.save()
		setText(w.filter, "")
		w.loadEntries()
		w.sel = 0
		for i, idx := range w.shown { // start on the page that is open
			if samePath(w.entries[idx].path, w.path) {
				w.sel = i
			}
		}
		w.scroll = 0
		w.ensureVisible()
		call(pShowWindow, w.body, SW_HIDE)
		call(pShowWindow, w.filter, SW_SHOW)
		call(pShowWindow, w.list, SW_SHOW)
		call(pSetFocus, w.filter)
	} else {
		call(pShowWindow, w.filter, SW_HIDE)
		call(pShowWindow, w.list, SW_HIDE)
		call(pShowWindow, w.body, SW_SHOW)
		call(pSetFocus, w.body)
	}
	w.lastFocus = 0
	call(pInvalidateRect, w.hwnd, 0, 0)
}

func (w *pageWin) loadEntries() {
	var selPath string
	if w.sel >= 0 && w.sel < len(w.shown) {
		selPath = w.entries[w.shown[w.sel]].path
	}
	w.entries = listPages()
	w.applyFilterKeep(selPath)
}

func (w *pageWin) applyFilter() { w.applyFilterKeep(""); w.sel = 0; w.scroll = 0; w.updateListScroll() }

func (w *pageWin) applyFilterKeep(selPath string) {
	q := strings.ToLower(strings.TrimSpace(getText(w.filter)))
	w.shown = w.shown[:0]
	for i, e := range w.entries {
		if q == "" || strings.Contains(strings.ToLower(e.title), q) {
			w.shown = append(w.shown, i)
		}
	}
	if selPath != "" {
		for i, idx := range w.shown {
			if samePath(w.entries[idx].path, selPath) {
				w.sel = i
			}
		}
	}
	if w.sel >= len(w.shown) {
		w.sel = len(w.shown) - 1
	}
	if w.sel < 0 {
		w.sel = 0
	}
	w.updateListScroll()
	invalidate(w.list)
}

func (w *pageWin) rowH() int32 { return w.s(36) }

// gap drawn between pinned pages and the rest
func (w *pageWin) pinGap(i int) int32 {
	if i > 0 && len(w.shown) > i {
		prev, cur := w.entries[w.shown[i-1]], w.entries[w.shown[i]]
		if prev.pinned && !cur.pinned {
			return w.s(10)
		}
	}
	return 0
}

func (w *pageWin) rowTop(i int) int32 {
	y := int32(0)
	for k := 0; k < i; k++ {
		y += w.rowH()
	}
	for k := 1; k <= i && k < len(w.shown); k++ {
		y += w.pinGap(k)
	}
	return y - w.scroll
}

func (w *pageWin) contentH() int32 {
	if len(w.shown) == 0 {
		return 0
	}
	return w.rowTop(len(w.shown)-1) + w.scroll + w.rowH()
}

func (w *pageWin) updateListScroll() {
	rc := clientRect(w.list)
	maxScroll := max32(w.contentH()-rc.Bottom, 0)
	if w.scroll > maxScroll {
		w.scroll = maxScroll
	}
	if w.scroll < 0 {
		w.scroll = 0
	}
	si := SCROLLINFO{FMask: SIF_ALL, NMin: 0, NMax: max32(w.contentH()-1, 0), NPage: uint32(rc.Bottom), NPos: w.scroll}
	si.CbSize = uint32(unsafe.Sizeof(si))
	call(pSetScrollInfo, w.list, SB_VERT, ptr(&si), 1)
}

func (w *pageWin) ensureVisible() {
	if w.sel < 0 || w.sel >= len(w.shown) {
		return
	}
	rc := clientRect(w.list)
	top := w.rowTop(w.sel)
	if top < 0 {
		w.scroll += top
	} else if top+w.rowH() > rc.Bottom {
		w.scroll += top + w.rowH() - rc.Bottom
	}
	w.updateListScroll()
	invalidate(w.list)
}

func (w *pageWin) moveSel(d int) {
	if len(w.shown) == 0 {
		return
	}
	w.sel += d
	if w.sel < 0 {
		w.sel = 0
	}
	if w.sel >= len(w.shown) {
		w.sel = len(w.shown) - 1
	}
	w.ensureVisible()
}

func (w *pageWin) openSelected(newWindow bool) {
	if w.sel < 0 || w.sel >= len(w.shown) {
		return
	}
	w.openEntry(w.entries[w.shown[w.sel]].path, newWindow)
}

func (w *pageWin) openEntry(path string, newWindow bool) {
	if samePath(path, w.path) && !newWindow {
		w.showIndex(false)
		return
	}
	if other := app.findOpen(path); other != nil && other != w {
		other.focus()
		return
	}
	if newWindow {
		app.openWindow(path, w)
		return
	}
	w.open(path)
}

// rowAt returns the row and the part of it under (x, y) in list coordinates.
func (w *pageWin) rowAt(x, y int32) (int, int) {
	for i := range w.shown {
		top := w.rowTop(i)
		if y >= top && y < top+w.rowH() {
			pin, del := w.rowIcons(top)
			switch {
			case inRect(pin, x, y):
				return i, partPin
			case inRect(del, x, y):
				return i, partDelete
			}
			return i, partRow
		}
	}
	return -1, partRow
}

func inRect(r RECT, x, y int32) bool {
	return x >= r.Left && x < r.Right && y >= r.Top && y < r.Bottom
}

func (w *pageWin) rowIcons(top int32) (pin, del RECT) {
	rc := clientRect(w.list)
	sz := w.s(28)
	y := top + (w.rowH()-sz)/2
	del = RECT{rc.Right - w.s(14) - sz, y, rc.Right - w.s(14), y + sz}
	pin = RECT{del.Left - w.s(2) - sz, y, del.Left - w.s(2), y + sz}
	return
}

func (w *pageWin) paintList() {
	var ps PAINTSTRUCT
	hdc := call(pBeginPaint, w.list, ptr(&ps))
	rc := clientRect(w.list)
	t := w.th()
	mem := call(pCreateCompatibleDC, hdc)
	bmp := call(pCreateCompatibleBitmap, hdc, uintptr(rc.Right), uintptr(rc.Bottom))
	oldBmp := call(pSelectObject, mem, bmp)
	fillRect(mem, rc, t.bg)
	call(pSetBkMode, mem, TRANSPARENT)
	oldFont := call(pSelectObject, mem, w.fonts.list)

	if len(w.shown) == 0 {
		msg := "No pages yet. Press Ctrl+N to start one."
		if len(w.entries) > 0 {
			msg = "No pages match."
		}
		call(pSetTextColor, mem, uintptr(t.mut))
		drawText(mem, msg, RECT{w.s(22), w.s(14), rc.Right - w.s(22), w.s(40)}, DT_LEFT|DT_SINGLELINE|DT_NOPREFIX)
	}

	for i, idx := range w.shown {
		top := w.rowTop(i)
		if top+w.rowH() < 0 || top > rc.Bottom {
			continue
		}
		e := w.entries[idx]
		if g := w.pinGap(i); g > 0 {
			y := top - g/2 - 1
			fillRect(mem, RECT{w.s(22), y, rc.Right - w.s(22), y + 1}, t.line)
		}
		row := RECT{0, top, rc.Right, top + w.rowH()}
		hot := i == w.rowHover
		if i == w.sel || hot {
			fillRect(mem, row, t.hi)
		}

		x := w.s(22)
		if e.pinned {
			call(pSelectObject, mem, w.fonts.iconSmall)
			call(pSetTextColor, mem, uintptr(t.mut))
			drawText(mem, string(rune(0xE718)), RECT{x, top, x + w.s(16), top + w.rowH()}, DT_LEFT|DT_VCENTER|DT_SINGLELINE)
			x += w.s(22)
		}

		right := rc.Right - w.s(22)
		if hot || i == w.sel {
			pin, del := w.rowIcons(top)
			right = pin.Left - w.s(8)
			call(pSelectObject, mem, w.fonts.iconSmall)
			for _, ic := range []struct {
				r    RECT
				g    rune
				part int
			}{{pin, pinGlyph(e.pinned), partPin}, {del, 0xE74D, partDelete}} {
				col := t.mut
				if hot && w.partHover == ic.part {
					roundRect(mem, ic.r, w.s(6), t.bg)
					col = t.fg
				}
				call(pSetTextColor, mem, uintptr(col))
				drawText(mem, string(ic.g), ic.r, DT_CENTER|DT_VCENTER|DT_SINGLELINE)
			}
		}

		call(pSelectObject, mem, w.fonts.listDate)
		call(pSetTextColor, mem, uintptr(t.mut))
		date := longDate(e.date)
		dw := textWidth(mem, date)
		drawText(mem, date, RECT{right - dw, top, right, top + w.rowH()}, DT_RIGHT|DT_VCENTER|DT_SINGLELINE|DT_NOPREFIX)

		call(pSelectObject, mem, w.fonts.list)
		call(pSetTextColor, mem, uintptr(t.fg))
		drawText(mem, e.title, RECT{x, top, right - dw - w.s(16), top + w.rowH()}, DT_LEFT|DT_VCENTER|DT_SINGLELINE|DT_NOPREFIX|DT_END_ELLIPSIS)
		if samePath(e.path, w.path) {
			fillRect(mem, RECT{0, top + w.s(9), w.s(3), top + w.rowH() - w.s(9)}, t.mut)
		}
	}

	call(pBitBlt, hdc, 0, 0, uintptr(rc.Right), uintptr(rc.Bottom), mem, 0, 0, 0x00CC0020)
	call(pSelectObject, mem, oldFont)
	call(pSelectObject, mem, oldBmp)
	call(pDeleteObject, bmp)
	call(pDeleteDC, mem)
	call(pEndPaint, w.list, ptr(&ps))
}

func pinGlyph(pinned bool) rune {
	if pinned {
		return 0xE77A // unpin
	}
	return 0xE718 // pin
}

func (w *pageWin) togglePin(i int) {
	e := w.entries[w.shown[i]]
	setPinned(e.path, !e.pinned)
	if e.pinned {
		w.flash("unpinned")
	} else {
		w.flash("pinned")
	}
	w.sel = i
	app.refreshIndexes()
}

func (w *pageWin) deleteEntry(i int) {
	e := w.entries[w.shown[i]]
	// a window showing this page saves first, then starts a blank page
	if other := app.findOpen(e.path); other != nil {
		other.save()
	}
	if !recycle(e.path) {
		w.flash("couldn't delete")
		return
	}
	if e.pinned {
		setPinned(e.path, false)
	}
	for _, o := range app.wins {
		if samePath(o.path, e.path) {
			o.dirty = false
			o.path = ""
			if o != w {
				o.newPage()
			} else { // keep this window's index open
				o.resetPage()
			}
		}
	}
	w.flash("moved to Recycle Bin")
	app.refreshIndexes()
}

func listProc(hwnd uintptr, msg uint32, wp, lp uintptr) uintptr {
	var w *pageWin
	for _, o := range app.wins {
		if o.list == hwnd {
			w = o
			break
		}
	}
	if w == nil {
		return call(pDefWindowProcW, hwnd, uintptr(msg), wp, lp)
	}
	switch msg {
	case WM_ERASEBKGND:
		return 1
	case WM_PAINT:
		w.paintList()
		return 0
	case WM_SIZE:
		w.updateListScroll()
		return 0
	case WM_MOUSEMOVE:
		i, part := w.rowAt(int32(loword(lp)), int32(hiword(lp)))
		if i != w.rowHover || part != w.partHover {
			w.rowHover, w.partHover = i, part
			invalidate(hwnd)
			tme := TRACKMOUSEEVENT{DwFlags: TME_LEAVE, HwndTrack: hwnd}
			tme.CbSize = uint32(unsafe.Sizeof(tme))
			call(pTrackMouseEvent, ptr(&tme))
		}
		return 0
	case WM_MOUSELEAVE:
		w.rowHover = -1
		invalidate(hwnd)
		return 0
	case WM_SETCURSOR:
		if w.rowHover >= 0 {
			call(pSetCursor, app.handCursor)
			return 1
		}
	case WM_LBUTTONDOWN:
		call(pSetFocus, w.filter)
		return 0
	case WM_LBUTTONUP, WM_MBUTTONUP:
		i, part := w.rowAt(int32(loword(lp)), int32(hiword(lp)))
		if i < 0 {
			return 0
		}
		switch {
		case msg == WM_MBUTTONUP:
			w.openEntry(w.entries[w.shown[i]].path, true)
		case part == partPin:
			w.togglePin(i)
		case part == partDelete:
			w.deleteEntry(i)
		default:
			w.sel = i
			w.openEntry(w.entries[w.shown[i]].path, keyDown(VK_SHIFT))
		}
		return 0
	case WM_MOUSEWHEEL:
		w.scroll -= int32(hiword(wp)) * w.rowH() * 3 / 120
		w.updateListScroll()
		invalidate(hwnd)
		return 0
	case WM_VSCROLL:
		rc := clientRect(hwnd)
		switch loword(wp) {
		case SB_LINEUP:
			w.scroll -= w.rowH()
		case SB_LINEDOWN:
			w.scroll += w.rowH()
		case SB_PAGEUP:
			w.scroll -= rc.Bottom
		case SB_PAGEDOWN:
			w.scroll += rc.Bottom
		case SB_THUMBTRACK:
			si := SCROLLINFO{FMask: SIF_TRACKPOS}
			si.CbSize = uint32(unsafe.Sizeof(si))
			call(pGetScrollInfo, hwnd, SB_VERT, ptr(&si))
			w.scroll = si.NTrackPos
		case SB_TOP:
			w.scroll = 0
		case SB_BOTTOM:
			w.scroll = w.contentH()
		}
		w.updateListScroll()
		invalidate(hwnd)
		return 0
	}
	return call(pDefWindowProcW, hwnd, uintptr(msg), wp, lp)
}
