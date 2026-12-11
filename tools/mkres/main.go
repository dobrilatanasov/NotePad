// mkres draws the app icon and writes rsrc_windows_amd64.syso, a COFF
// object with the icon and the application manifest. The Go linker picks
// up .syso files automatically. Run from the project root:
//
//	go run ./tools/mkres
package main

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"image/png"
	"log"
	"math"
	"os"
	"sort"
)

func main() {
	big := drawIcon(1024)
	var icons [][]byte
	sizes := []int{256, 64, 48, 32, 24, 16}
	for _, s := range sizes {
		var b bytes.Buffer
		png.Encode(&b, shrink(big, s))
		icons = append(icons, b.Bytes())
	}

	// .ico file, handy for previews
	var ico bytes.Buffer
	le := binary.LittleEndian
	binary.Write(&ico, le, [3]uint16{0, 1, uint16(len(sizes))})
	off := 6 + 16*len(sizes)
	for i, s := range sizes {
		d := byte(s)
		if s == 256 {
			d = 0
		}
		ico.Write([]byte{d, d, 0, 0})
		binary.Write(&ico, le, [2]uint16{1, 32})
		binary.Write(&ico, le, [2]uint32{uint32(len(icons[i])), uint32(off)})
		off += len(icons[i])
	}
	for _, b := range icons {
		ico.Write(b)
	}
	os.MkdirAll("build", 0o755)
	must(os.WriteFile("build/NotePad.ico", ico.Bytes(), 0o644))
	var prev bytes.Buffer
	png.Encode(&prev, shrink(big, 256))
	must(os.WriteFile("build/icon-preview.png", prev.Bytes(), 0o644))

	// resources: RT_ICON (3) ids 1..n, RT_GROUP_ICON (14) id 1, RT_MANIFEST (24) id 1
	var res []resource
	var grp bytes.Buffer
	binary.Write(&grp, le, [3]uint16{0, 1, uint16(len(sizes))})
	for i, s := range sizes {
		d := byte(s)
		if s == 256 {
			d = 0
		}
		grp.Write([]byte{d, d, 0, 0})
		binary.Write(&grp, le, [2]uint16{1, 32})
		binary.Write(&grp, le, uint32(len(icons[i])))
		binary.Write(&grp, le, uint16(i+1))
		res = append(res, resource{3, uint16(i + 1), icons[i]})
	}
	res = append(res, resource{14, 1, grp.Bytes()})
	res = append(res, resource{24, 1, []byte(manifest)})
	must(os.WriteFile("rsrc_windows_amd64.syso", coff(res), 0o644))
	log.Println("wrote rsrc_windows_amd64.syso and build/NotePad.ico")
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

// ---------- the icon: a dark page with beige lines and a green cursor ----------

func drawIcon(n int) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, n, n))
	f := float64(n) / 256
	bg := color.RGBA{0x1d, 0x1c, 0x1a, 255}
	beige := color.RGBA{0xd6, 0xcb, 0xb3, 255}
	green := color.RGBA{0x5d, 0xff, 0x8a, 255}
	for y := 0; y < n; y++ {
		for x := 0; x < n; x++ {
			px, py := (float64(x)+0.5)/f, (float64(y)+0.5)/f
			if !inRound(px, py, 12, 12, 244, 244, 52) {
				continue
			}
			c := bg
			switch {
			case inCapsule(px, py, 60, 84, 196, 18):
				c = beige
			case inCapsule(px, py, 60, 128, 166, 18):
				c = beige
			case inCapsule(px, py, 60, 172, 118, 18):
				c = beige
			case px >= 140 && px <= 160 && py >= 150 && py <= 194:
				c = green
			}
			img.SetRGBA(x, y, c)
		}
	}
	return img
}

func inRound(x, y, l, t, r, b, rad float64) bool {
	if x < l || x > r || y < t || y > b {
		return false
	}
	cx := math.Max(l+rad, math.Min(x, r-rad))
	cy := math.Max(t+rad, math.Min(y, b-rad))
	return (x-cx)*(x-cx)+(y-cy)*(y-cy) <= rad*rad
}

func inCapsule(x, y, x0, cy, x1, h float64) bool {
	r := h / 2
	cx := math.Max(x0+r, math.Min(x, x1-r))
	return (x-cx)*(x-cx)+(y-cy)*(y-cy) <= r*r
}

// shrink averages square blocks of premultiplied pixels (smooth edges).
func shrink(src *image.RGBA, size int) *image.NRGBA {
	n := src.Bounds().Dx()
	k := float64(n) / float64(size)
	out := image.NewNRGBA(image.Rect(0, 0, size, size))
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			var r, g, b, a, cnt float64
			for sy := int(float64(y) * k); sy < int(float64(y+1)*k); sy++ {
				for sx := int(float64(x) * k); sx < int(float64(x+1)*k); sx++ {
					p := src.RGBAAt(sx, sy)
					r += float64(p.R)
					g += float64(p.G)
					b += float64(p.B)
					a += float64(p.A)
					cnt++
				}
			}
			if a == 0 {
				continue
			}
			out.SetNRGBA(x, y, color.NRGBA{byte(r * 255 / a), byte(g * 255 / a), byte(b * 255 / a), byte(a / cnt)})
		}
	}
	return out
}

// ---------- COFF object with a .rsrc section ----------

