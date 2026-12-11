package main

// The app installs itself: no separate installer is needed. Running the
// .exe from anywhere else (e.g. Downloads) offers to install it for the
// current user only, so no administrator rights are asked for.

import (
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"unsafe"
)

var (
	pRegDeleteKeyValueW = advapi32.NewProc("RegDeleteKeyValueW")
)

const (
	hkcu         = 0x80000001
	keyUninstall = `Software\Microsoft\Windows\CurrentVersion\Uninstall\NotePad`
	keyProgID    = `Software\Classes\NotePad.Page`
	keyOpenWith  = `Software\Classes\.txt\OpenWithProgids`
)

func installDir() string {
	return filepath.Join(os.Getenv("LOCALAPPDATA"), "Programs", "NotePad")
}

func installedExe() string { return filepath.Join(installDir(), "NotePad.exe") }

// offerInstall returns true when this process should exit because the
// installed copy has been started instead.
func offerInstall(args []string) bool {
	exe, err := os.Executable()
	if err != nil || samePath(exe, installedExe()) || os.Getenv("NOTEPAD_HOME") != "" {
		return false
	}
	set := loadSettings()
	if inst, err := os.Stat(installedExe()); err == nil {
		mine, _ := os.Stat(exe)
		if mine == nil || (mine.Size() == inst.Size() && !mine.ModTime().After(inst.ModTime())) {
			return false
		}
		if messageBox(0, "A different version of NotePad is installed on this PC.\n\nUpdate it to this version?",
			"NotePad", MB_YESNO|MB_ICONQUESTION) != IDYES {
			return false
		}
	} else {
		if set.Asked {
			return false
		}
		set.Asked = true
		set.save()
		if messageBox(0, "Install NotePad on this PC?\n\n"+
			"It adds NotePad to the Start menu and the desktop, and to the \"Open with\" list for .txt files. "+
			"Your pages are kept in Documents\\NotePad.\n\nChoose No to just run it from here.",
			"NotePad", MB_YESNO|MB_ICONQUESTION) != IDYES {
			return false
		}
	}
	if !install(false) {
		return false
	}
	cmd := exec.Command(installedExe(), args...)
	return cmd.Start() == nil
}

func install(quiet bool) bool {
	exe, err := os.Executable()
	if err != nil {
		return false
	}
	target := installedExe()
	os.MkdirAll(installDir(), 0o755)
	if !samePath(exe, target) {
		data, err := os.ReadFile(exe)
		if err == nil {
			err = os.WriteFile(target, data, 0o755)
		}
		if err != nil {
			messageBox(0, "Couldn't install NotePad. If it's running, close it and try again.\n\n"+err.Error(), "NotePad", MB_OK|MB_ICONWARNING)
			return false
		}
	}

	call(pCoInitializeEx, 0, 2)
	shortcut(filepath.Join(knownFolder(folderPrograms), "NotePad.lnk"), target)
	shortcut(filepath.Join(knownFolder(folderDesktop), "NotePad.lnk"), target)

	q := `"` + target + `"`
	regString(keyUninstall, "DisplayName", "NotePad")
	regString(keyUninstall, "DisplayIcon", target+",0")
	regString(keyUninstall, "DisplayVersion", version)
	regString(keyUninstall, "Publisher", "NotePad")
	regString(keyUninstall, "InstallLocation", installDir())
	regString(keyUninstall, "UninstallString", q+" /uninstall")
	regDword(keyUninstall, "NoModify", 1)
	regDword(keyUninstall, "NoRepair", 1)

	regString(keyProgID, "", "Text page")
	regString(keyProgID+`\DefaultIcon`, "", target+",-2") // the light page icon
	regString(keyProgID+`\shell\open`, "FriendlyAppName", "NotePad")
	regString(keyProgID+`\shell\open\command`, "", q+` "%1"`)
	regString(keyOpenWith, "NotePad.Page", "")
	call(pSHChangeNotify, 0x08000000, 0, 0, 0) // SHCNE_ASSOCCHANGED

	// The notebook folder is checked by the installed copy when it starts:
	// Controlled folder access judges each .exe by its path, so a check
	// from this (not yet allowed) copy would ask needlessly.
	if !quiet {
		messageBox(0, "NotePad is installed.\n\n"+
			"To open .txt files in NotePad with a double-click: right-click any .txt file, "+
			"choose Open with → Choose another app → NotePad, and tick Always.",
			"NotePad", MB_OK|MB_ICONINFO)
	}
	return true
}

