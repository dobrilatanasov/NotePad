package main

// Thin bindings to the Windows API. Only the standard library is used,
// so the app builds without downloading anything.

import (
	"syscall"
	"unsafe"
)

var (
	user32   = syscall.NewLazyDLL("user32.dll")
	gdi32    = syscall.NewLazyDLL("gdi32.dll")
	kernel32 = syscall.NewLazyDLL("kernel32.dll")
	shell32  = syscall.NewLazyDLL("shell32.dll")
	dwmapi   = syscall.NewLazyDLL("dwmapi.dll")
	uxtheme  = syscall.NewLazyDLL("uxtheme.dll")
	ole32    = syscall.NewLazyDLL("ole32.dll")
	advapi32 = syscall.NewLazyDLL("advapi32.dll")
	comctl32 = syscall.NewLazyDLL("comctl32.dll")
	msftedit = syscall.NewLazyDLL("msftedit.dll")

	pRegisterClassExW              = user32.NewProc("RegisterClassExW")
	pCreateWindowExW               = user32.NewProc("CreateWindowExW")
	pDefWindowProcW                = user32.NewProc("DefWindowProcW")
	pGetMessageW                   = user32.NewProc("GetMessageW")
	pTranslateMessage              = user32.NewProc("TranslateMessage")
	pDispatchMessageW              = user32.NewProc("DispatchMessageW")
	pPostQuitMessage               = user32.NewProc("PostQuitMessage")
	pShowWindow                    = user32.NewProc("ShowWindow")
	pSetWindowPos                  = user32.NewProc("SetWindowPos")
	pMoveWindow                    = user32.NewProc("MoveWindow")
	pGetClientRect                 = user32.NewProc("GetClientRect")
	pGetWindowRect                 = user32.NewProc("GetWindowRect")
	pInvalidateRect                = user32.NewProc("InvalidateRect")
	pBeginPaint                    = user32.NewProc("BeginPaint")
	pEndPaint                      = user32.NewProc("EndPaint")
	pFillRect                      = user32.NewProc("FillRect")
	pDrawTextW                     = user32.NewProc("DrawTextW")
	pSendMessageW                  = user32.NewProc("SendMessageW")
	pPostMessageW                  = user32.NewProc("PostMessageW")
	pSetFocus                      = user32.NewProc("SetFocus")
	pGetFocus                      = user32.NewProc("GetFocus")
	pSetWindowTextW                = user32.NewProc("SetWindowTextW")
	pGetWindowTextW                = user32.NewProc("GetWindowTextW")
	pGetWindowTextLengthW          = user32.NewProc("GetWindowTextLengthW")
	pDestroyWindow                 = user32.NewProc("DestroyWindow")
	pLoadCursorW                   = user32.NewProc("LoadCursorW")
	pSetCursor                     = user32.NewProc("SetCursor")
	pSetTimer                      = user32.NewProc("SetTimer")
	pKillTimer                     = user32.NewProc("KillTimer")
	pGetKeyState                   = user32.NewProc("GetKeyState")
	pMessageBoxW                   = user32.NewProc("MessageBoxW")
	pFindWindowExW                 = user32.NewProc("FindWindowExW")
	pSetForegroundWindow           = user32.NewProc("SetForegroundWindow")
	pIsIconic                      = user32.NewProc("IsIconic")
	pAllowSetForegroundWindow      = user32.NewProc("AllowSetForegroundWindow")
	pGetDpiForWindow               = user32.NewProc("GetDpiForWindow")
	pSetProcessDpiAwarenessContext = user32.NewProc("SetProcessDpiAwarenessContext")
	pOpenClipboard                 = user32.NewProc("OpenClipboard")
	pEmptyClipboard                = user32.NewProc("EmptyClipboard")
	pSetClipboardData              = user32.NewProc("SetClipboardData")
	pCloseClipboard                = user32.NewProc("CloseClipboard")
	pTrackMouseEvent               = user32.NewProc("TrackMouseEvent")
	pGetAncestor                   = user32.NewProc("GetAncestor")
	pLoadImageW                    = user32.NewProc("LoadImageW")
	pSetScrollInfo                 = user32.NewProc("SetScrollInfo")
	pGetScrollInfo                 = user32.NewProc("GetScrollInfo")
	pScreenToClient                = user32.NewProc("ScreenToClient")
	pGetDC                         = user32.NewProc("GetDC")
	pReleaseDC                     = user32.NewProc("ReleaseDC")
	pIsWindowVisible               = user32.NewProc("IsWindowVisible")
	pSetWindowLongPtrW             = user32.NewProc("SetWindowLongPtrW")
	pCallWindowProcW               = user32.NewProc("CallWindowProcW")
	pGetSystemMetricsForDpi        = user32.NewProc("GetSystemMetricsForDpi")
	pEnableWindow                  = user32.NewProc("EnableWindow")

	pCreateFontW            = gdi32.NewProc("CreateFontW")
	pDeleteObject           = gdi32.NewProc("DeleteObject")
	pSelectObject           = gdi32.NewProc("SelectObject")
	pSetTextColor           = gdi32.NewProc("SetTextColor")
	pSetBkColor             = gdi32.NewProc("SetBkColor")
	pSetBkMode              = gdi32.NewProc("SetBkMode")
	pCreateSolidBrush       = gdi32.NewProc("CreateSolidBrush")
	pCreateCompatibleDC     = gdi32.NewProc("CreateCompatibleDC")
	pCreateCompatibleBitmap = gdi32.NewProc("CreateCompatibleBitmap")
	pBitBlt                 = gdi32.NewProc("BitBlt")
	pDeleteDC               = gdi32.NewProc("DeleteDC")
	pAddFontMemResourceEx   = gdi32.NewProc("AddFontMemResourceEx")
	pGetTextFaceW           = gdi32.NewProc("GetTextFaceW")
	pGetTextExtentPoint32W  = gdi32.NewProc("GetTextExtentPoint32W")
	pRoundRect              = gdi32.NewProc("RoundRect")
	pGetStockObject         = gdi32.NewProc("GetStockObject")
	pCreatePen              = gdi32.NewProc("CreatePen")

	pGetModuleHandleW    = kernel32.NewProc("GetModuleHandleW")
	pGlobalAlloc         = kernel32.NewProc("GlobalAlloc")
	pGlobalLock          = kernel32.NewProc("GlobalLock")
	pGlobalUnlock        = kernel32.NewProc("GlobalUnlock")
	pMultiByteToWideChar = kernel32.NewProc("MultiByteToWideChar")
	pWideCharToMultiByte = kernel32.NewProc("WideCharToMultiByte")

	pDragAcceptFiles      = shell32.NewProc("DragAcceptFiles")
	pDragQueryFileW       = shell32.NewProc("DragQueryFileW")
	pDragFinish           = shell32.NewProc("DragFinish")
	pSHFileOperationW     = shell32.NewProc("SHFileOperationW")
	pSHChangeNotify       = shell32.NewProc("SHChangeNotify")
	pSHGetKnownFolderPath = shell32.NewProc("SHGetKnownFolderPath")

	pDwmSetWindowAttribute = dwmapi.NewProc("DwmSetWindowAttribute")
	pSetWindowTheme        = uxtheme.NewProc("SetWindowTheme")

	pCoInitializeEx   = ole32.NewProc("CoInitializeEx")
	pCoCreateInstance = ole32.NewProc("CoCreateInstance")
	pCoTaskMemFree    = ole32.NewProc("CoTaskMemFree")

	pRegCreateKeyExW = advapi32.NewProc("RegCreateKeyExW")
	pRegSetValueExW  = advapi32.NewProc("RegSetValueExW")
	pRegDeleteTreeW  = advapi32.NewProc("RegDeleteTreeW")
	pRegCloseKey     = advapi32.NewProc("RegCloseKey")

	pInitCommonControlsEx = comctl32.NewProc("InitCommonControlsEx")
)

