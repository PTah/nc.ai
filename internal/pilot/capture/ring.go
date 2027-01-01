package capture

import (
	"sync"

	"notcursor.ai/app/internal/pilot/spec"
)

// Ring keeps the latest raw frames. Old slots are overwritten.
type Ring struct {
	mu          sync.Mutex
	buf         []spec.Frame
	next        int
	n           int
	seq         uint64
	blackStreak int
}

func NewRing(capacity int) *Ring {
	if capacity < 1 {
		capacity = 1
	}
	return &Ring{buf: make([]spec.Frame, capacity)}
}

func RingCap(mode spec.Mode) int {
	if mode == spec.ModeRealtime {
		return 16
	}
	return 4
}

// Push stores a copy of the model-size frame and assigns Seq.
func (r *Ring) Push(f spec.Frame) spec.Frame {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.seq++
	f.Seq = r.seq
	if f.Pix != nil {
		f.Pix = append([]byte(nil), f.Pix...)
	}
	r.buf[r.next] = f
	r.next = (r.next + 1) % len(r.buf)
	if r.n < len(r.buf) {
		r.n++
	}
	if f.Black {
		r.blackStreak++
	} else {
		r.blackStreak = 0
	}
	return f
}

func (r *Ring) Latest() (spec.Frame, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.n == 0 {
		return spec.Frame{}, false
	}
	i := r.next - 1
	if i < 0 {
		i = len(r.buf) - 1
	}
	return cloneFrame(r.buf[i]), true
}

func (r *Ring) LatestN(n int) []spec.Frame {
	r.mu.Lock()
	defer r.mu.Unlock()
	if n > r.n {
		n = r.n
	}
	if n <= 0 {
		return nil
	}
	out := make([]spec.Frame, 0, n)
	for k := 0; k < n; k++ {
		i := r.next - 1 - k
		for i < 0 {
			i += len(r.buf)
		}
		out = append(out, cloneFrame(r.buf[i]))
	}
	return out
}

func (r *Ring) BlackStreak() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.blackStreak
}

func (r *Ring) Reset() {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.buf = make([]spec.Frame, len(r.buf))
	r.next, r.n, r.seq, r.blackStreak = 0, 0, 0, 0
}

func cloneFrame(f spec.Frame) spec.Frame {
	if f.Pix != nil {
		f.Pix = append([]byte(nil), f.Pix...)
	}
	if f.HeldKeys != nil {
		f.HeldKeys = append([]string(nil), f.HeldKeys...)
	}
	if f.HeldBtns != nil {
		f.HeldBtns = append([]string(nil), f.HeldBtns...)
	}
	return f
}
