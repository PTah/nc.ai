package input

import "strings"

// VK maps the Pilot key canon to a Windows virtual-key code.
func VK(name string) (uint16, bool) {
	n := strings.ToLower(strings.TrimSpace(name))
	if n == "" {
		return 0, false
	}
	if vk, ok := keyVK[n]; ok {
		return vk, true
	}
	return 0, false
}

var keyVK = map[string]uint16{
	"shift": 0x10, "ctrl": 0x11, "alt": 0x12, "meta": 0x5B,
	"esc": 0x1B, "tab": 0x09, "enter": 0x0D, "space": 0x20,
	"backspace": 0x08, "delete": 0x2E, "insert": 0x2D,
	"home": 0x24, "end": 0x23, "page_up": 0x21, "page_down": 0x22,
	"arrow_left": 0x25, "arrow_up": 0x26, "arrow_right": 0x27, "arrow_down": 0x28,
	"caps_lock": 0x14,
}

func init() {
	for i := 0; i < 26; i++ {
		keyVK["key_"+string(rune('a'+i))] = uint16(0x41 + i)
	}
	for i := 0; i <= 9; i++ {
		keyVK["digit_"+string(rune('0'+i))] = uint16(0x30 + i)
	}
	for i := 1; i <= 12; i++ {
		name := "f" + itoa(i)
		keyVK[name] = uint16(0x6F + i)
	}
}

func itoa(n int) string {
	if n < 10 {
		return string(rune('0' + n))
	}
	return "1" + string(rune('0'+n-10))
}
