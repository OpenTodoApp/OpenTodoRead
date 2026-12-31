package observe

import (
	"fmt"
	"path"
	"runtime"
	"strings"
)

// Safely does work that reads what strangers wrote, and makes a fault in it an error: one feed or page that Read trips on
// fails alone, instead of ending the server and, being due again, ending it at every start. The error says where the
// fault is, never the value, which may hold data.
func Safely(do func() error) (err error) {
	defer func() {
		if recover() != nil {
			err = fmt.Errorf("a fault in Read, at %s", faultAt())
		}
	}()
	return do()
}

// faultAt is the first place outside the runtime under the panic being recovered.
func faultAt() string {
	pcs := make([]uintptr, 64)
	frames := runtime.CallersFrames(pcs[:runtime.Callers(1, pcs)])
	under := false
	for {
		f, more := frames.Next()
		switch {
		case f.Function == "runtime.gopanic":
			under = true
		case under && !strings.HasPrefix(f.Function, "runtime."):
			return fmt.Sprintf("%s:%d", path.Join(path.Base(path.Dir(f.File)), path.Base(f.File)), f.Line)
		}
		if !more {
			return "an unknown place"
		}
	}
}
