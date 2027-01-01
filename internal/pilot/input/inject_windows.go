// Edited by nc.ai 1.3.12 on Papasha 2026-12-25 20:56:44
//go:build windows

package input

import (
	"fmt"
	"sync"
	"unicode/utf16"
	"unsafe"

	"golang.org/x/sys/windows"

	"notcursor.ai/app/internal/pilot/spec"
)

var (
	user32               = windows.NewLazySystemDLL("user32.dll")
	procSendInput        = user32.NewProc("SendInput")
	procGetSystemMetrics = user32.NewProc("GetSystemMetrics")
)

const (
	inputMouse             = 0
	inputKeyboard          = 1
	keyeventfKeyup         = 0x0002
	keyeventfUnicode       = 0x0004
	mouseeventfMove        = 0x0001
	mouseeventfLeftDown    = 0x0002
	mouseeventfLeftUp      = 0x0004
	mouseeventfRightDown   = 0x0008
	mouseeventfRightUp     = 0x0010
	mouseeventfMiddleDown  = 0x0020
	mouseeventfMiddleUp    = 0x0040
	mouseeventfXUp         = 0x0100
	mouseeventfWheel       = 0x0800
	mouseeventfAbsolute    = 0x8000
	mouseeventfVirtualDesk = 0x4000
	smXVirtualScreen       = 76
	smYVirtualScreen       = 77
	smCXVirtualScreen      = 78
	smCYVirtualScreen      = 79
	keyeventfExtended      = 0x0001
)

// KEYBDINPUT / MOUSEINPUT share a union; size matches Win64 INPUT (40 bytes).
type winInput struct {
	Type uint32
	_    uint32
	Data [32]byte
}

type winKeyboard struct {
	Vk        uint16
	Scan      uint16
	Flags     uint32
	Time      uint32
	ExtraInfo uintptr
}

type winMouse struct {
	Dx        int32
	Dy        int32
	MouseData uint32
	Flags     uint32
	Time      uint32
	ExtraInfo uintptr
}

// SysInjector releases every key and mouse button via SendInput.
type SysInjector struct {
	mu   sync.Mutex
	held []string
	btns []string
}

func NewSysInjector() *SysInjector { return &SysInjector{} }

func (s *SysInjector) HeldKeys() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]string, len(s.held))
	copy(out, s.held)
	return out
}

func (s *SysInjector) HeldButtons() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]string, len(s.btns))
	copy(out, s.btns)
	return out
}

// Apply executes one already-expanded Op via SendInput.
func (s *SysInjector) Apply(op spec.Op) error {
	switch op.Kind {
	case spec.OpWait, spec.OpFocus:
		return nil
	case spec.OpReleaseAll:
		return s.ReleaseAll()
	case spec.OpKeyDown, spec.OpKeyUp:
		vk, ok := VK(op.Key)
		if !ok {
			return fmt.Errorf("неизвестная клавиша %s", op.Key)
		}
		in := keyEvent(vk, op.Kind == spec.OpKeyUp)
		if err := sendInput([]winInput{in}); err != nil {
			return err
		}
		s.mu.Lock()
		if op.Kind == spec.OpKeyDown {
			s.held = addUnique(s.held, op.Key)
		} else {
			s.held = dropName(s.held, op.Key)
		}
		s.mu.Unlock()
		return nil
	case spec.OpMouseAbs:
		ax, ay := absCoord(op.X, op.Y)
		var in winInput
		in.Type = inputMouse
		ms := (*winMouse)(unsafe.Pointer(&in.Data[0]))
		ms.Dx, ms.Dy = ax, ay
		ms.Flags = mouseeventfMove | mouseeventfAbsolute | mouseeventfVirtualDesk
		return sendInput([]winInput{in})
	case spec.OpMouseRel:
		var in winInput
		in.Type = inputMouse
		ms := (*winMouse)(unsafe.Pointer(&in.Data[0]))
		ms.Dx, ms.Dy = int32(op.DX), int32(op.DY)
		ms.Flags = mouseeventfMove
		return sendInput([]winInput{in})
	case spec.OpMouseBtn:
		flag, err := btnFlag(op.Button, op.Down)
		if err != nil {
			return err
		}
		var in winInput
		in.Type = inputMouse
		ms := (*winMouse)(unsafe.Pointer(&in.Data[0]))
		ms.Flags = flag
		if err := sendInput([]winInput{in}); err != nil {
			return err
		}
		name := op.Button
		if name == "" {
			name = "left"
		}
		s.mu.Lock()
		if op.Down {
			s.btns = addUnique(s.btns, name)
		} else {
			s.btns = dropName(s.btns, name)
		}
		s.mu.Unlock()
		return nil
	case spec.OpWheel:
		var in winInput
		in.Type = inputMouse
		ms := (*winMouse)(unsafe.Pointer(&in.Data[0]))
		ms.MouseData = uint32(op.Wheel)
		ms.Flags = mouseeventfWheel
		return sendInput([]winInput{in})
	case spec.OpType:
		var batch []winInput
		for _, r := range op.Text {
			for _, u := range utf16.Encode([]rune{r}) {
				batch = append(batch, unicodeEvent(u, false), unicodeEvent(u, true))
			}
		}
		return sendInput(batch)
	default:
		return fmt.Errorf("неизвестный op %s", op.Kind)
	}
}

