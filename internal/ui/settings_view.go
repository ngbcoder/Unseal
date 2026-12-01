package ui

import (
	"github.com/golang-gui/goui/gui"
	"github.com/golang-gui/goui/layout"
	"github.com/golang-gui/goui/theme/modern"
	"github.com/golang-gui/goui/ui"
	wui "github.com/golang-gui/goui/widgets/ui"

	"github.com/ngbcoder/Unseal/internal/config"
)

// settingsView renders the card-based Settings page.
func (s *appState) settingsView(app ui.App) ui.View {
	dlDir := s.settings.Download.DownloadDirectory()
	expDir := s.settings.Export.ExportDirectory()
	exportToAax := s.settings.Export.ExportToAax()
	exportEnabled := exportToAax != nil && *exportToAax

	qualityIdx := int(s.settings.Download.DownloadQuality())
	if qualityIdx < 0 || qualityIdx > int(config.QualityExtreme) {
		qualityIdx = int(config.QualityHigh)
	}

	downloadCard := surface(
		ui.VBox(
			ui.Label("Download").Style("section-title"),
			ui.Label("Configure audio quality, library sync, and where downloaded audiobooks are stored.").
				WrapMode(gui.WrapWordChar).Style(modern.MutedText),
			ui.VBox(
				ui.Label("Download quality").Style("item-title"),
				wui.DropDown(s.qualityModel).
					Selected(qualityIdx).
					OnSelected(func(idx int) {
						if idx >= 0 && idx <= int(config.QualityExtreme) {
							s.settings.Download.SetDownloadQuality(config.DownloadQuality(idx))
							s.setStatus("Download quality updated.", statusSuccess)
							app.RequestUpdate()
						}
					}),
			).Spacing(6).CrossAlign(layout.CrossStretch),
			ui.VBox(
				ui.Label("Download directory").Style("item-title"),
				ui.HBox(
					ui.TextInput().
						Text(dlDir).
						Placeholder("(not set)").
						OnText(func(v string) {
							s.settings.Download.SetDownloadDirectory(v)
						}).MainWeight(1),
					ui.Button("Browse…").OnClick(func() {
						s.pickDirectory(app, "Choose download directory", func(path string) {
							s.settings.Download.SetDownloadDirectory(path)
							s.setStatus("Download directory updated.", statusSuccess)
						})
					}),
					ui.Button("Clear").Style(modern.Flat).Enabled(dlDir != "").OnClick(func() {
						s.settings.Download.SetDownloadDirectory("")
						app.RequestUpdate()
					}),
				).Spacing(8),
			).Spacing(6).CrossAlign(layout.CrossStretch),
			wui.Switch("Sync library automatically on startup").
				Checked(s.settings.Download.AutoUpdateLibrary()).
				OnChange(func(v bool) {
					s.settings.Download.SetAutoUpdateLibrary(v)
					app.RequestUpdate()
				}),
			wui.Switch("Keep encrypted .aaxc files after decryption").
				Checked(s.settings.Download.KeepEncryptedFiles()).
				OnChange(func(v bool) {
					s.settings.Download.SetKeepEncryptedFiles(v)
					app.RequestUpdate()
				}),
		).Spacing(12).Padding(18).CrossAlign(layout.CrossStretch),
	).Style(modern.Card)

	exportCard := surface(
		ui.VBox(
			ui.Label("Export").Style("section-title"),
			ui.Label("Exporting writes an .aax file plus sidecar JSON for AAX Audio Converter.").
				WrapMode(gui.WrapWordChar).Style(modern.MutedText),
			wui.Switch("Export decrypted books to .aax + sidecars").
				Checked(exportEnabled).
				OnChange(func(v bool) {
					val := v
					s.settings.Export.SetExportToAax(&val)
					s.setStatus("Export preference updated.", statusSuccess)
					app.RequestUpdate()
				}),
			ui.VBox(
				ui.Label("Export directory").Style("item-title"),
				ui.HBox(
					ui.TextInput().
						Text(expDir).
						Placeholder("(not set)").
						OnText(func(v string) {
							s.settings.Export.SetExportDirectory(v)
						}).MainWeight(1),
					ui.Button("Browse…").OnClick(func() {
						s.pickDirectory(app, "Choose export directory", func(path string) {
							s.settings.Export.SetExportDirectory(path)
							s.setStatus("Export directory updated.", statusSuccess)
						})
					}),
					ui.Button("Clear").Style(modern.Flat).Enabled(expDir != "").OnClick(func() {
						s.settings.Export.SetExportDirectory("")
						app.RequestUpdate()
					}),
				).Spacing(8),
			).Spacing(6).CrossAlign(layout.CrossStretch),
		).Spacing(12).Padding(18).CrossAlign(layout.CrossStretch),
	).Style(modern.Card)

	securityCard := surface(
		ui.VBox(
			ui.Label("Security").Style("section-title"),
			wui.Switch("Encrypt stored device credentials").
				Checked(s.settings.Config.EncryptConfiguration()).
				OnChange(func(v bool) {
					s.settings.Config.SetEncryptConfiguration(v)
					app.RequestUpdate()
				}),
		).Spacing(12).Padding(18).CrossAlign(layout.CrossStretch),
	).Style(modern.Card)

	scroll := ui.ScrollView(
		ui.VBox(
			downloadCard,
			exportCard,
			securityCard,
		).Spacing(16).Padding(4).CrossAlign(layout.CrossStretch),
	).Direction(ui.ScrollVertical).MainWeight(1)

	footer := ui.HBox(
		ui.HBox().MainWeight(1),
		ui.Button().
			Content(ui.Label("Done").Style(modern.PrimaryContent)).
			Style(modern.Primary).
			OnClick(func() {
				s.saveSettings()
				s.activeView = viewDashboard
				app.RequestUpdate()
			}),
	)

	return ui.VBox(
		scroll,
		footer,
	).Spacing(14).MainWeight(1).CrossAlign(layout.CrossStretch)
}
