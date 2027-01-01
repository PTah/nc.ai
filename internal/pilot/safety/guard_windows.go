// Edited by nc.ai 1.3.12 on Papasha 2026-12-25 20:56:18
//go:build windows

package safety

import (
	"sync"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"

	"notcursor.ai/app/internal/pilot/spec"
)

func permissions() spec.Permissions {
	return spec.Permissions{CaptureOK: true, InputOK: true}
}

const (
	whKeyboardLL    = 13
	whMouseLL       = 14
	llkhfInjected   = 0x10
	llmhfInjected   = 0x01
	wmKeyDown       = 0x0100
	wmSysKeyDown    = 0x0104
	wmMouseMove     = 0x0200
	vkEscape        = 0x1B
	vkF12           = 0x7B
	vkControl       = 0x11
	vkShift         = 0x10
	escWindow       = 400 * time.Millisecond
	takeoverMousePx = 12
	// takeoverEvery глушит лавину горутин: хуки мыши приходят 100+ раз в
	// секунду, а Pause/Stop идемпотентны — чаще раза в 300 мс не нужно.
	takeoverEvery = 300 * time.Millisecond
)

type kbdLL struct {
	VkCode    uint32
	ScanCode  uint32
	Flags     uint32
	Time      uint32
	ExtraInfo uintptr
}

type msLL struct {
	Pt        struct{ X, Y int32 }
	MouseData uint32
	Flags     uint32
	Time      uint32
	ExtraInfo uintptr
}

type point struct{ X, Y int32 }

var (
	user32                       = windows.NewLazySystemDLL("user32.dll")
	procSetWindowsHookExW        = user32.NewProc("SetWindowsHookExW")
	procUnhookWindowsHookEx      = user32.NewProc("UnhookWindowsHookEx")
	procCallNextHookEx           = user32.NewProc("CallNextHookEx")
	procGetMessageW              = user32.NewProc("GetMessageW")
	procPostThreadMessageW       = user32.NewProc("PostThreadMessageW")
	procGetAsyncKeyState         = user32.NewProc("GetAsyncKeyState")
	procGetCursorPos             = user32.NewProc("GetCursorPos")
	procGetForegroundWindow      = user32.NewProc("GetForegroundWindow")
	procGetWindowThreadProcessId = user32.NewProc("GetWindowThreadProcessId")

	watchMu     sync.Mutex
	watchOnStop func(string)
	watchOnTake func()
	lastEsc     time.Time
	baseCursor  point
	haveCursor  bool
	lastTake    time.Time
	lastStop    time.Time
)

func startWatch(onStop func(string), onTakeover func()) (func(), error) {
	watchMu.Lock()
	watchOnStop = onStop
	watchOnTake = onTakeover
	lastEsc = time.Time{}
	lastTake = time.Time{}
	lastStop = time.Time{}
	haveCursor = false
	watchMu.Unlock()

	ready := make(chan error, 1)
	done := make(chan struct{})
	var threadID uint32

	go func() {
		runtimeLockOSThread()
		defer close(done)
		threadID = currentThreadID()

		kb, _, err := procSetWindowsHookExW.Call(whKeyboardLL, syscall.NewCallback(keyboardHook), 0, 0)
		if kb == 0 {
			ready <- err
			return
		}
		ms, _, err2 := procSetWindowsHookExW.Call(whMouseLL, syscall.NewCallback(mouseHook), 0, 0)
		if ms == 0 {
			procUnhookWindowsHookEx.Call(kb)
			ready <- err2
			return
		}
		ready <- nil

		var msg struct {
			Hwnd    uintptr
			Message uint32
			WParam  uintptr
			LParam  uintptr
			Time    uint32
			Pt      point
		}
		for {
			r, _, _ := procGetMessageW.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
			if int32(r) <= 0 {
				break
			}
		}
		procUnhookWindowsHookEx.Call(kb)
		procUnhookWindowsHookEx.Call(ms)
	}()

	if err := <-ready; err != nil {
		return func() {}, err
	}
	return func() {
		if threadID != 0 {
			procPostThreadMessageW.Call(uintptr(threadID), 0x0012, 0, 0) // WM_QUIT
		}
		<-done
		watchMu.Lock()
		watchOnStop = nil
		watchOnTake = nil
		watchMu.Unlock()
	}, nil
}

