package main

import (
	"fmt"
	"runtime"
	"strings"
	"syscall"
	"unsafe"
)

type openFileNameW struct {
	lStructSize       uint32
	hwndOwner         uintptr
	hInstance         uintptr
	lpstrFilter       *uint16
	lpstrCustomFilter *uint16
	nMaxCustFilter    uint32
	nFilterIndex      uint32
	lpstrFile         *uint16
	nMaxFile          uint32
	lpstrFileTitle    *uint16
	nMaxFileTitle     uint32
	lpstrInitialDir   *uint16
	lpstrTitle        *uint16
	Flags             uint32
	nFileOffset       uint16
	nFileExtension    uint16
	lpstrDefExt       *uint16
	lCustData         uintptr
	lpfnHook          uintptr
	lpTemplateName    *uint16
	pvReserved        uintptr
	dwReserved        uint32
	FlagsEx           uint32
}

var (
	procGetSaveFileNameW     = syscall.NewLazyDLL("comdlg32.dll").NewProc("GetSaveFileNameW")
	procCommDlgExtendedError = syscall.NewLazyDLL("comdlg32.dll").NewProc("CommDlgExtendedError")
)

func saveDialog(name, dir string, filters []saveFilter, index int) (string, int, bool, error) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	procCoInitializeEx.Call(0, 2) // apartment-threaded, needed by the Explorer-style dialog

	var fb []uint16
	for _, f := range filters {
		pats := []string{}
		for _, e := range f.Ext {
			pats = append(pats, "*."+e)
		}
		fb = append(fb, syscall.StringToUTF16(f.Name)...) // includes the terminating 0
		fb = append(fb, syscall.StringToUTF16(strings.Join(pats, ";"))...)
	}
	fb = append(fb, 0)

	buf := make([]uint16, 32768)
	copy(buf, syscall.StringToUTF16(name))
	def := ""
	if len(filters[index-1].Ext) > 0 {
		def = filters[index-1].Ext[0]
	}
	owner, _, _ := procGetForegroundWindow.Call()
	ofn := openFileNameW{
		hwndOwner:       owner,
		lpstrFilter:     &fb[0],
		nFilterIndex:    uint32(index),
		lpstrFile:       &buf[0],
		nMaxFile:        uint32(len(buf)),
		lpstrInitialDir: wstr(dir),
		lpstrTitle:      wstr("Save As"),
		lpstrDefExt:     wstr(def),
		// OVERWRITEPROMPT | HIDEREADONLY | NOCHANGEDIR | PATHMUSTEXIST | EXPLORER | ENABLESIZING
		Flags: 0x2 | 0x4 | 0x8 | 0x800 | 0x80000 | 0x800000,
	}
	ofn.lStructSize = uint32(unsafe.Sizeof(ofn))
	r, _, _ := procGetSaveFileNameW.Call(uintptr(unsafe.Pointer(&ofn)))
	if r == 0 {
		if code, _, _ := procCommDlgExtendedError.Call(); code != 0 {
			return "", 0, false, fmt.Errorf("the Save As dialog failed (code %#x)", code)
		}
		return "", 0, false, nil // cancelled
	}
	return syscall.UTF16ToString(buf), int(ofn.nFilterIndex), true, nil
}