const (
	WM_CREATE         = 0x0001
	WM_DESTROY        = 0x0002
	WM_SIZE           = 0x0005
	WM_ACTIVATE       = 0x0006
	WM_SETFOCUS       = 0x0007
	WM_PAINT          = 0x000F
	WM_CLOSE          = 0x0010
	WM_ERASEBKGND     = 0x0014
	WM_SETCURSOR      = 0x0020
	WM_GETMINMAXINFO  = 0x0024
	WM_SETFONT        = 0x0030
	WM_COPYDATA       = 0x004A
	WM_KEYDOWN        = 0x0100
	WM_CHAR           = 0x0102
	WM_SYSKEYDOWN     = 0x0104
	WM_COMMAND        = 0x0111
	WM_TIMER          = 0x0113
	WM_VSCROLL        = 0x0115
	WM_CTLCOLOREDIT   = 0x0133
	WM_CTLCOLORSTATIC = 0x0138
	WM_MOUSEMOVE      = 0x0200
	WM_LBUTTONDOWN    = 0x0201
	WM_LBUTTONUP      = 0x0202
	WM_MBUTTONUP      = 0x0208
	WM_MOUSEWHEEL     = 0x020A
	WM_DROPFILES      = 0x0233
	WM_MOUSELEAVE     = 0x02A3
	WM_DPICHANGED     = 0x02E0
	WM_SETTEXT        = 0x000C
	WM_USER           = 0x0400
	WM_APP            = 0x8000

	WS_OVERLAPPEDWINDOW = 0x00CF0000
	WS_CHILD            = 0x40000000
	WS_VISIBLE          = 0x10000000
	WS_CLIPCHILDREN     = 0x02000000
	WS_CLIPSIBLINGS     = 0x04000000
	WS_VSCROLL          = 0x00200000
	WS_TABSTOP          = 0x00010000
	WS_POPUP            = 0x80000000
	WS_EX_ACCEPTFILES   = 0x00000010
	WS_EX_TOPMOST       = 0x00000008

	ES_LEFT        = 0x0000
	ES_RIGHT       = 0x0002
	ES_MULTILINE   = 0x0004
	ES_AUTOVSCROLL = 0x0040
	ES_AUTOHSCROLL = 0x0080
	ES_NOHIDESEL   = 0x0100
	ES_WANTRETURN  = 0x1000

	EN_CHANGE = 0x0300

	EM_SETSEL             = 0x00B1
	EM_SETRECT            = 0x00B3
	EM_SCROLLCARET        = 0x00B7
	EM_EMPTYUNDOBUFFER    = 0x00CD
	EM_SETREADONLY        = 0x00CF
	EM_SETMARGINS         = 0x00D3
	EM_EXLIMITTEXT        = WM_USER + 53
	EM_EXGETSEL           = WM_USER + 52
	EM_EXSETSEL           = WM_USER + 55
	EM_SETBKGNDCOLOR      = WM_USER + 67
	EM_SETCHARFORMAT      = WM_USER + 68
	EM_SETEVENTMASK       = WM_USER + 69
	EM_SETPARAFORMAT      = WM_USER + 71
	EM_SETOPTIONS         = WM_USER + 77
	EM_SETTEXTMODE        = WM_USER + 89
	EM_GETTEXTEX          = WM_USER + 94
	EM_GETTEXTLENGTHEX    = WM_USER + 95
	EM_SETLANGOPTIONS     = WM_USER + 120
	EM_GETLANGOPTIONS     = WM_USER + 121
	EM_GETZOOM            = WM_USER + 224
	EM_SETZOOM            = WM_USER + 225
	EM_SETCUEBANNER       = 0x1501
	ECOOP_AND             = 3
	ECO_AUTOWORDSELECTION = 0x1
	TM_PLAINTEXT          = 1
	TM_MULTILEVELUNDO     = 8
	TM_MULTICODEPAGE      = 32
	ENM_CHANGE            = 1
	SCF_DEFAULT           = 0
	SCF_ALL               = 4
	CFM_COLOR             = 0x40000000
	CFM_FACE              = 0x20000000
	CFM_SIZE              = 0x80000000
	CFM_CHARSET           = 0x08000000
	CFM_BOLD              = 0x1
	CFM_ITALIC            = 0x2
	CFM_UNDERLINE         = 0x4
	CFM_WEIGHT            = 0x00400000
	PFM_LINESPACING       = 0x100
	IMF_AUTOKEYBOARD      = 0x1
	IMF_AUTOFONT          = 0x2
	IMF_DUALFONT          = 0x80
	GT_USECRLF            = 1
	GTL_USECRLF           = 1
	GTL_PRECISE           = 2
	GTL_NUMCHARS          = 8

	SW_SHOW    = 5
	SW_HIDE    = 0
	SW_RESTORE = 9

	SWP_NOSIZE     = 0x0001
	SWP_NOMOVE     = 0x0002
	SWP_NOZORDER   = 0x0004
	SWP_NOACTIVATE = 0x0010

	DT_LEFT         = 0x0000
	DT_CENTER       = 0x0001
	DT_RIGHT        = 0x0002
	DT_VCENTER      = 0x0004
	DT_SINGLELINE   = 0x0020
	DT_NOPREFIX     = 0x0800
	DT_END_ELLIPSIS = 0x8000
	DT_CALCRECT     = 0x0400

	VK_BACK    = 0x08
	VK_TAB     = 0x09
	VK_RETURN  = 0x0D
	VK_SHIFT   = 0x10
	VK_CONTROL = 0x11
	VK_MENU    = 0x12
	VK_ESCAPE  = 0x1B
	VK_PRIOR   = 0x21
	VK_NEXT    = 0x22
	VK_END     = 0x23
	VK_HOME    = 0x24
	VK_LEFT    = 0x25
	VK_UP      = 0x26
	VK_RIGHT   = 0x27
	VK_DOWN    = 0x28
	VK_INSERT  = 0x2D
	VK_DELETE  = 0x2E

	MB_OK           = 0x0
	MB_YESNO        = 0x4
	MB_ICONINFO     = 0x40
	MB_ICONWARNING  = 0x30
	MB_ICONQUESTION = 0x20
	IDYES           = 6
	MB_DEFBUTTON2   = 0x100

	TRANSPARENT    = 1
	IDC_ARROW      = 32512
	IDC_HAND       = 32649
	IDC_IBEAM      = 32513
	CF_UNICODETEXT = 13
	GMEM_MOVEABLE  = 0x0002
	TME_LEAVE      = 0x2
	GA_ROOT        = 2
	HWND_MESSAGE   = ^uintptr(2) // (HWND)-3
	ASFW_ANY       = ^uintptr(0)
	IMAGE_ICON     = 1
	LR_DEFAULTSIZE = 0x40
	SB_VERT        = 1
	SIF_RANGE      = 0x1
	SIF_PAGE       = 0x2
	SIF_POS        = 0x4
	SIF_TRACKPOS   = 0x10
	SIF_ALL        = 0x17
	SB_LINEUP      = 0
	SB_LINEDOWN    = 1
	SB_PAGEUP      = 2
	SB_PAGEDOWN    = 3
	SB_THUMBTRACK  = 5
	SB_TOP         = 6
	SB_BOTTOM      = 7
	SM_CXVSCROLL   = 2
	NULL_PEN       = 8
	PS_SOLID       = 0
	GWLP_WNDPROC   = ^uintptr(3) // -4

	FO_DELETE          = 3
	FOF_SILENT         = 0x4
	FOF_NOCONFIRMATION = 0x10
	FOF_ALLOWUNDO      = 0x40
	FOF_NOERRORUI      = 0x400

	DWMWA_USE_IMMERSIVE_DARK_MODE = 20
	DWMWA_BORDER_COLOR            = 34
	DWMWA_CAPTION_COLOR           = 35
	DWMWA_TEXT_COLOR              = 36

	TTM_ADDTOOLW       = WM_USER + 50
	TTM_NEWTOOLRECTW   = WM_USER + 52
	TTM_SETMAXTIPWIDTH = WM_USER + 24
	TTF_SUBCLASS       = 0x10
	TTS_ALWAYSTIP      = 0x01
	TTS_NOPREFIX       = 0x02
)

