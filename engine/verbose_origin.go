package engine

import (
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
)

const maxVerboseStackFrames = 8

// captureCallOrigin inspects the active Go call stack to identify which plugin or subsystem
// triggered a permission check, along with a trimmed stack trace. It is only called when
// verbose logging or recording is active so normal permission checks pay zero overhead.
func captureCallOrigin() (string, []string) {
	var pcs [32]uintptr
	n := runtime.Callers(3, pcs[:])
	if n == 0 {
		return "", nil
	}
	frames := runtime.CallersFrames(pcs[:n])
	trace := make([]string, 0, maxVerboseStackFrames)
	origin := ""
	for {
		frame, more := frames.Next()
		fn := frame.Function
		if fn != "" && !isInternalVerboseFrame(fn) {
			if origin == "" {
				origin = deriveOriginFromFunc(fn)
			}
			file := filepath.Base(frame.File)
			if file == "." || file == "" {
				file = "unknown"
			}
			trace = append(trace, shortFuncName(fn)+" ("+file+":"+strconv.Itoa(frame.Line)+")")
			if len(trace) >= maxVerboseStackFrames {
				break
			}
		}
		if !more {
			break
		}
	}
	return origin, trace
}

func isInternalVerboseFrame(fn string) bool {
	return strings.HasPrefix(fn, "runtime.") ||
		strings.HasPrefix(fn, "reflect.") ||
		strings.HasPrefix(fn, "testing.") ||
		strings.HasPrefix(fn, "github.com/andreisugu/stonyperms-gate/engine.") ||
		strings.HasPrefix(fn, "github.com/andreisugu/stonyperms-gate/manager.") ||
		strings.HasPrefix(fn, "github.com/andreisugu/stonyperms-gate/api.")
}

func deriveOriginFromFunc(fn string) string {
	switch {
	case strings.HasPrefix(fn, "github.com/andreisugu/stonyperms-gate"):
		return "stonyperms"
	case strings.HasPrefix(fn, "go.minekube.com/gate"):
		return "gate"
	case strings.HasPrefix(fn, "go.minekube.com/brigodier"):
		return "gate-command"
	}
	parts := strings.Split(fn, "/")
	// For module paths like "github.com/org/plugin-name/pkg.Func", use "plugin-name".
	if len(parts) >= 3 && strings.Contains(parts[0], ".") {
		name := parts[2]
		if dot := strings.IndexByte(name, '.'); dot > 0 {
			return name[:dot]
		}
		return name
	}
	tail := parts[len(parts)-1]
	if dot := strings.IndexByte(tail, '.'); dot > 0 {
		return tail[:dot]
	}
	return tail
}

func shortFuncName(fn string) string {
	// Keep up to the last two path components so plugin/package + symbol stay readable.
	parts := strings.Split(fn, "/")
	if len(parts) <= 2 {
		return fn
	}
	return parts[len(parts)-2] + "/" + parts[len(parts)-1]
}
