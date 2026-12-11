package main

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

const version = "1.0"

const (
	classMain = "NotePadWindow"
	classList = "NotePadList"
	classRain = "NotePadRain"
)

var classIPC = "NotePadIPC_1"

type appState struct {
	hinst      uintptr
	handCursor uintptr
	wins       map[uintptr]*pageWin
	active     *pageWin
	set        settings
	ipc        uintptr

	warnedBlocked bool // the "folder is blocked" message was shown
}

var app appState

func init() { runtime.LockOSThread() } // all windows live on one thread

func main() {
	args := os.Args[1:]
	if len(args) > 0 {
		switch strings.ToLower(strings.TrimLeft(args[0], "-/")) {
		case "install":
			install(true)
			return
		case "uninstall":
			uninstall()
			return
		}
	}
	var paths []string
	for _, a := range args {
		if p, err := filepath.Abs(a); err == nil {
			paths = append(paths, p)
		}
	}

	// Already running? Hand the files to that copy and leave.
	// A test copy with its own notebook folder never joins the real one.
	if os.Getenv("NOTEPAD_HOME") != "" {
		classIPC += "_test"
	}
	if h := call(pFindWindowExW, HWND_MESSAGE, 0, uintptr(unsafe.Pointer(u16(classIPC))), 0); h != 0 {
		forward(h, paths)
		return
	}
	if offerInstall(args) {
		return
	}

	call(pSetProcessDpiAwarenessContext, ^uintptr(3)) // per-monitor v2 (also set in the manifest)
	if err := msftedit.Load(); err != nil {
		messageBox(0, "This version of Windows has no rich edit control (msftedit.dll).", "NotePad", MB_OK|MB_ICONWARNING)
		return
	}
	icc := [2]uint32{8, 0x4 | 0x1} // ICC_BAR_CLASSES (tooltips)
	call(pInitCommonControlsEx, uintptr(unsafe.Pointer(&icc)))

	app.hinst = call(pGetModuleHandleW, 0)
	app.wins = map[uintptr]*pageWin{}
	app.handCursor = call(pLoadCursorW, 0, IDC_HAND)
	_, noSettings := os.Stat(settingsPath())
	app.set = loadSettings()
	loadFonts()
	notebookErr := ensureNotebook()
	registerClasses()
	app.ipc = call(pCreateWindowExW, 0, uintptr(unsafe.Pointer(u16(classIPC))), 0, 0, 0, 0, 0, 0, HWND_MESSAGE, 0, app.hinst, 0)

	switch {
	case len(paths) > 0:
		for _, p := range paths {
			app.openWindow(p, app.active)
		}
	case noSettings != nil && notebookErr == nil && len(listPages()) == 0:
		// very first start: leave a short welcome page in the notebook
		p := filepath.Join(notebookDir(), time.Now().Format("2006-01-02")+" Welcome.txt")
		writeText(p, toCRLF(welcomeText), encUTF8, "\r\n")
		app.openWindow(p, nil)
	default:
		last := app.set.Last
		if _, err := os.Stat(last); last == "" || err != nil {
			last = ""
		}
		app.openWindow(last, nil)
	}
	if len(app.wins) == 0 {
		app.openWindow("", nil)
	}
	if notebookErr != nil {
		app.warnedBlocked = true
		blockedWarning(app.active.hwnd, notebookErr)
	}
	loop()
}

// blockedWarning explains why pages can't be saved in the notebook folder.
// The usual cause is Windows Security's Controlled folder access, which
// only the user can change, so NotePad says how instead of failing quietly.
func blockedWarning(owner uintptr, err error) {
	exe, _ := os.Executable()
	messageBox(owner, "NotePad can't save pages in "+notebookDir()+".\n("+err.Error()+")\n\n"+
		"Windows Security's Controlled folder access is probably blocking it. To allow NotePad:\n\n"+
		"Windows Security → Virus & threat protection → Manage ransomware protection → "+
		"Allow an app through Controlled folder access → Add an allowed app → Browse all apps, and choose:\n\n"+
		exe+"\n\nUntil then, pages you write here are not saved. Keep the window open, "+
		"or copy the text with Ctrl+Shift+C.",
		"NotePad", MB_OK|MB_ICONWARNING)
}

func loop() {
	var m MSG
	for call(pGetMessageW, ptr(&m), 0, 0, 0) != 0 {
		root := call(pGetAncestor, m.Hwnd, GA_ROOT)
		if w := app.wins[root]; w != nil {
			if w.handleKey(&m) {
				continue
			}
			// the wheel goes to the focused filter box; scroll the list instead
			if m.Message == WM_MOUSEWHEEL && w.indexOpen && m.Hwnd == w.filter {
				m.Hwnd = w.list
			}
		}
		call(pTranslateMessage, ptr(&m))
		call(pDispatchMessageW, ptr(&m))
	}
}

