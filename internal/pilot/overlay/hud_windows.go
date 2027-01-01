//go:build windows

package overlay

import (
	"sync"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	wsPopup          = 0x80000000
	wsVisible        = 0x10000000
	wsCaption        = 0x00C00000
	wsSysMenu        = 0x00080000
	wsExTopmost      = 0x00000008
	wsExToolwindow   = 0x00000080
	wsExNoActivate   = 0x08000000
	swShowNoActivate = 4
	wmDestroy        = 0x0002
	wmClose          = 0x0010
	wmSetText        = 0x000C
	wmCommand        = 0x0111
	wmQuit           = 0x0012
	bnClicked        = 0
	idStop           = 1001
	idLabel          = 1002
	hwndTopmost      = ^uintptr(0) // HWND_TOPMOST = -1
	swpNoActivate    = 0x0010
	swpShowWindow    = 0x0040
)

var (
	user32               = windows.NewLazySystemDLL("user32.dll")
	kernel32             = windows.NewLazySystemDLL("kernel32.dll")
	procRegisterClassExW = user32.NewProc("RegisterClassExW")
	procCreateWindowExW  = user32.NewProc("CreateWindowExW")
	procDefWindowProcW   = user32.NewProc("DefWindowProcW")
	procDestroyWindow    = user32.NewProc("DestroyWindow")
	procShowWindow       = user32.NewProc("ShowWindow")
	procSetWindowTextW   = user32.NewProc("SetWindowTextW")
	procGetMessageW      = user32.NewProc("GetMessageW")
	procTranslateMessage = user32.NewProc("TranslateMessage")
	procDispatchMessageW = user32.NewProc("DispatchMessageW")
	procPostMessageW     = user32.NewProc("PostMessageW")
	procPostQuitMessage  = user32.NewProc("PostQuitMessage")
	procSetWindowPos     = user32.NewProc("SetWindowPos")
	procGetModuleHandleW = kernel32.NewProc("GetModuleHandleW")
	procLoadCursorW      = user32.NewProc("LoadCursorW")

	classOnce sync.Once
	classAtom uintptr
	hudPtr    *WinHUD
)

type wndClassEx struct {
	Size       uint32
	Style      uint32
	WndProc    uintptr
	ClsExtra   int32
	WndExtra   int32
	Instance   uintptr
	Icon       uintptr
	Cursor     uintptr
	Background uintptr
	MenuName   *uint16
	ClassName  *uint16
	IconSm     uintptr
}

type point struct{ X, Y int32 }

type msg struct {
	Hwnd    uintptr
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Pt      point
}

// WinHUD is a small topmost window with status text and a Stop button.
type WinHUD struct {
	mu     sync.Mutex
	hwnd   uintptr
	label  uintptr
	thread chan struct{}
	onStop func()
	text   string
}

func NewWinHUD(onStop func()) *WinHUD {
	return &WinHUD{onStop: onStop}
}

func (h *WinHUD) Show(text string) error {
	h.mu.Lock()
	if h.hwnd != 0 {
		h.text = text
		label := h.label
		h.mu.Unlock()
		setText(label, text)
		return nil
	}
	h.text = text
	ready := make(chan error, 1)
	h.thread = make(chan struct{})
	h.mu.Unlock()

	go h.loop(ready)
	return <-ready
}

func (h *WinHUD) Update(text string) {
	h.mu.Lock()
	h.text = text
	label := h.label
	h.mu.Unlock()
	if label != 0 {
		setText(label, text)
	}
}

func (h *WinHUD) Hide() {
	h.mu.Lock()
	hwnd := h.hwnd
	done := h.thread
	h.mu.Unlock()
	if hwnd != 0 {
		procPostMessageW.Call(hwnd, wmClose, 0, 0)
	}
	if done != nil {
		<-done
	}
}

