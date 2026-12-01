package ui

import (
	"github.com/golang-gui/goui/gui"
	"github.com/golang-gui/goui/layout"
	"github.com/golang-gui/goui/theme/modern"
	"github.com/golang-gui/goui/ui"
)

// profilesView renders the registered Audible device profiles.
func (s *appState) profilesView(app ui.App) ui.View {
	var body ui.View
	if len(s.profiles) == 0 {
		body = surface(
			ui.VBox(
				ui.VBox().MainWeight(1),
				ui.Label("No Audible profiles registered").Style("section-title"),
				ui.Label("Register a device profile to connect your Audible library.").
					WrapMode(gui.WrapWordChar).Style(modern.MutedText),
				ui.HBox(
					ui.Button().
						Content(ui.Label("Register Device…").Style(modern.PrimaryContent)).
						Style(modern.Primary).
						OnClick(func() {
							s.onboarding.step = 0
							s.onboarding.completed = false
							s.activeView = viewDashboard
							app.RequestUpdate()
						}),
				).Padding(6),
				ui.VBox().MainWeight(1),
			).Spacing(8).Padding(24).CrossAlign(layout.CrossCenter),
		).Style(modern.Card).MainWeight(1)
	} else {
		rows := make([]ui.View, 0, len(s.profiles))
		for i, p := range s.profiles {
			idx := i
			name := p.DeviceInfo.Name
			if name == "" {
				name = p.CustomerInfo.AccountID
			}
			subtitle := "Account " + p.CustomerInfo.AccountID
			if p.Region != "" {
				subtitle += " · Region " + string(p.Region)
			}
			isActive := idx == s.activeProfile
			action := ui.Button("Select").Style(modern.Flat).OnClick(func() {
				s.activeProfile = idx
				s.setStatus("Switched active profile to "+name+".", statusSuccess)
				app.RequestUpdate()
			})
			if isActive {
				action = ui.Button("Active").Enabled(false)
			}

			rows = append(rows, surface(
				ui.HBox(
					ui.VBox(
						ui.Label(name).Style("item-title"),
						ui.Label(subtitle).Style(modern.MutedText),
					).Spacing(2).MainWeight(1),
					action,
				).Spacing(12).Padding(12).CrossAlign(layout.CrossCenter),
			).Style("file-row"))
		}

		body = surface(
			ui.VBox(
				ui.HBox(
					ui.Label("Registered Profiles").Style("section-title"),
					ui.HBox().MainWeight(1),
					ui.Button("Register Another…").OnClick(func() {
						s.onboarding.step = 0
						s.onboarding.completed = false
						s.activeView = viewDashboard
						app.RequestUpdate()
					}),
				).CrossAlign(layout.CrossCenter),
				ui.ScrollView(
					ui.VBox(rows...).Spacing(8).Padding(2).CrossAlign(layout.CrossStretch),
				).Direction(ui.ScrollVertical).MainWeight(1),
			).Spacing(12).Padding(18).CrossAlign(layout.CrossStretch),
		).Style(modern.Card).MainWeight(1)
	}

	footer := ui.HBox(
		ui.HBox().MainWeight(1),
		ui.Button().
			Content(ui.Label("Back to Dashboard").Style(modern.PrimaryContent)).
			Style(modern.Primary).
			OnClick(func() {
				s.activeView = viewDashboard
				app.RequestUpdate()
			}),
	)

	return ui.VBox(
		body,
		footer,
	).Spacing(14).MainWeight(1).CrossAlign(layout.CrossStretch)
}
