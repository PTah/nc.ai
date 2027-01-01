// Edited by nc.ai 1.3.12 on Papasha 2026-12-25 20:55:40
//go:build windows

package capture

import (
	"fmt"
	"strconv"
	"unsafe"

	"golang.org/x/sys/windows"

	"notcursor.ai/app/internal/pilot/spec"
)

var (
	gdi32                      = windows.NewLazySystemDLL("gdi32.dll")
	shcore                     = windows.NewLazySystemDLL("shcore.dll")
	procGetDC                  = user32.NewProc("GetDC")
	procReleaseDC              = user32.NewProc("ReleaseDC")
	procGetClientRect          = user32.NewProc("GetClientRect")
	procClientToScreen         = user32.NewProc("ClientToScreen")
	procPrintWindow            = user32.NewProc("PrintWindow")
	procGetCursorPos           = user32.NewProc("GetCursorPos")
	procMonitorFromWindow      = user32.NewProc("MonitorFromWindow")
	procGetDpiForWindow        = user32.NewProc("GetDpiForWindow")
	procGetSystemMetrics       = user32.NewProc("GetSystemMetrics")
	procIsWindow               = user32.NewProc("IsWindow")
	procShowWindow             = user32.NewProc("ShowWindow")
	procSetForegroundWindow    = user32.NewProc("SetForegroundWindow")
	procCreateCompatibleDC     = gdi32.NewProc("CreateCompatibleDC")
	procCreateCompatibleBitmap = gdi32.NewProc("CreateCompatibleBitmap")
	procSelectObject           = gdi32.NewProc("SelectObject")
	procDeleteObject           = gdi32.NewProc("DeleteObject")
	procDeleteDC               = gdi32.NewProc("DeleteDC")
	procBitBlt                 = gdi32.NewProc("BitBlt")
	procCreateDIBSection       = gdi32.NewProc("CreateDIBSection")
	procGdiFlush               = gdi32.NewProc("GdiFlush")
	procGetDpiForMonitor       = shcore.NewProc("GetDpiForMonitor")
)

type point struct{ X, Y int32 }

const (
	srcCopy                 = 0x00CC0020
	dibRGBColors            = 0
	pwClientOnly            = 0x1
	pwRenderFullContent     = 0x2
	swRestore               = 9
	monitorDefaultToNearest = 2
	smXVirtualScreen        = 76
	smYVirtualScreen        = 77
	smCXVirtualScreen       = 78
	smCYVirtualScreen       = 79
	mdtEffectiveDPI         = 0
)

type bitmapInfoHeader struct {
	Size          uint32
	Width         int32
	Height        int32
	Planes        uint16
	BitCount      uint16
	Compression   uint32
	SizeImage     uint32
	XPelsPerMeter int32
	YPelsPerMeter int32
	ClrUsed       uint32
	ClrImportant  uint32
}

type bitmapInfo struct {
	Header bitmapInfoHeader
	Colors [1]uint32
}

func grab(t spec.Target) (spec.Frame, error) {
	switch t.Kind {
	case spec.TargetWindow:
		return grabWindow(t)
	case spec.TargetMonitor:
		return grabMonitor(t)
	case spec.TargetDesktop:
		return grabDesktop(t)
	default:
		return spec.Frame{}, fmt.Errorf("неизвестный тип цели")
	}
}

func focus(t spec.Target) error {
	if t.Kind != spec.TargetWindow || t.WindowID == "" {
		return nil
	}
	hwnd, err := parseHWND(t.WindowID)
	if err != nil {
		return err
	}
	alive, _, _ := procIsWindow.Call(hwnd)
	if alive == 0 {
		return fmt.Errorf("окно закрыто")
	}
	iconic, _, _ := procIsIconic.Call(hwnd)
	if iconic != 0 {
		procShowWindow.Call(hwnd, swRestore)
	}
	procSetForegroundWindow.Call(hwnd)
	return nil
}

// IsFocused reports whether the target window still owns the foreground.
// NotCursor itself counts as focused: пока открыта панель, клики по ней и по
// превью не должны валить сессию в focus_lost.
func IsFocused(t spec.Target) bool {
	if t.Kind != spec.TargetWindow || t.WindowID == "" {
		return true
	}
	hwnd, err := parseHWND(t.WindowID)
	if err != nil {
		return false
	}
	fg, _, _ := procGetForegroundWindow.Call()
	if fg == 0 {
		return false
	}
	if fg == hwnd {
		return true
	}
	var fgPID uint32
	procGetWindowThreadProcessId.Call(fg, uintptr(unsafe.Pointer(&fgPID)))
	if fgPID == windows.GetCurrentProcessId() {
		return true
	}
	// Диалог/меню того же процесса — легитимная часть цели.
	targetPID := uint32(t.PID)
	if targetPID == 0 {
		procGetWindowThreadProcessId.Call(hwnd, uintptr(unsafe.Pointer(&targetPID)))
	}
	return targetPID != 0 && fgPID == targetPID
}

