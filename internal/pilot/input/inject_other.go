//go:build !windows

package input

import "notcursor.ai/app/internal/pilot/spec"

// SysInjector on non-Windows is a no-op until the platform layer lands.
type SysInjector struct{}

func NewSysInjector() *SysInjector { return &SysInjector{} }

func (s *SysInjector) Apply(spec.Op) error   { return nil }
func (s *SysInjector) ReleaseAll() error     { return nil }
func (s *SysInjector) HeldKeys() []string    { return nil }
func (s *SysInjector) HeldButtons() []string { return nil }