// ReleaseAll lifts the keys and mouse buttons Pilot itself is holding.
// Чужие (физически зажатые пользователем) клавиши не трогаем.
func (s *SysInjector) ReleaseAll() error {
	s.mu.Lock()
	held := append([]string(nil), s.held...)
	btns := append([]string(nil), s.btns...)
	s.held = nil
	s.btns = nil
	s.mu.Unlock()

	var batch []winInput
	for i := len(held) - 1; i >= 0; i-- {
		if vk, ok := VK(held[i]); ok {
			batch = append(batch, keyUp(vk))
		}
	}
	for _, b := range btns {
		if flag, err := btnFlag(b, false); err == nil {
			batch = append(batch, mouseUp(flag))
		}
	}
	if len(batch) == 0 {
		return nil
	}
	return sendInput(batch)
}

func keyUp(vk uint16) winInput {
	return keyEvent(vk, true)
}

func mouseUp(flag uint32) winInput {
	var in winInput
	in.Type = inputMouse
	ms := (*winMouse)(unsafe.Pointer(&in.Data[0]))
	ms.Flags = flag
	return in
}

// extendedVK — клавиши, которым нужен префикс 0xE0 (KEYEVENTF_EXTENDEDKEY):
// без него стрелки/Delete/Home/End/PageUp/PageDown часть приложений и игр
// (RawInput, numpad-раскладка) не видит или принимает за numpad.
var extendedVK = map[uint16]bool{
	0x21: true, 0x22: true, 0x23: true, 0x24: true, // page_up, page_down, end, home
	0x25: true, 0x26: true, 0x27: true, 0x28: true, // стрелки
	0x2D: true, 0x2E: true, // insert, delete
	0x5B: true, // meta (left win)
}

func keyEvent(vk uint16, up bool) winInput {
	var in winInput
	in.Type = inputKeyboard
	kb := (*winKeyboard)(unsafe.Pointer(&in.Data[0]))
	kb.Vk = vk
	if extendedVK[vk] {
		kb.Flags = keyeventfExtended
	}
	if up {
		kb.Flags |= keyeventfKeyup
	}
	return in
}

func unicodeEvent(u uint16, up bool) winInput {
	var in winInput
	in.Type = inputKeyboard
	kb := (*winKeyboard)(unsafe.Pointer(&in.Data[0]))
	kb.Scan = u
	kb.Flags = keyeventfUnicode
	if up {
		kb.Flags |= keyeventfKeyup
	}
	return in
}

func btnFlag(button string, down bool) (uint32, error) {
	switch button {
	case "", "left":
		if down {
			return mouseeventfLeftDown, nil
		}
		return mouseeventfLeftUp, nil
	case "right":
		if down {
			return mouseeventfRightDown, nil
		}
		return mouseeventfRightUp, nil
	case "middle":
		if down {
			return mouseeventfMiddleDown, nil
		}
		return mouseeventfMiddleUp, nil
	default:
		return 0, fmt.Errorf("неизвестная кнопка %s", button)
	}
}

func absCoord(x, y int) (int32, int32) {
	vx := metrics(smXVirtualScreen)
	vy := metrics(smYVirtualScreen)
	vw := metrics(smCXVirtualScreen)
	vh := metrics(smCYVirtualScreen)
	if vw < 2 {
		vw = 2
	}
	if vh < 2 {
		vh = 2
	}
	ax := int32((x - vx) * 65535 / (vw - 1))
	ay := int32((y - vy) * 65535 / (vh - 1))
	return ax, ay
}

func metrics(idx int) int {
	v, _, _ := procGetSystemMetrics.Call(uintptr(idx))
	return int(int32(v))
}

func addUnique(list []string, name string) []string {
	for _, v := range list {
		if v == name {
			return list
		}
	}
	return append(list, name)
}

func dropName(list []string, name string) []string {
	out := list[:0]
	for _, v := range list {
		if v != name {
			out = append(out, v)
		}
	}
	return out
}

func sendInput(batch []winInput) error {
	if len(batch) == 0 {
		return nil
	}
	n, _, err := procSendInput.Call(
		uintptr(len(batch)),
		uintptr(unsafe.Pointer(&batch[0])),
		unsafe.Sizeof(batch[0]),
	)
	if int(n) != len(batch) {
		if err != nil && err != windows.ERROR_SUCCESS {
			return err
		}
		return fmt.Errorf("SendInput: доставлено %d из %d событий (цель с правами выше?)", int(n), len(batch))
	}
	return nil
}
