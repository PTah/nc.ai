package pilot

import "runtime"

func platformSupported() bool {
	return runtime.GOOS == "windows"
}