type POINT struct{ X, Y int32 }
type RECT struct{ Left, Top, Right, Bottom int32 }

type WNDCLASSEXW struct {
	CbSize        uint32
	Style         uint32
	LpfnWndProc   uintptr
	CbClsExtra    int32
	CbWndExtra    int32
	HInstance     uintptr
	HIcon         uintptr
	HCursor       uintptr
	HbrBackground uintptr
	LpszMenuName  *uint16
	LpszClassName *uint16
	HIconSm       uintptr
}

type MSG struct {
	Hwnd     uintptr
	Message  uint32
	WParam   uintptr
	LParam   uintptr
	Time     uint32
	Pt       POINT
	LPrivate uint32
}

type PAINTSTRUCT struct {
	Hdc         uintptr
	FErase      int32
	RcPaint     RECT
	FRestore    int32
	FIncUpdate  int32
	RgbReserved [32]byte
}

type CHARFORMAT2W struct {
	CbSize          uint32
	DwMask          uint32
	DwEffects       uint32
	YHeight         int32
	YOffset         int32
	CrTextColor     uint32
	BCharSet        byte
	BPitchAndFamily byte
	SzFaceName      [32]uint16
	WWeight         uint16
	SSpacing        int16
	CrBackColor     uint32
	Lcid            uint32
	DwReserved      uint32
	SStyle          int16
	WKerning        uint16
	BUnderlineType  byte
	BAnimation      byte
	BRevAuthor      byte
	BUnderlineColor byte
}

