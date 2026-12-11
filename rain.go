package main

import (
	"math/rand"
	"unsafe"
)

// A one-second burst of falling code, shown when switching to the Matrix theme.

const rainFrames = 34 // about 1.1 s at 33 ms

type rainState struct {
	hwnd   uintptr
	owner  *pageWin
	cols   int
	rows   int
	cw, ch int32
	head   []float64
	speed  []float64
	grid   [][]rune
	frame  int
}

var rainChars = []rune("0123456789ABCDEFXZ<>/\\|=+*:.$#%&")

func (w *pageWin) startRain() {
	if w.rain != nil {
		return
	}
	rc := clientRect(w.hwnd)
	r := &rainState{owner: w, cw: w.s(14), ch: w.s(18)}
	r.cols = int(rc.Right/r.cw) + 1
	r.rows = int(rc.Bottom/r.ch) + 2
	r.head = make([]float64, r.cols)
	r.speed = make([]float64, r.cols)
	r.grid = make([][]rune, r.cols)
	for c := 0; c < r.cols; c++ {
		r.head[c] = -rand.Float64() * float64(r.rows) * 0.6
		r.speed[c] = 0.8 + rand.Float64()*1.4
		r.grid[c] = make([]rune, r.rows)
		for k := range r.grid[c] {
			r.grid[c][k] = rainChars[rand.Intn(len(rainChars))]
		}
	}
	w.rain = r
	r.hwnd = call(pCreateWindowExW, 0, uintptr(unsafe.Pointer(u16(classRain))), 0,
		WS_CHILD|WS_VISIBLE, 0, 0, uintptr(rc.Right), uintptr(rc.Bottom), w.hwnd, 0, app.hinst, 0)
	call(pSetWindowPos, r.hwnd, 0, 0, 0, 0, 0, SWP_NOMOVE|SWP_NOSIZE|SWP_NOACTIVATE) // HWND_TOP
	call(pSetTimer, r.hwnd, timerRain, 33, 0)
}

func rainProc(hwnd uintptr, msg uint32, wp, lp uintptr) uintptr {
	var r *rainState
	for _, w := range app.wins {
		if w.rain != nil && w.rain.hwnd == hwnd {
			r = w.rain
		}
	}
	switch msg {
	case WM_ERASEBKGND:
		return 1
	case WM_TIMER:
		if r == nil {
			call(pDestroyWindow, hwnd)
			return 0
		}
		r.frame++
		for c := range r.head {
			r.head[c] += r.speed[c]
			if rand.Intn(6) == 0 {
				k := rand.Intn(r.rows)
				r.grid[c][k] = rainChars[rand.Intn(len(rainChars))]
			}
		}
		if r.frame >= rainFrames {
			call(pKillTimer, hwnd, timerRain)
			r.owner.rain = nil
			call(pDestroyWindow, hwnd)
			return 0
		}
		invalidate(hwnd)
		return 0
	case WM_PAINT:
		var ps PAINTSTRUCT
		hdc := call(pBeginPaint, hwnd, ptr(&ps))
		if r != nil {
			r.paint(hdc)
		}
		call(pEndPaint, hwnd, ptr(&ps))
		return 0
	}
	return call(pDefWindowProcW, hwnd, uintptr(msg), wp, lp)
}

func (r *rainState) paint(hdc uintptr) {
	rc := clientRect(r.hwnd)
	mem := call(pCreateCompatibleDC, hdc)
	bmp := call(pCreateCompatibleBitmap, hdc, uintptr(rc.Right), uintptr(rc.Bottom))
	ob := call(pSelectObject, mem, bmp)
	fillRect(mem, rc, hex(0x050a06))
	call(pSetBkMode, mem, TRANSPARENT)
	of := call(pSelectObject, mem, r.owner.fonts.rain)

	// fade the whole picture out over the last frames
	fade := 1.0
	if left := rainFrames - r.frame; left < 8 {
		fade = float64(left) / 8
	}
	const trail = 14
	for c := 0; c < r.cols; c++ {
		h := int(r.head[c])
		for k := 0; k <= trail; k++ {
			row := h - k
			if row < 0 || row >= r.rows {
				continue
			}
			var col uint32
			if k == 0 {
				col = mix(0x050a06, 0xc8ffd8, fade)
			} else {
				col = mix(0x050a06, 0x5dff8a, fade*(1-float64(k)/trail))
			}
			call(pSetTextColor, mem, uintptr(col))
			x, y := int32(c)*r.cw, int32(row)*r.ch
			drawText(mem, string(r.grid[c][row]), RECT{x, y, x + r.cw, y + r.ch}, DT_CENTER|DT_SINGLELINE|DT_NOPREFIX)
		}
	}
	call(pBitBlt, hdc, 0, 0, uintptr(rc.Right), uintptr(rc.Bottom), mem, 0, 0, 0x00CC0020)
	call(pSelectObject, mem, of)
	call(pSelectObject, mem, ob)
	call(pDeleteObject, bmp)
	call(pDeleteDC, mem)
}

// mix blends two 0xRRGGBB colours and returns a COLORREF.
func mix(a, b uint32, t float64) uint32 {
	ch := func(s uint) byte {
		x, y := float64((a>>s)&0xff), float64((b>>s)&0xff)
		return byte(x + (y-x)*t)
	}
	return rgb(ch(16), ch(8), ch(0))
}
