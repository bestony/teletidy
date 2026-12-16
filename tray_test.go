package main

import (
	"testing"

	"teletidy/internal/app"
)

func TestFormatTrayTitle(t *testing.T) {
	cases := []struct {
		name string
		in   app.TaskProgress
		want string
	}{
		{
			name: "idle",
			in:   app.TaskProgress{Running: false, Done: 2, Total: 5},
			want: "",
		},
		{
			name: "running_without_wait",
			in:   app.TaskProgress{Running: true, Done: 3, Total: 10},
			want: "3/10",
		},
		{
			name: "running_with_wait",
			in:   app.TaskProgress{Running: true, Done: 3, Total: 10, WaitSeconds: 18, FloodWait: true},
			want: "3/10 · 18s",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := formatTrayTitle(tc.in); got != tc.want {
				t.Fatalf("formatTrayTitle(%+v) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}

func TestFormatTrayTooltip(t *testing.T) {
	if got := formatTrayTooltip(app.TaskProgress{Running: false}); got != appName {
		t.Fatalf("idle tooltip = %q, want %q", got, appName)
	}
	got := formatTrayTooltip(app.TaskProgress{
		Running:    true,
		Done:       2,
		Total:      5,
		StatusText: "Channels (2/5): News · FLOOD_WAIT 12s",
	})
	want := "TeleTidy — Channels (2/5): News · FLOOD_WAIT 12s"
	if got != want {
		t.Fatalf("running tooltip = %q, want %q", got, want)
	}
}

func TestTrayMenuIncludesCheckForUpdates(t *testing.T) {
	checked := false
	ctrl := newDesktopController(nil, nil, func() { checked = true }, nil, nil)
	menu := ctrl.buildMenuLocked()
	var found bool
	for _, item := range menu.Items() {
		if item.ID == "tray-check-updates" {
			found = true
			if item.Click == nil {
				t.Fatalf("tray-check-updates menu item has nil Click handler")
			}
			item.Click(item, nil)
			break
		}
	}
	if !found {
		t.Fatalf("expected tray-check-updates item in tray menu")
	}
	if !checked {
		t.Fatalf("expected clicking tray-check-updates to invoke onCheckUpdates callback")
	}
}
