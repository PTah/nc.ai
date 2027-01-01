// Edited by nc.ai 1.3.12 on Papasha 2026-12-25 20:55:36
//go:build windows

package capture

import (
	"fmt"
	"path/filepath"
	"sync"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"

	"notcursor.ai/app/internal/pilot/spec"
)

var (
	user32                       = windows.NewLazySystemDLL("user32.dll")
	procEnumWindows              = user32.NewProc("EnumWindows")
	procIsWindowVisible          = user32.NewProc("IsWindowVisible")
	procGetWindowTextW           = user32.NewProc("GetWindowTextW")
	procGetWindowTextLengthW     = user32.NewProc("GetWindowTextLengthW")
	procGetWindowThreadProcessId = user32.NewProc("GetWindowThreadProcessId")
	procGetWindowRect            = user32.NewProc("GetWindowRect")
	procIsIconic                 = user32.NewProc("IsIconic")
	procGetForegroundWindow      = user32.NewProc("GetForegroundWindow")
	procGetWindow                = user32.NewProc("GetWindow")
	procEnumDisplayMonitors      = user32.NewProc("EnumDisplayMonitors")
	procGetMonitorInfoW          = user32.NewProc("GetMonitorInfoW")
)

const gwOwner = 4

type winRect struct {
	Left, Top, Right, Bottom int32
}

type monitorInfo struct {
	Size    uint32
	Monitor winRect
	Work    winRect
	Flags   uint32
}

// Колбэки EnumWindows/EnumDisplayMonitors создаются один раз на процесс:
// syscall.NewCallback для замыкания с захватом съедает новый слот таблицы
// Go runtime, а её лимит cb_max = 2000 с последующим throw() (не recover).
// Поэтому результат перечисления живёт в пакетных переменных под enumMu,
// а сам колбэк — статический funcval.
var (
	enumMu   sync.Mutex
	enumWins []spec.WindowInfo
	enumFg   uintptr
	enumMons []spec.MonitorInfo
)

var enumWindowsCB = syscall.NewCallback(func(hwnd uintptr, _ uintptr) uintptr {
	vis, _, _ := procIsWindowVisible.Call(hwnd)
	if vis == 0 {
		return 1
	}
	owner, _, _ := procGetWindow.Call(hwnd, gwOwner)
	if owner != 0 {
		return 1
	}
	title := windowTitle(hwnd)
	if title == "" {
		return 1
	}
	var pid uint32
	procGetWindowThreadProcessId.Call(hwnd, uintptr(unsafe.Pointer(&pid)))
	var rc winRect
	procGetWindowRect.Call(hwnd, uintptr(unsafe.Pointer(&rc)))
	iconic, _, _ := procIsIconic.Call(hwnd)
	mon, _ := monitorOfWindow(hwnd)
	enumWins = append(enumWins, spec.WindowInfo{
		Target: spec.Target{
			Kind:      spec.TargetWindow,
			WindowID:  fmt.Sprintf("%x", hwnd),
			MonitorID: mon,
			Title:     title,
			PID:       int(pid),
			Exe:       processBase(pid),
		},
		Rect: spec.Rect{
			X: int(rc.Left),
			Y: int(rc.Top),
			W: int(rc.Right - rc.Left),
			H: int(rc.Bottom - rc.Top),
		},
		Minimized:  iconic != 0,
		Foreground: hwnd == enumFg,
	})
	return 1
})

func listWindows() []spec.WindowInfo {
	enumMu.Lock()
	defer enumMu.Unlock()
	enumWins = nil
	enumFg, _, _ = procGetForegroundWindow.Call()
	procEnumWindows.Call(enumWindowsCB, 0)
	out := enumWins
	enumWins = nil
	return out
}

