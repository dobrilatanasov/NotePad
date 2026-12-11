package main

// Windows Security's "Controlled folder access" stops unknown apps from
// writing into Documents. When that blocks the notebook folder, NotePad
// offers to add its own .exe to the allowed apps. Windows asks for
// administrator permission (UAC) first; nothing changes without that yes.

import (
	"os"
	"strings"
	"unsafe"
)

var (
	pShellExecuteExW     = shell32.NewProc("ShellExecuteExW")
	pShellExecuteW       = shell32.NewProc("ShellExecuteW")
	pWaitForSingleObject = kernel32.NewProc("WaitForSingleObject")
	pGetExitCodeProcess  = kernel32.NewProc("GetExitCodeProcess")
	pCloseHandle         = kernel32.NewProc("CloseHandle")
)

type SHELLEXECUTEINFOW struct {
	CbSize       uint32
	FMask        uint32
	Hwnd         uintptr
	LpVerb       *uint16
	LpFile       *uint16
	LpParameters *uint16
	LpDirectory  *uint16
	NShow        int32
	HInstApp     uintptr
	LpIDList     uintptr
	LpClass      *uint16
	HkeyClass    uintptr
	DwHotKey     uint32
	HIcon        uintptr
	HProcess     uintptr
}

// unblockNotebook explains the block and offers to fix it. exe is the
// program to allow (the installed copy when called from the installer).
// It returns nil once pages can be saved.
func unblockNotebook(owner uintptr, exe string, cause error) error {
	answer := messageBox(owner, "Windows is blocking NotePad from saving pages in\n"+notebookDir()+"\n\n"+
		"This is Windows Security's Controlled folder access (ransomware protection). "+
		"It stays on; NotePad only adds itself to the apps allowed to write there.\n\n"+
		"Allow NotePad now? Windows will ask for administrator permission.",
		"NotePad", MB_YESNO|MB_ICONQUESTION)
	if answer != IDYES {
		return cause
	}
	if allowApp(owner, exe) {
		if err := ensureNotebook(); err == nil {
			return nil
		} else {
			cause = err
		}
	}
	// Couldn't do it from here (prompt declined, or Tamper Protection
	// refused): open Windows Security and say what to click.
	call(pShellExecuteW, owner, uintptr(unsafe.Pointer(u16("open"))),
		uintptr(unsafe.Pointer(u16("windowsdefender://ransomwareprotection"))), 0, 0, SW_SHOW)
	messageBox(owner, "NotePad couldn't add itself. You can allow it in Windows Security:\n\n"+
		"Manage ransomware protection → Allow an app through Controlled folder access → "+
		"Add an allowed app → Browse all apps, and choose:\n\n"+exe+
		"\n\nUntil then pages aren't saved. Keep a window open, or copy the text with Ctrl+Shift+C.",
		"NotePad", MB_OK|MB_ICONWARNING)
	return cause
}

// allowApp runs one elevated PowerShell command that adds exe to the
// Controlled folder access allow-list. It returns true if it succeeded.
func allowApp(owner uintptr, exe string) bool {
	quoted := "'" + strings.ReplaceAll(exe, "'", "''") + "'"
	params := `-NoProfile -NonInteractive -WindowStyle Hidden -Command "` +
		`Add-MpPreference -ControlledFolderAccessAllowedApplications ` + quoted +
		`; if ($?) { exit 0 } else { exit 1 }"`
	sei := SHELLEXECUTEINFOW{
		FMask:        0x40, // SEE_MASK_NOCLOSEPROCESS
		Hwnd:         owner,
		LpVerb:       u16("runas"),
		LpFile:       u16("powershell.exe"),
		LpParameters: u16(params),
		NShow:        SW_HIDE,
	}
	sei.CbSize = uint32(unsafe.Sizeof(sei))
	if call(pShellExecuteExW, ptr(&sei)) == 0 || sei.HProcess == 0 {
		return false // includes "No" on the administrator prompt
	}
	defer call(pCloseHandle, sei.HProcess)
	call(pWaitForSingleObject, sei.HProcess, 60000)
	var code uint32
	call(pGetExitCodeProcess, sei.HProcess, uintptr(unsafe.Pointer(&code)))
	return code == 0
}

func selfExe() string {
	exe, _ := os.Executable()
	return exe
}