func grabWindow(t spec.Target) (spec.Frame, error) {
	hwnd, err := parseHWND(t.WindowID)
	if err != nil {
		return spec.Frame{}, err
	}
	alive, _, _ := procIsWindow.Call(hwnd)
	if alive == 0 {
		return spec.Frame{}, fmt.Errorf("окно закрыто")
	}
	var rc winRect
	ok, _, _ := procGetClientRect.Call(hwnd, uintptr(unsafe.Pointer(&rc)))
	if ok == 0 {
		return spec.Frame{}, fmt.Errorf("нет клиентской области")
	}
	w, h := int(rc.Right-rc.Left), int(rc.Bottom-rc.Top)
	if w < 2 || h < 2 {
		return spec.Frame{}, fmt.Errorf("окно слишком маленькое")
	}
	origin := point{0, 0}
	procClientToScreen.Call(hwnd, uintptr(unsafe.Pointer(&origin)))

	pix, err := printWindow(hwnd, w, h)
	if err != nil {
		return spec.Frame{}, err
	}
	f := spec.Frame{
		Target:  t,
		NativeW: w,
		NativeH: h,
		DPI:     windowDPI(hwnd),
		OriginX: int(origin.X),
		OriginY: int(origin.Y),
		Pix:     pix,
	}
	fillCursor(&f)
	f.Black = IsBlack(pix)
	if f.Black || popupVisible(t) {
		if mon, ok := monitorOfWindow(hwnd); ok {
			mf, merr := grabMonitor(spec.Target{Kind: spec.TargetMonitor, MonitorID: mon, Title: t.Title, PID: t.PID, Exe: t.Exe})
			if merr == nil && !mf.Black {
				mf.Target = t
				return mf, nil
			}
		}
	}
	return f, nil
}

func grabMonitor(t spec.Target) (spec.Frame, error) {
	mons := listMonitors()
	var hit *spec.MonitorInfo
	for i := range mons {
		if t.MonitorID == "" || mons[i].ID == t.MonitorID {
			hit = &mons[i]
			if t.MonitorID != "" || mons[i].Primary {
				break
			}
		}
	}
	if hit == nil {
		return spec.Frame{}, fmt.Errorf("монитор не найден")
	}
	pix, err := blitScreen(hit.Rect.X, hit.Rect.Y, hit.Rect.W, hit.Rect.H)
	if err != nil {
		return spec.Frame{}, err
	}
	f := spec.Frame{
		Target:  t,
		NativeW: hit.Rect.W,
		NativeH: hit.Rect.H,
		DPI:     hit.DPI,
		OriginX: hit.Rect.X,
		OriginY: hit.Rect.Y,
		Pix:     pix,
	}
	if t.MonitorID == "" {
		f.Target.MonitorID = hit.ID
	}
	fillCursor(&f)
	f.Black = IsBlack(pix)
	return f, nil
}

func grabDesktop(t spec.Target) (spec.Frame, error) {
	x := metrics(smXVirtualScreen)
	y := metrics(smYVirtualScreen)
	w := metrics(smCXVirtualScreen)
	h := metrics(smCYVirtualScreen)
	if w < 2 || h < 2 {
		return spec.Frame{}, fmt.Errorf("виртуальный стол пуст")
	}
	pix, err := blitScreen(x, y, w, h)
	if err != nil {
		return spec.Frame{}, err
	}
	f := spec.Frame{
		Target:  t,
		NativeW: w,
		NativeH: h,
		DPI:     96,
		OriginX: x,
		OriginY: y,
		Pix:     pix,
	}
	if mons := listMonitors(); len(mons) > 0 {
		f.DPI = mons[0].DPI
		for _, m := range mons {
			if m.Primary {
				f.DPI = m.DPI
				break
			}
		}
	}
	fillCursor(&f)
	f.Black = IsBlack(pix)
	return f, nil
}

