package main

import (
	"embed"
	"strings"
	"unsafe"
)

//go:embed fonts
var fontFiles embed.FS

type theme struct {
	name    string
	bg      uint32 // page background
	fg      uint32 // text
	mut     uint32 // icons, dates, hints
	line    uint32 // dividers
	hi      uint32 // hover background
	caption uint32 // window title bar
	capText uint32
	dark    bool
	glyph   rune // icon of the theme button
}

var themes = []theme{
	{"light", hex(0xfbfaf7), hex(0x22211f), hex(0x9a968c), hex(0xe8e5dc), hex(0xefede6), hex(0xf3f1ea), hex(0x6f6b62), false, 0xE706},
	{"dark", hex(0x1d1c1a), hex(0xd6cbb3), hex(0x8a8170), hex(0x2f2d29), hex(0x2a2824), hex(0x161513), hex(0xa89f8c), true, 0xE708},
	{"matrix", hex(0x050a06), hex(0x5dff8a), hex(0x2f9a50), hex(0x0f2a17), hex(0x0b1f10), hex(0x020503), hex(0x3fbf66), true, 0xE756},
}

var (
	textFace  = "IBM Plex Mono"
	titleFace = "IBM Plex Mono Medium"
	iconFace  = "Segoe Fluent Icons"
)

// loadFonts registers the bundled fonts for this process only (nothing is
// installed into Windows) and picks fallbacks when something is missing.
func loadFonts() {
	entries, _ := fontFiles.ReadDir("fonts")
	for _, e := range entries {
		if !strings.HasSuffix(strings.ToLower(e.Name()), ".ttf") {
			continue
		}
		data, err := fontFiles.ReadFile("fonts/" + e.Name())
		if err != nil || len(data) == 0 {
			continue
		}
		var n uint32
		call(pAddFontMemResourceEx, uintptr(unsafe.Pointer(&data[0])), uintptr(len(data)), 0, uintptr(unsafe.Pointer(&n)))
		keep = append(keep, data) // the font memory must stay alive
	}
	textFace = firstFace("IBM Plex Mono", "Cascadia Mono", "Consolas")
	titleFace = firstFace("IBM Plex Mono Medium", textFace)
	iconFace = firstFace("Segoe Fluent Icons", "Segoe MDL2 Assets")
}

var keep [][]byte

func firstFace(names ...string) string {
	for _, n := range names {
		f := createFont(14, 400, n)
		got := fontFace(f)
		call(pDeleteObject, f)
		if strings.EqualFold(got, n) {
			return n
		}
	}
	return names[len(names)-1]
}

// fonts used by one window at its current DPI
type fontSet struct {
	title, date, icon, iconSmall, list, listDate, filter, rain uintptr
}

func makeFonts(dpi int32) fontSet {
	s := func(px int32) int32 { return px * dpi / 96 }
	return fontSet{
		title:     createFont(s(18), 500, titleFace),
		date:      createFont(s(11), 400, textFace),
		icon:      createFont(s(16), 400, iconFace),
		iconSmall: createFont(s(13), 400, iconFace),
		list:      createFont(s(13), 400, textFace),
		listDate:  createFont(s(12), 400, textFace),
		filter:    createFont(s(13), 400, textFace),
		rain:      createFont(s(15), 400, textFace),
	}
}

func (f fontSet) free() {
	for _, h := range []uintptr{f.title, f.date, f.icon, f.iconSmall, f.list, f.listDate, f.filter, f.rain} {
		if h != 0 {
			call(pDeleteObject, h)
		}
	}
}