func windowTitle(hwnd uintptr) string {
	n, _, _ := procGetWindowTextLengthW.Call(hwnd)
	if n == 0 {
		return ""
	}
	buf := make([]uint16, n+1)
	procGetWindowTextW.Call(hwnd, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
	return windows.UTF16ToString(buf)
}

// Имя exe по pid не меняется: кэш с TTL избавляет от OpenProcess на каждое
// окно при каждом ListWindows (в observation это десятки открытий в секунду).
const procCacheTTL = 30 * time.Second

type procCacheEntry struct {
	exe string
	at  time.Time
}

var (
	procMu    sync.Mutex
	procCache = map[uint32]procCacheEntry{}
)

func processBase(pid uint32) string {
	if pid == 0 {
		return ""
	}
	now := time.Now()
	procMu.Lock()
	if e, ok := procCache[pid]; ok && now.Sub(e.at) < procCacheTTL {
		procMu.Unlock()
		return e.exe
	}
	procMu.Unlock()
	exe := queryProcessBase(pid)
	procMu.Lock()
	if len(procCache) > 512 {
		for k, e := range procCache {
			if now.Sub(e.at) >= procCacheTTL {
				delete(procCache, k)
			}
		}
	}
	procCache[pid] = procCacheEntry{exe: exe, at: now}
	procMu.Unlock()
	return exe
}

func queryProcessBase(pid uint32) string {
	h, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, pid)
	if err != nil {
		return ""
	}
	defer windows.CloseHandle(h)
	var buf [windows.MAX_PATH]uint16
	size := uint32(len(buf))
	if err := windows.QueryFullProcessImageName(h, 0, &buf[0], &size); err != nil {
		return ""
	}
	return filepath.Base(windows.UTF16ToString(buf[:size]))
}

// Поиск видимого owned-попапа (диалог, меню, тултип) того же процесса, что и
// цель. Раньше siblingVisible считал «вторым окном» любой видимый top-level
// того же pid — из-за этого Explorer/браузер с двумя окнами всегда сваливались
// в захват всего монитора.
var (
	enumPopPID   uint32
	enumPopSkip  uintptr
	enumPopFound bool
)

var enumPopupsCB = syscall.NewCallback(func(hwnd uintptr, _ uintptr) uintptr {
	if hwnd == enumPopSkip {
		return 1
	}
	vis, _, _ := procIsWindowVisible.Call(hwnd)
	if vis == 0 {
		return 1
	}
	iconic, _, _ := procIsIconic.Call(hwnd)
	if iconic != 0 {
		return 1
	}
	owner, _, _ := procGetWindow.Call(hwnd, gwOwner)
	if owner == 0 {
		return 1
	}
	var pid uint32
	procGetWindowThreadProcessId.Call(hwnd, uintptr(unsafe.Pointer(&pid)))
	if pid != enumPopPID {
		return 1
	}
	enumPopFound = true
	return 0
})

func popupVisible(t spec.Target) bool {
	if t.PID == 0 || t.WindowID == "" {
		return false
	}
	hwnd, err := parseHWND(t.WindowID)
	if err != nil {
		return false
	}
	enumMu.Lock()
	defer enumMu.Unlock()
	enumPopPID = uint32(t.PID)
	enumPopSkip = hwnd
	enumPopFound = false
	procEnumWindows.Call(enumPopupsCB, 0)
	return enumPopFound
}

var enumMonitorsCB = syscall.NewCallback(func(hmon uintptr, _ uintptr, _ uintptr, _ uintptr) uintptr {
	var mi monitorInfo
	mi.Size = uint32(unsafe.Sizeof(mi))
	ok, _, _ := procGetMonitorInfoW.Call(hmon, uintptr(unsafe.Pointer(&mi)))
	if ok == 0 {
		return 1
	}
	enumMons = append(enumMons, spec.MonitorInfo{
		ID: fmt.Sprintf("%x", hmon),
		Rect: spec.Rect{
			X: int(mi.Monitor.Left),
			Y: int(mi.Monitor.Top),
			W: int(mi.Monitor.Right - mi.Monitor.Left),
			H: int(mi.Monitor.Bottom - mi.Monitor.Top),
		},
		DPI:     monitorDPI(hmon),
		Primary: mi.Flags&1 != 0,
	})
	return 1
})

func listMonitors() []spec.MonitorInfo {
	enumMu.Lock()
	defer enumMu.Unlock()
	enumMons = nil
	procEnumDisplayMonitors.Call(0, 0, enumMonitorsCB, 0)
	out := enumMons
	enumMons = nil
	return out
}