func uninstall() {
	if messageBox(0, "Remove NotePad from this PC?\n\nYour pages in Documents\\NotePad are kept.",
		"NotePad", MB_YESNO|MB_ICONQUESTION) != IDYES {
		return
	}
	os.Remove(filepath.Join(knownFolder(folderPrograms), "NotePad.lnk"))
	os.Remove(filepath.Join(knownFolder(folderDesktop), "NotePad.lnk"))
	call(pRegDeleteTreeW, hkcu, uintptr(unsafe.Pointer(u16(keyUninstall))))
	call(pRegDeleteTreeW, hkcu, uintptr(unsafe.Pointer(u16(keyProgID))))
	call(pRegDeleteKeyValueW, hkcu, uintptr(unsafe.Pointer(u16(keyOpenWith))), uintptr(unsafe.Pointer(u16("NotePad.Page"))))
	call(pSHChangeNotify, 0x08000000, 0, 0, 0)
	if dir, err := os.UserConfigDir(); err == nil {
		os.RemoveAll(filepath.Join(dir, "NotePad"))
	}
	// The running .exe can't delete itself, so a hidden command removes
	// the program folder two seconds after this process ends.
	cmd := exec.Command("cmd.exe", "/c", `ping -n 3 127.0.0.1 >nul & rmdir /s /q "`+installDir()+`"`)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
	cmd.Start()
	messageBox(0, "NotePad has been removed.", "NotePad", MB_OK|MB_ICONINFO)
}

func regKey(path string) uintptr {
	var hk uintptr
	call(pRegCreateKeyExW, hkcu, uintptr(unsafe.Pointer(u16(path))), 0, 0, 0, 0x20006 /*KEY_WRITE*/, 0, uintptr(unsafe.Pointer(&hk)), 0)
	return hk
}

func regString(path, name, value string) {
	hk := regKey(path)
	if hk == 0 {
		return
	}
	defer call(pRegCloseKey, hk)
	v, _ := syscall.UTF16FromString(value)
	call(pRegSetValueExW, hk, uintptr(unsafe.Pointer(u16(name))), 0, 1 /*REG_SZ*/, uintptr(unsafe.Pointer(&v[0])), uintptr(len(v)*2))
}

func regDword(path, name string, value uint32) {
	hk := regKey(path)
	if hk == 0 {
		return
	}
	defer call(pRegCloseKey, hk)
	call(pRegSetValueExW, hk, uintptr(unsafe.Pointer(u16(name))), 0, 4 /*REG_DWORD*/, uintptr(unsafe.Pointer(&value)), 4)
}

// shortcut writes a .lnk file through the Windows shell's IShellLink.
func shortcut(lnk, target string) {
	var (
		clsidShellLink = GUID{0x00021401, 0, 0, [8]byte{0xC0, 0, 0, 0, 0, 0, 0, 0x46}}
		iidShellLink   = GUID{0x000214F9, 0, 0, [8]byte{0xC0, 0, 0, 0, 0, 0, 0, 0x46}}
		iidPersistFile = GUID{0x0000010b, 0, 0, [8]byte{0xC0, 0, 0, 0, 0, 0, 0, 0x46}}
	)
	var sl uintptr
	if call(pCoCreateInstance, ptr(&clsidShellLink), 0, 1 /*CLSCTX_INPROC_SERVER*/, ptr(&iidShellLink), uintptr(unsafe.Pointer(&sl))) != 0 || sl == 0 {
		return
	}
	defer comCall(sl, 2)
	comCall(sl, 20, uintptr(unsafe.Pointer(u16(target))))               // SetPath
	comCall(sl, 9, uintptr(unsafe.Pointer(u16(filepath.Dir(target)))))  // SetWorkingDirectory
	comCall(sl, 7, uintptr(unsafe.Pointer(u16("Plain-text notebook")))) // SetDescription
	comCall(sl, 17, uintptr(unsafe.Pointer(u16(target))), 0)            // SetIconLocation
	var pf uintptr
	if comCall(sl, 0, ptr(&iidPersistFile), uintptr(unsafe.Pointer(&pf))) != 0 || pf == 0 {
		return
	}
	defer comCall(pf, 2)
	comCall(pf, 6, uintptr(unsafe.Pointer(u16(lnk))), 1) // Save
}

func comCall(obj uintptr, method int, args ...uintptr) uintptr {
	vtbl := *(*uintptr)(unsafe.Pointer(obj))
	fn := *(*uintptr)(unsafe.Pointer(vtbl + uintptr(method)*unsafe.Sizeof(uintptr(0))))
	r, _, _ := syscall.SyscallN(fn, append([]uintptr{obj}, args...)...)
	return r
}