type PARAFORMAT2 struct {
	CbSize           uint32
	DwMask           uint32
	WNumbering       uint16
	WEffects         uint16
	DxStartIndent    int32
	DxRightIndent    int32
	DxOffset         int32
	WAlignment       uint16
	CTabCount        int16
	RgxTabs          [32]int32
	DySpaceBefore    int32
	DySpaceAfter     int32
	DyLineSpacing    int32
	SStyle           int16
	BLineSpacingRule byte
	BOutlineLevel    byte
	WShadingWeight   uint16
	WShadingStyle    uint16
	WNumberingStart  uint16
	WNumberingStyle  uint16
	WNumberingTab    uint16
	WBorderSpace     uint16
	WBorderWidth     uint16
	WBorders         uint16
}

type GETTEXTEX struct {
	Cb            uint32
	Flags         uint32
	Codepage      uint32
	LpDefaultChar uintptr
	LpUsedDefChar uintptr
}

type GETTEXTLENGTHEX struct {
	Flags    uint32
	Codepage uint32
}

type CHARRANGE struct{ Min, Max int32 }

type TRACKMOUSEEVENT struct {
	CbSize      uint32
	DwFlags     uint32
	HwndTrack   uintptr
	DwHoverTime uint32
}

type SCROLLINFO struct {
	CbSize    uint32
	FMask     uint32
	NMin      int32
	NMax      int32
	NPage     uint32
	NPos      int32
	NTrackPos int32
}

