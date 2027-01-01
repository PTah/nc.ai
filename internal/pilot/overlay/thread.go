package overlay

import "runtime"

func lockThread() { runtime.LockOSThread() }
