package tests

import (
	"testing"

	"github.com/veltylabs/alert_manager/ui"
	"webtyp.com/router"
	"webtyp.com/router/loopback"
	"webtyp.com/view"
)

func TestUIScreens_Valid(t *testing.T) {
	r := newRig(t, nil)
	var caller router.Caller = loopback.WithTenant(testTenant, r.m)
	caller = view.NewRecords().Caller(caller)

	screens := ui.Screens(caller)

	if len(screens) != 1 {
		t.Fatalf("expected 1 root screen, got %d", len(screens))
	}

	root := screens[0]
	if err := root.Validate(); err != nil {
		t.Errorf("root screen validation failed: %v", err)
	}

	if root.ID != ui.ID {
		t.Errorf("root ID mismatch: got %s, want %s", root.ID, ui.ID)
	}

	if len(root.Children) != 6 {
		t.Fatalf("expected 6 children, got %d", len(root.Children))
	}

	for _, c := range root.Children {
		if err := c.Validate(); err != nil {
			t.Errorf("child %s validation failed: %v", c.ID, err)
		}
		if c.Permission == "" {
			t.Errorf("child %s lacks a Permission", c.ID)
		}
	}
}
