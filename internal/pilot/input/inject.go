package input

import "notcursor.ai/app/internal/pilot/spec"

// Injector is the only path that may synthesize HID events.
type Injector interface {
	Apply(op spec.Op) error
	ReleaseAll() error
	HeldKeys() []string
	HeldButtons() []string
}

// nopInjector is used in tests and on unsupported OS.
type nopInjector struct{}

func (nopInjector) Apply(spec.Op) error   { return nil }
func (nopInjector) ReleaseAll() error     { return nil }
func (nopInjector) HeldKeys() []string    { return nil }
func (nopInjector) HeldButtons() []string { return nil }

// Nop returns an injector that records nothing. ReleaseAll is still a no-op success.
func Nop() Injector { return nopInjector{} }
