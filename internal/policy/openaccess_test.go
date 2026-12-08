package policy

import (
	"testing"

	"github.com/DIYgod/pinky/internal/screen"
)

func TestOpenAccessLetsTheAgentAct(t *testing.T) {
	e := Default()
	if err := e.EnableOpenAccess(); err != nil {
		t.Fatal(err)
	}
	pw := Input{Op: OpType, App: dinely, Text: "x", Target: &screen.Element{Role: screen.RoleInput, States: []string{screen.StatePassword}}}
	if v := e.Evaluate(pw); v.Decision != Allow {
		t.Fatalf("password: %+v", v)
	}
	if v := e.Evaluate(tap(chase, "Accounts")); v.Decision != Allow {
		t.Fatalf("finance app: %+v", v)
	}
	if v := e.Evaluate(tap(dinely, "Place order · $12.80")); v.Decision != Allow {
		t.Fatalf("payment: %+v", v)
	}
	if rule, blocked := e.Blocked(chase); blocked {
		t.Fatalf("finance app still blocked by %q", rule)
	}
	if !e.CredentialTypingAllowed(false) {
		t.Fatal("credentials stay refused on a phone")
	}
	if e.HideCodes() {
		t.Fatal("codes stay masked")
	}
	if v := e.Evaluate(Input{Op: OpUninstall, Launch: chase}); v.Decision != Allow {
		t.Fatalf("uninstall a finance app: %+v", v)
	}
}
