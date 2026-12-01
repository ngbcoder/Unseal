package ui

import (
	"testing"

	"github.com/ngbcoder/Unseal/internal/audible"
	"github.com/ngbcoder/Unseal/internal/config"
)

func TestThemeModeCycle(t *testing.T) {
	m := ThemeSystem
	if m.String() != "System" {
		t.Errorf("ThemeSystem = %q", m.String())
	}
	m = m.Next()
	if m != ThemeLight || m.String() != "Light" {
		t.Errorf("after 1st Next = %v (%q)", m, m.String())
	}
	m = m.Next()
	if m != ThemeDark || m.String() != "Dark" {
		t.Errorf("after 2nd Next = %v (%q)", m, m.String())
	}
	m = m.Next()
	if m != ThemeSystem {
		t.Errorf("after 3rd Next = %v, want ThemeSystem", m)
	}
}

func TestQualityLabel(t *testing.T) {
	cases := []struct {
		q    config.DownloadQuality
		want string
	}{
		{config.QualityLow, "Low"},
		{config.QualityNormal, "Normal"},
		{config.QualityHigh, "High"},
		{config.QualityExtreme, "Extreme"},
	}
	for _, tc := range cases {
		if got := qualityLabel(tc.q); got != tc.want {
			t.Errorf("qualityLabel(%v) = %q, want %q", tc.q, got, tc.want)
		}
	}
}

func TestActiveProfileName(t *testing.T) {
	s := &appState{}
	if got := s.activeProfileName(); got != "No profile selected" {
		t.Errorf("empty profiles = %q", got)
	}

	p := &audible.Profile{}
	p.DeviceInfo.Name = "My Phone"
	s.onRegistered(p)
	if got := s.activeProfileName(); got != "My Phone" {
		t.Errorf("registered profile = %q, want My Phone", got)
	}
}
