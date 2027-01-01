package capture

import "notcursor.ai/app/internal/pilot/spec"

// Capturer lists targets and grabs raw pixels. JPEG is not used here.
type Capturer interface {
	Lister
	Grab(t spec.Target) (spec.Frame, error)
	Focus(t spec.Target) error
}

// OSCapturer uses the platform backend.
type OSCapturer struct {
	OSLister
}

func (OSCapturer) Grab(t spec.Target) (spec.Frame, error) { return grab(t) }
func (OSCapturer) Focus(t spec.Target) error              { return focus(t) }