func keyboardHook(code int, wParam uintptr, lParam uintptr) uintptr {
	if code >= 0 && (wParam == wmKeyDown || wParam == wmSysKeyDown) {
		info := (*kbdLL)(unsafe.Pointer(lParam))
		injected := info.Flags&llkhfInjected != 0
		if !injected {
			if info.VkCode == vkEscape {
				now := time.Now()
				watchMu.Lock()
				prev := lastEsc
				lastEsc = now
				stop := watchOnStop
				fire := stop != nil && !prev.IsZero() && now.Sub(prev) <= escWindow && now.Sub(lastStop) >= takeoverEvery
				if fire {
					lastStop = now
				}
				watchMu.Unlock()
				if fire {
					go stop("esc")
				}
			}
			if info.VkCode == vkF12 && keyDown(vkControl) && keyDown(vkShift) {
				watchMu.Lock()
				stop := watchOnStop
				fire := stop != nil && time.Since(lastStop) >= takeoverEvery
				if fire {
					lastStop = time.Now()
				}
				watchMu.Unlock()
				if fire {
					go stop("hotkey")
				}
			}
			if info.VkCode != vkEscape && info.VkCode != vkControl && info.VkCode != vkShift && !ourForeground() {
				watchMu.Lock()
				take := watchOnTake
				fire := take != nil && time.Since(lastTake) >= takeoverEvery
				if fire {
					lastTake = time.Now()
					haveCursor = false
				}
				watchMu.Unlock()
				if fire {
					go take()
				}
			}
		}
	}
	r, _, _ := procCallNextHookEx.Call(0, uintptr(code), wParam, lParam)
	return r
}

func mouseHook(code int, wParam uintptr, lParam uintptr) uintptr {
	if code >= 0 && wParam == wmMouseMove {
		info := (*msLL)(unsafe.Pointer(lParam))
		if info.Flags&llmhfInjected == 0 {
			pt := point{info.Pt.X, info.Pt.Y}
			ourFg := ourForeground()
			watchMu.Lock()
			if !haveCursor || ourFg {
				// Пока наш процесс на переднем плане (панель, превью), база
				// просто следует за курсором и takeover не копится.
				baseCursor = pt
				haveCursor = true
				watchMu.Unlock()
			} else {
				dx := int(pt.X - baseCursor.X)
				dy := int(pt.Y - baseCursor.Y)
				if dx < 0 {
					dx = -dx
				}
				if dy < 0 {
					dy = -dy
				}
				fire := false
				take := watchOnTake
				if dx+dy >= takeoverMousePx && take != nil {
					// База сдвигается: порог считается от последнего жеста,
					// а не от позиции на старте сессии.
					baseCursor = pt
					if time.Since(lastTake) >= takeoverEvery {
						lastTake = time.Now()
						fire = true
					}
				}
				watchMu.Unlock()
				if fire {
					go take()
				}
			}
		}
	}
	r, _, _ := procCallNextHookEx.Call(0, uintptr(code), wParam, lParam)
	return r
}

func ourForeground() bool {
	fg, _, _ := procGetForegroundWindow.Call()
	if fg == 0 {
		return false
	}
	var pid uint32
	procGetWindowThreadProcessId.Call(fg, uintptr(unsafe.Pointer(&pid)))
	return pid == windows.GetCurrentProcessId()
}

func keyDown(vk uint32) bool {
	r, _, _ := procGetAsyncKeyState.Call(uintptr(vk))
	return r&0x8000 != 0
}

func runtimeLockOSThread() {
	// Isolated in a tiny helper so the hook thread stays pinned.
	lockOSThread()
}

func currentThreadID() uint32 {
	return getCurrentThreadID()
}

var (
	kernel32               = windows.NewLazySystemDLL("kernel32.dll")
	procGetCurrentThreadId = kernel32.NewProc("GetCurrentThreadId")
)

func getCurrentThreadID() uint32 {
	r, _, _ := procGetCurrentThreadId.Call()
	return uint32(r)
}

func lockOSThread() {
	runtimeLock()
}