func (h *WinHUD) loop(ready chan error) {
	runtimeLock()
	defer close(h.thread)

	if err := registerClass(); err != nil {
		ready <- err
		return
	}
	inst, _, _ := procGetModuleHandleW.Call(0)
	cls, _ := windows.UTF16PtrFromString("NotCursorPilotHUD")
	title, _ := windows.UTF16PtrFromString("Pilot")
	hwnd, _, err := procCreateWindowExW.Call(
		wsExTopmost|wsExToolwindow|wsExNoActivate,
		uintptr(unsafe.Pointer(cls)),
		uintptr(unsafe.Pointer(title)),
		wsPopup|wsVisible|wsCaption|wsSysMenu,
		40, 40, 460, 120,
		0, 0, inst, 0,
	)
	if hwnd == 0 {
		ready <- err
		return
	}
	stCls, _ := windows.UTF16PtrFromString("STATIC")
	stText, _ := windows.UTF16PtrFromString("")
	label, _, _ := procCreateWindowExW.Call(
		0,
		uintptr(unsafe.Pointer(stCls)),
		uintptr(unsafe.Pointer(stText)),
		0x50000000, // WS_CHILD|WS_VISIBLE
		12, 10, 340, 70,
		hwnd, idLabel, inst, 0,
	)
	btnCls, _ := windows.UTF16PtrFromString("BUTTON")
	btnText, _ := windows.UTF16PtrFromString("Стоп")
	procCreateWindowExW.Call(
		0,
		uintptr(unsafe.Pointer(btnCls)),
		uintptr(unsafe.Pointer(btnText)),
		0x50000000, // WS_CHILD|WS_VISIBLE
		360, 28, 80, 28,
		hwnd, idStop, inst, 0,
	)
	h.mu.Lock()
	h.hwnd = hwnd
	h.label = label
	text := h.text
	hudPtr = h
	h.mu.Unlock()
	setText(label, text)
	procSetWindowPos.Call(hwnd, hwndTopmost, 40, 40, 460, 120, swpNoActivate|swpShowWindow)
	procShowWindow.Call(hwnd, swShowNoActivate)
	ready <- nil

	var m msg
	for {
		r, _, _ := procGetMessageW.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(r) <= 0 {
			break
		}
		procTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
		procDispatchMessageW.Call(uintptr(unsafe.Pointer(&m)))
	}
	h.mu.Lock()
	h.hwnd = 0
	h.label = 0
	if hudPtr == h {
		hudPtr = nil
	}
	h.mu.Unlock()
}

func registerClass() error {
	var err error
	classOnce.Do(func() {
		inst, _, _ := procGetModuleHandleW.Call(0)
		cls, _ := windows.UTF16PtrFromString("NotCursorPilotHUD")
		cur, _, _ := procLoadCursorW.Call(0, 32512) // IDC_ARROW
		wc := wndClassEx{
			Size:       uint32(unsafe.Sizeof(wndClassEx{})),
			WndProc:    syscall.NewCallback(hudWndProc),
			Instance:   inst,
			Cursor:     cur,
			Background: 6, // COLOR_WINDOW+1
			ClassName:  cls,
		}
		atom, _, e := procRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))
		if atom == 0 {
			err = e
			return
		}
		classAtom = atom
	})
	return err
}

func hudWndProc(hwnd uintptr, msg uint32, wParam, lParam uintptr) uintptr {
	switch msg {
	case wmCommand:
		if wParam&0xffff == idStop && (wParam>>16)&0xffff == bnClicked {
			if hudPtr != nil && hudPtr.onStop != nil {
				go hudPtr.onStop()
			}
		}
	case wmClose:
		procDestroyWindow.Call(hwnd)
		return 0
	case wmDestroy:
		procPostQuitMessage.Call(0)
		return 0
	}
	r, _, _ := procDefWindowProcW.Call(hwnd, uintptr(msg), wParam, lParam)
	return r
}

func setText(hwnd uintptr, text string) {
	p, err := windows.UTF16PtrFromString(text)
	if err != nil {
		return
	}
	procSetWindowTextW.Call(hwnd, uintptr(unsafe.Pointer(p)))
}

func runtimeLock() {
	lockThread()
}
