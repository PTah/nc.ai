//go:build !windows

package overlay

// WinHUD stub so NewOSHUD compiles. Show fails closed: no HUD, no session.
type WinHUD struct{}

func NewWinHUD(onStop func()) *WinHUD { return &WinHUD{} }

func (h *WinHUD) Show(string) error { return errNoHUD{} }
func (h *WinHUD) Update(string)     {}
func (h *WinHUD) Hide()             {}

type errNoHUD struct{}

func (errNoHUD) Error() string { return "HUD на этой ОС ещё не подключён" }
