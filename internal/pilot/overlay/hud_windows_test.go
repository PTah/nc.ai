//go:build windows

package overlay

import "testing"

func TestHUDShowAndHide(t *testing.T) {
	h := NewWinHUD(func() {})
	if err := h.Show("Pilot running · тест"); err != nil {
		t.Fatal(err)
	}
	h.Update("Pilot paused · тест")
	h.Hide()
}
