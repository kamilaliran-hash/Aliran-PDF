package main

import (
	"os/exec"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

func hide(c *exec.Cmd) { c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true} }

func fail(msg string) {
	u := syscall.NewLazyDLL("user32.dll").NewProc("MessageBoxW")
	t, _ := syscall.UTF16PtrFromString("Aliran PDF")
	m, _ := syscall.UTF16PtrFromString(msg)
	u.Call(0, uintptr(unsafe.Pointer(m)), uintptr(unsafe.Pointer(t)), 0x10)
}

var (
	u32                  = syscall.NewLazyDLL("user32.dll")
	pEnumWindows         = u32.NewProc("EnumWindows")
	pGetWindowTextW      = u32.NewProc("GetWindowTextW")
	pGetClassNameW       = u32.NewProc("GetClassNameW")
	pIsWindowVisible     = u32.NewProc("IsWindowVisible")
	pIsIconic            = u32.NewProc("IsIconic")
	pShowWindow          = u32.NewProc("ShowWindow")
	pSetForegroundWindow = u32.NewProc("SetForegroundWindow")
	pAllowSetFg          = u32.NewProc("AllowSetForegroundWindow")
)

// bringToFront raises the running Aliran PDF window after this copy handed its file over.
// This process was just started by the user, so Windows lets it give focus away.
func bringToFront() {
	pAllowSetFg.Call(uintptr(0xFFFFFFFF)) // ASFW_ANY
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		var found uintptr
		cb := syscall.NewCallback(func(hwnd, _ uintptr) uintptr {
			if v, _, _ := pIsWindowVisible.Call(hwnd); v == 0 {
				return 1
			}
			cls := make([]uint16, 64)
			pGetClassNameW.Call(hwnd, uintptr(unsafe.Pointer(&cls[0])), 64)
			if syscall.UTF16ToString(cls) != "Chrome_WidgetWin_1" {
				return 1
			}
			t := make([]uint16, 512)
			pGetWindowTextW.Call(hwnd, uintptr(unsafe.Pointer(&t[0])), 512)
			if strings.HasSuffix(syscall.UTF16ToString(t), "Aliran PDF") {
				found = hwnd
				return 0 // windows are listed front to back: the first match was used last
			}
			return 1
		})
		pEnumWindows.Call(cb, 0)
		if found != 0 {
			if ic, _, _ := pIsIconic.Call(found); ic != 0 {
				pShowWindow.Call(found, 9) // SW_RESTORE
			}
			pSetForegroundWindow.Call(found)
			return
		}
		time.Sleep(200 * time.Millisecond)
	}
}