func printWindow(hwnd uintptr, w, h int) ([]byte, error) {
	hdcScreen, _, _ := procGetDC.Call(0)
	if hdcScreen == 0 {
		return nil, fmt.Errorf("GetDC")
	}
	defer procReleaseDC.Call(0, hdcScreen)
	hdcMem, _, _ := procCreateCompatibleDC.Call(hdcScreen)
	if hdcMem == 0 {
		return nil, fmt.Errorf("CreateCompatibleDC")
	}
	defer procDeleteDC.Call(hdcMem)
	hbmp, bits, err := dibSection(hdcScreen, w, h)
	if err != nil {
		return nil, err
	}
	defer procDeleteObject.Call(hbmp)
	old, _, _ := procSelectObject.Call(hdcMem, hbmp)
	ok, _, _ := procPrintWindow.Call(hwnd, hdcMem, pwClientOnly|pwRenderFullContent)
	if ok == 0 {
		hdcWnd, _, _ := procGetDC.Call(hwnd)
		if hdcWnd != 0 {
			procBitBlt.Call(hdcMem, 0, 0, uintptr(w), uintptr(h), hdcWnd, 0, 0, srcCopy)
			procReleaseDC.Call(hwnd, hdcWnd)
		}
	}
	procGdiFlush.Call()
	pix := copyBits(bits, w, h)
	procSelectObject.Call(hdcMem, old)
	return pix, nil
}

func blitScreen(x, y, w, h int) ([]byte, error) {
	hdcScreen, _, _ := procGetDC.Call(0)
	if hdcScreen == 0 {
		return nil, fmt.Errorf("GetDC")
	}
	defer procReleaseDC.Call(0, hdcScreen)
	hdcMem, _, _ := procCreateCompatibleDC.Call(hdcScreen)
	if hdcMem == 0 {
		return nil, fmt.Errorf("CreateCompatibleDC")
	}
	defer procDeleteDC.Call(hdcMem)
	hbmp, bits, err := dibSection(hdcScreen, w, h)
	if err != nil {
		return nil, err
	}
	defer procDeleteObject.Call(hbmp)
	old, _, _ := procSelectObject.Call(hdcMem, hbmp)
	ok, _, _ := procBitBlt.Call(hdcMem, 0, 0, uintptr(w), uintptr(h), hdcScreen, uintptr(int32(x)), uintptr(int32(y)), srcCopy)
	if ok == 0 {
		procSelectObject.Call(hdcMem, old)
		return nil, fmt.Errorf("BitBlt")
	}
	procGdiFlush.Call()
	pix := copyBits(bits, w, h)
	procSelectObject.Call(hdcMem, old)
	return pix, nil
}

func dibSection(hdc uintptr, w, h int) (uintptr, uintptr, error) {
	info := bitmapInfo{Header: bitmapInfoHeader{
		Size:     uint32(unsafe.Sizeof(bitmapInfoHeader{})),
		Width:    int32(w),
		Height:   -int32(h),
		Planes:   1,
		BitCount: 32,
	}}
	var bits uintptr
	hbmp, _, _ := procCreateDIBSection.Call(hdc, uintptr(unsafe.Pointer(&info)), dibRGBColors, uintptr(unsafe.Pointer(&bits)), 0, 0)
	if hbmp == 0 || bits == 0 {
		return 0, 0, fmt.Errorf("CreateDIBSection")
	}
	return hbmp, bits, nil
}

func copyBits(bits uintptr, w, h int) []byte {
	n := w * h * 4
	src := unsafe.Slice((*byte)(unsafe.Pointer(bits)), n)
	return append([]byte(nil), src...)
}

func fillCursor(f *spec.Frame) {
	var pt point
	ok, _, _ := procGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	if ok == 0 {
		return
	}
	f.CursorX = int(pt.X) - f.OriginX
	f.CursorY = int(pt.Y) - f.OriginY
}

func windowDPI(hwnd uintptr) int {
	if procGetDpiForWindow.Find() == nil {
		d, _, _ := procGetDpiForWindow.Call(hwnd)
		if d > 0 {
			return int(d)
		}
	}
	return 96
}

func monitorDPI(hmon uintptr) int {
	if procGetDpiForMonitor.Find() != nil {
		return 96
	}
	var dx, dy uint32
	hr, _, _ := procGetDpiForMonitor.Call(hmon, mdtEffectiveDPI, uintptr(unsafe.Pointer(&dx)), uintptr(unsafe.Pointer(&dy)))
	if hr == 0 && dx > 0 {
		return int(dx)
	}
	return 96
}

func monitorOfWindow(hwnd uintptr) (string, bool) {
	hmon, _, _ := procMonitorFromWindow.Call(hwnd, monitorDefaultToNearest)
	if hmon == 0 {
		return "", false
	}
	return fmt.Sprintf("%x", hmon), true
}

func parseHWND(id string) (uintptr, error) {
	v, err := strconv.ParseUint(id, 16, 64)
	if err != nil || v == 0 {
		return 0, fmt.Errorf("плохой id окна")
	}
	return uintptr(v), nil
}

func metrics(idx int) int {
	v, _, _ := procGetSystemMetrics.Call(uintptr(idx))
	return int(int32(v))
}