type COPYDATASTRUCT struct {
	DwData uintptr
	CbData uint32
	LpData uintptr
}

type SHFILEOPSTRUCTW struct {
	Hwnd                  uintptr
	WFunc                 uint32
	PFrom                 *uint16
	PTo                   *uint16
	FFlags                uint16
	FAnyOperationsAborted int32
	HNameMappings         uintptr
	LpszProgressTitle     *uint16
}

type TOOLINFOW struct {
	CbSize     uint32
	UFlags     uint32
	Hwnd       uintptr
	UId        uintptr
	Rect       RECT
	Hinst      uintptr
	LpszText   *uint16
	LParam     uintptr
	LpReserved uintptr
}

type GUID struct {
	Data1 uint32
	Data2 uint16
	Data3 uint16
	Data4 [8]byte
}

func call(p *syscall.LazyProc, args ...uintptr) uintptr {
	r, _, _ := p.Call(args...)
	return r
}

func u16(s string) *uint16 {
	p, _ := syscall.UTF16PtrFromString(s)
	return p
}

func ptr[T any](v *T) uintptr { return uintptr(unsafe.Pointer(v)) }

func rgb(r, g, b byte) uint32 { return uint32(r) | uint32(g)<<8 | uint32(b)<<16 }

func hex(c uint32) uint32 { // 0xRRGGBB -> COLORREF
	return rgb(byte(c>>16), byte(c>>8), byte(c))
}

func loword(v uintptr) int { return int(int16(v & 0xFFFF)) }
func hiword(v uintptr) int { return int(int16((v >> 16) & 0xFFFF)) }

func sendMsg(h uintptr, msg uint32, w, l uintptr) uintptr {
	return call(pSendMessageW, h, uintptr(msg), w, l)
}

func setText(h uintptr, s string) { call(pSetWindowTextW, h, uintptr(unsafe.Pointer(u16(s)))) }

func getText(h uintptr) string {
	n := call(pGetWindowTextLengthW, h)
	if n == 0 {
		return ""
	}
	buf := make([]uint16, n+1)
	call(pGetWindowTextW, h, uintptr(unsafe.Pointer(&buf[0])), n+1)
	return syscall.UTF16ToString(buf)
}

func keyDown(vk uintptr) bool { return call(pGetKeyState, vk)&0x8000 != 0 }

func clientRect(h uintptr) RECT {
	var r RECT
	call(pGetClientRect, h, ptr(&r))
	return r
}

func invalidate(h uintptr) { call(pInvalidateRect, h, 0, 0) }

func drawText(hdc uintptr, s string, r RECT, flags uint32) {
	if s == "" {
		return
	}
	w, _ := syscall.UTF16FromString(s)
	call(pDrawTextW, hdc, uintptr(unsafe.Pointer(&w[0])), uintptr(len(w)-1), ptr(&r), uintptr(flags))
}