type resource struct {
	typ, id uint16
	data    []byte
}

func coff(res []resource) []byte {
	sort.Slice(res, func(i, j int) bool {
		if res[i].typ != res[j].typ {
			return res[i].typ < res[j].typ
		}
		return res[i].id < res[j].id
	})
	var types []uint16
	byType := map[uint16][]int{}
	for i, r := range res {
		if len(byType[r.typ]) == 0 {
			types = append(types, r.typ)
		}
		byType[r.typ] = append(byType[r.typ], i)
	}

	// sizes of the directory tree
	off := 16 + 8*len(types)
	typeDir := map[uint16]int{}
	for _, t := range types {
		typeDir[t] = off
		off += 16 + 8*len(byType[t])
	}
	langDir := make([]int, len(res))
	for i := range res {
		langDir[i] = off
		off += 16 + 8
	}
	dataEntry := make([]int, len(res))
	for i := range res {
		dataEntry[i] = off
		off += 16
	}
	dataOff := make([]int, len(res))
	for i, r := range res {
		off = (off + 7) &^ 7
		dataOff[i] = off
		off += len(r.data)
	}
	sec := make([]byte, (off+7)&^7)
	le := binary.LittleEndian
	dir := func(at, ids int) { le.PutUint16(sec[at+14:], uint16(ids)) }

	dir(0, len(types))
	for k, t := range types {
		e := 16 + 8*k
		le.PutUint32(sec[e:], uint32(t))
		le.PutUint32(sec[e+4:], uint32(typeDir[t])|0x80000000)
		dir(typeDir[t], len(byType[t]))
		for j, i := range byType[t] {
			e := typeDir[t] + 16 + 8*j
			le.PutUint32(sec[e:], uint32(res[i].id))
			le.PutUint32(sec[e+4:], uint32(langDir[i])|0x80000000)
		}
	}
	var relocs []int
	for i, r := range res {
		dir(langDir[i], 1)
		le.PutUint32(sec[langDir[i]+16:], 0x0409)
		le.PutUint32(sec[langDir[i]+20:], uint32(dataEntry[i]))
		le.PutUint32(sec[dataEntry[i]:], uint32(dataOff[i])) // RVA, fixed up by the linker
		le.PutUint32(sec[dataEntry[i]+4:], uint32(len(r.data)))
		relocs = append(relocs, dataEntry[i])
		copy(sec[dataOff[i]:], r.data)
	}

	var out bytes.Buffer
	relOff := 20 + 40 + len(sec)
	symOff := relOff + 10*len(relocs)
	binary.Write(&out, le, struct {
		Machine                  uint16
		Sections                 uint16
		Time, SymPtr, Syms       uint32
		OptSize, Characteristics uint16
	}{0x8664, 1, 0, uint32(symOff), 1, 0, 0})
	binary.Write(&out, le, struct {
		Name                          [8]byte
		VSize, VAddr, RawSize, RawPtr uint32
		RelPtr, LinePtr               uint32
		NRel, NLine                   uint16
		Characteristics               uint32
	}{[8]byte{'.', 'r', 's', 'r', 'c'}, 0, 0, uint32(len(sec)), 60, uint32(relOff), 0, uint16(len(relocs)), 0, 0x40000040})
	out.Write(sec)
	for _, r := range relocs {
		binary.Write(&out, le, struct {
			Addr, Sym uint32
			Type      uint16
		}{uint32(r), 0, 3}) // IMAGE_REL_AMD64_ADDR32NB
	}
	binary.Write(&out, le, struct {
		Name    [8]byte
		Value   uint32
		Section int16
		Type    uint16
		Class   uint8
		Aux     uint8
	}{[8]byte{'.', 'r', 's', 'r', 'c'}, 0, 1, 0, 3, 0})
	binary.Write(&out, le, uint32(4)) // empty string table
	return out.Bytes()
}

const manifest = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<assembly xmlns="urn:schemas-microsoft-com:asm.v1" manifestVersion="1.0">
  <assemblyIdentity type="win32" name="NotePad" version="1.0.0.0" processorArchitecture="amd64"/>
  <description>NotePad</description>
  <dependency>
    <dependentAssembly>
      <assemblyIdentity type="win32" name="Microsoft.Windows.Common-Controls" version="6.0.0.0" processorArchitecture="*" publicKeyToken="6595b64144ccf1df" language="*"/>
    </dependentAssembly>
  </dependency>
  <application xmlns="urn:schemas-microsoft-com:asm.v3">
    <windowsSettings>
      <dpiAware xmlns="http://schemas.microsoft.com/SMI/2005/WindowsSettings">true/pm</dpiAware>
      <dpiAwareness xmlns="http://schemas.microsoft.com/SMI/2016/WindowsSettings">PerMonitorV2</dpiAwareness>
    </windowsSettings>
  </application>
  <compatibility xmlns="urn:schemas-microsoft-com:compatibility.v1">
    <application>
      <supportedOS Id="{8e0f7a12-bfb3-4fe8-b9a5-48fd50a15a9a}"/>
    </application>
  </compatibility>
  <trustInfo xmlns="urn:schemas-microsoft-com:asm.v3">
    <security>
      <requestedPrivileges>
        <requestedExecutionLevel level="asInvoker" uiAccess="false"/>
      </requestedPrivileges>
    </security>
  </trustInfo>
</assembly>
`
