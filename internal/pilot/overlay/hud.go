package overlay

// HUD is the always-on-top session indicator. Hidden HUD means no session.
type HUD interface {
	Show(text string) error
	Update(text string)
	Hide()
}

type nopHUD struct{}

func (nopHUD) Show(string) error { return nil }
func (nopHUD) Update(string)     {}
func (nopHUD) Hide()             {}

// Nop is a HUD that does nothing. Tests use it; production must use OS HUD.
func Nop() HUD { return nopHUD{} }
