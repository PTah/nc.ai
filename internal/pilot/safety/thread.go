package safety

import "runtime"

func runtimeLock() { runtime.LockOSThread() }
