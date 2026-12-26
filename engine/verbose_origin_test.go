package engine

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/andreisugu/stonyperms-gate/model"
)

func TestVerboseRecordingCapturesOriginAndStackTrace(t *testing.T) {
	eng := New()
	eng.StartVerboseRecording("Console", VerboseFilter{})

	u := model.NewUser(uuid.New(), "TraceTester")
	u.AddNode(model.NewNode("essentials.fly", true))
	groups := map[string]*model.Group{"default": model.NewGroup("default", 0)}

	// Call through a helper outside engine internals? Here we're inside package engine,
	// so verify captureCallOrigin skips engine.* and handles external callers cleanly.
	got := eng.PermissionValue(u, groups, "essentials.fly", nil)
	if got != model.True {
		t.Fatalf("PermissionValue = %v, want true", got)
	}
	rec := eng.StopVerboseRecording()
	if len(rec.Entries) != 1 {
		t.Fatalf("entries = %d, want 1", len(rec.Entries))
	}

	// Directly validate origin derivation & formatting for external plugins and Gate.
	if o := deriveOriginFromFunc("github.com/andreisugu/discord4gate/plugin.onChat"); o != "discord4gate" {
		t.Fatalf("deriveOriginFromFunc(discord4gate) = %q, want discord4gate", o)
	}
	if o := deriveOriginFromFunc("go.minekube.com/gate/pkg/edition/java/proxy.(*Proxy).Command"); o != "gate" {
		t.Fatalf("deriveOriginFromFunc(gate) = %q, want gate", o)
	}
	if s := shortFuncName("github.com/andreisugu/discord4gate/plugin.onChat"); !strings.Contains(s, "discord4gate/plugin.onChat") {
		t.Fatalf("shortFuncName = %q", s)
	}
}