func registerClasses() {
	icon := call(pLoadImageW, app.hinst, 1, IMAGE_ICON, 0, 0, LR_DEFAULTSIZE)
	small := call(pLoadImageW, app.hinst, 1, IMAGE_ICON, 16, 16, 0)
	arrow := call(pLoadCursorW, 0, IDC_ARROW)
	reg := func(name string, proc func(uintptr, uint32, uintptr, uintptr) uintptr, withIcon bool) {
		wc := WNDCLASSEXW{
			LpfnWndProc: syscall.NewCallback(func(h, m, w, l uintptr) uintptr {
				return proc(h, uint32(m), w, l)
			}),
			HInstance:     app.hinst,
			HCursor:       arrow,
			LpszClassName: u16(name),
		}
		if withIcon {
			wc.HIcon, wc.HIconSm = icon, small
		}
		wc.CbSize = uint32(unsafe.Sizeof(wc))
		call(pRegisterClassExW, ptr(&wc))
	}
	reg(classMain, mainProc, true)
	reg(classList, listProc, false)
	reg(classRain, rainProc, false)
	reg(classIPC, ipcProc, false)
}

// ---------- windows ----------

func (a *appState) findOpen(path string) *pageWin {
	for _, w := range a.wins {
		if samePath(w.path, path) {
			return w
		}
	}
	return nil
}

func (a *appState) openWindow(path string, from *pageWin) *pageWin {
	if path != "" {
		if o := a.findOpen(path); o != nil {
			o.focus()
			return o
		}
	}
	useDefault := int32(-0x80000000)
	x, y, wd, ht := useDefault, useDefault, int32(app.set.W), int32(app.set.H)
	firstRun := app.set.X == -1 && from == nil
	if from != nil {
		var r RECT
		call(pGetWindowRect, from.hwnd, ptr(&r))
		x, y, wd, ht = r.Left+32, r.Top+32, r.Right-r.Left, r.Bottom-r.Top
	} else if app.set.X != -1 {
		x, y = int32(app.set.X), int32(app.set.Y)
		if len(app.wins) > 0 {
			x, y = x+32*int32(len(app.wins)), y+32*int32(len(app.wins))
		}
	}
	w := newWindow(x, y, wd, ht)
	if w == nil {
		return nil
	}
	if firstRun { // default size is in 96-dpi pixels
		call(pSetWindowPos, w.hwnd, 0, 0, 0, uintptr(w.s(760)), uintptr(w.s(560)), SWP_NOMOVE|SWP_NOZORDER|SWP_NOACTIVATE)
	}
	if path == "" || !w.open(path) {
		w.resetPage()
	}
	call(pShowWindow, w.hwnd, SW_SHOW)
	call(pSetForegroundWindow, w.hwnd)
	if path == "" {
		call(pSetFocus, w.title)
	}
	app.active = w
	return w
}

func (a *appState) cycleTheme(from *pageWin) {
	app.set.Theme = (app.set.Theme + 1) % len(themes)
	app.set.save()
	for _, w := range app.wins {
		w.applyTheme()
	}
	if themes[app.set.Theme].name == "matrix" && from != nil {
		from.startRain()
	}
}

func (a *appState) refreshIndexes() {
	for _, w := range app.wins {
		call(pPostMessageW, w.hwnd, msgRefreshIndex, 0, 0)
	}
}

// ---------- one running copy ----------

func forward(h uintptr, paths []string) {
	call(pAllowSetForegroundWindow, ASFW_ANY)
	data, _ := syscall.UTF16FromString(strings.Join(paths, "\n"))
	cds := COPYDATASTRUCT{DwData: 1, CbData: uint32(len(data) * 2), LpData: uintptr(unsafe.Pointer(&data[0]))}
	sendMsg(h, WM_COPYDATA, 0, ptr(&cds))
}

func ipcProc(hwnd uintptr, msg uint32, wp, lp uintptr) uintptr {
	if msg == WM_COPYDATA {
		cds := (*COPYDATASTRUCT)(unsafe.Pointer(lp))
		if cds.DwData != 1 {
			return 0
		}
		u := unsafe.Slice((*uint16)(unsafe.Pointer(cds.LpData)), cds.CbData/2)
		s := syscall.UTF16ToString(u)
		if s == "" {
			app.openWindow("", app.active)
		}
		for _, p := range strings.Split(s, "\n") {
			if p != "" {
				app.openWindow(p, app.active)
			}
		}
		return 1
	}
	return call(pDefWindowProcW, hwnd, uintptr(msg), wp, lp)
}