func textWidth(hdc uintptr, s string) int32 {
	if s == "" {
		return 0
	}
	w, _ := syscall.UTF16FromString(s)
	var sz struct{ Cx, Cy int32 }
	call(pGetTextExtentPoint32W, hdc, uintptr(unsafe.Pointer(&w[0])), uintptr(len(w)-1), ptr(&sz))
	return sz.Cx
}

func fillRect(hdc uintptr, r RECT, color uint32) {
	b := call(pCreateSolidBrush, uintptr(color))
	call(pFillRect, hdc, ptr(&r), b)
	call(pDeleteObject, b)
}

func roundRect(hdc uintptr, r RECT, radius int32, color uint32) {
	b := call(pCreateSolidBrush, uintptr(color))
	ob := call(pSelectObject, hdc, b)
	op := call(pSelectObject, hdc, call(pGetStockObject, NULL_PEN))
	call(pRoundRect, hdc, uintptr(r.Left), uintptr(r.Top), uintptr(r.Right+1), uintptr(r.Bottom+1), uintptr(radius), uintptr(radius))
	call(pSelectObject, hdc, ob)
	call(pSelectObject, hdc, op)
	call(pDeleteObject, b)
}

func createFont(px int32, weight int32, face string) uintptr {
	return call(pCreateFontW, uintptr(-px), 0, 0, 0, uintptr(weight), 0, 0, 0,
		1 /*DEFAULT_CHARSET*/, 0, 0, 5 /*CLEARTYPE_QUALITY*/, 0, uintptr(unsafe.Pointer(u16(face))))
}

func fontFace(f uintptr) string {
	dc := call(pGetDC, 0)
	old := call(pSelectObject, dc, f)
	buf := make([]uint16, 64)
	call(pGetTextFaceW, dc, 64, uintptr(unsafe.Pointer(&buf[0])))
	call(pSelectObject, dc, old)
	call(pReleaseDC, 0, dc)
	return syscall.UTF16ToString(buf)
}

func messageBox(h uintptr, text, caption string, flags uint32) int {
	return int(call(pMessageBoxW, h, uintptr(unsafe.Pointer(u16(text))), uintptr(unsafe.Pointer(u16(caption))), uintptr(flags)))
}

func knownFolder(g GUID) string {
	var p *uint16
	r := call(pSHGetKnownFolderPath, ptr(&g), 0, 0, uintptr(unsafe.Pointer(&p)))
	if r != 0 || p == nil {
		return ""
	}
	defer call(pCoTaskMemFree, uintptr(unsafe.Pointer(p)))
	return utf16PtrToString(p)
}

func utf16PtrToString(p *uint16) string {
	if p == nil {
		return ""
	}
	var s []uint16
	for i := uintptr(0); ; i++ {
		c := *(*uint16)(unsafe.Pointer(uintptr(unsafe.Pointer(p)) + i*2))
		if c == 0 {
			break
		}
		s = append(s, c)
	}
	return syscall.UTF16ToString(s)
}

var (
	folderDocuments = GUID{0xFDD39AD0, 0x238F, 0x46AF, [8]byte{0xAD, 0xB4, 0x6C, 0x85, 0x48, 0x03, 0x69, 0xC7}}
	folderDesktop   = GUID{0xB4BFCC3A, 0xDB2C, 0x424C, [8]byte{0xB0, 0x29, 0x7F, 0xE9, 0x9A, 0x87, 0xC6, 0x41}}
	folderPrograms  = GUID{0xA77F5D77, 0x2E2B, 0x44C3, [8]byte{0xA6, 0xA2, 0xAB, 0xA6, 0x01, 0x05, 0x4A, 0x51}}
)

func setClipboardText(owner uintptr, s string) bool {
	w, _ := syscall.UTF16FromString(s)
	if call(pOpenClipboard, owner) == 0 {
		return false
	}
	defer call(pCloseClipboard)
	call(pEmptyClipboard)
	h := call(pGlobalAlloc, GMEM_MOVEABLE, uintptr(len(w)*2))
	if h == 0 {
		return false
	}
	p := call(pGlobalLock, h)
	copy(unsafe.Slice((*uint16)(unsafe.Pointer(p)), len(w)), w)
	call(pGlobalUnlock, h)
	return call(pSetClipboardData, CF_UNICODETEXT, h) != 0
}

func dwmSet(h uintptr, attr uint32, v uint32) {
	if pDwmSetWindowAttribute.Find() != nil {
		return
	}
	call(pDwmSetWindowAttribute, h, uintptr(attr), ptr(&v), 4)
}
