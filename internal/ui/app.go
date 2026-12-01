package ui

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"runtime"

	"github.com/golang-gui/goui/gui"
	"github.com/golang-gui/goui/layout"
	"github.com/golang-gui/goui/theme/modern"
	"github.com/golang-gui/goui/ui"
	"github.com/golang-gui/goui/widgets"
	wui "github.com/golang-gui/goui/widgets/ui"

	"github.com/ngbcoder/Unseal/internal/audible"
	"github.com/ngbcoder/Unseal/internal/config"
	"github.com/ngbcoder/Unseal/internal/paths"
)

// AppID is the stable application identity.
const AppID = "com.audiamus.unseal"

type activePage int

const (
	viewDashboard activePage = iota
	viewSettings
	viewProfiles
)

type statusKind int

const (
	statusInfo statusKind = iota
	statusSuccess
	statusWarning
	statusError
)

type queueItem struct {
	title  string
	author string
	status string
}

// appState holds the durable state of the application.
type appState struct {
	onboarding    *onboardingState
	profiles      []*audible.Profile
	activeProfile int
	store         *config.Store
	settings      *config.UserSettings
	qualityModel  *gui.SliceListModel[widgets.DropDownItem]

	activeView  activePage
	themeMode   ThemeMode
	queue       []queueItem
	running     bool
	dlProgress  float32
	decProgress float32
	expProgress float32
	status      string
	statusKind  statusKind
}

func newAppState() *appState {
	var store *config.Store
	var cfg *config.UserSettings
	if layoutPaths, err := paths.Resolve(); err == nil {
		exePath, _ := os.Executable()
		exeDir := ""
		if exePath != "" {
			exeDir = filepath.Dir(exePath)
		}
		store = config.NewStore(layoutPaths.Settings, exeDir)
		if loaded, err := store.LoadUser(); err == nil && loaded != nil {
			cfg = loaded
		}
	}
	if cfg == nil {
		cfg = config.NewUserSettings()
	}

	s := &appState{
		onboarding: newOnboardingState(cfg),
		store:      store,
		settings:   cfg,
		qualityModel: gui.NewSliceListModel([]widgets.DropDownItem{
			{Text: "Low"},
			{Text: "Normal"},
			{Text: "High"},
			{Text: "Extreme"},
		}),
		status:     "Ready",
		statusKind: statusInfo,
	}
	return s
}

// Run starts the desktop application.
//
// It must be called from main, never from a background goroutine.
func Run() error {
	state := newAppState()

	err := ui.Run(AppID, func(app ui.App) ui.RootView {
		// The region is detected from the system on the first frame, once
		// the interface language is available.
		state.onboarding.detectRegion(app)

		var content ui.View
		if state.onboarding.needsOnboarding() {
			content = wizardView(state.onboarding, app, state.onRegistered)
		} else {
			content = mainView(app, state)
		}

		return ui.Root().
			StyleSheet(state.buildSheet(app.Settings())).
			Windows(
				ui.Window("main").
					Title("Unseal").
					Chrome(ui.WindowChromeNative).
					Size(1120, 760).
					MinSize(780, 560).
					Center(true).
					Content(content),
			)
	})
	if err != nil {
		if runtime.GOOS == "linux" && os.Getenv("DISPLAY") == "" {
			err = fmt.Errorf("%w (X11 DISPLAY is not set; on Wayland ensure XWayland is running and DISPLAY is exported)", err)
		}
		log.Printf("unseal: %v", err)
	}
	return err
}

// onRegistered is called when a device registration succeeds.
func (s *appState) onRegistered(p *audible.Profile) {
	s.profiles = append(s.profiles, p)
	s.activeProfile = len(s.profiles) - 1
	if s.onboarding != nil && s.onboarding.step == 0 {
		s.onboarding.step = 1
	}
}

func (s *appState) setStatus(msg string, kind statusKind) {
	s.status = msg
	s.statusKind = kind
}

func (s *appState) saveSettings() {
	if s.store != nil && s.settings != nil {
		_ = s.store.SaveUser(s.settings)
	}
}

func (s *appState) activeProfileName() string {
	if len(s.profiles) == 0 || s.activeProfile < 0 || s.activeProfile >= len(s.profiles) {
		return "No profile selected"
	}
	p := s.profiles[s.activeProfile]
	name := p.DeviceInfo.Name
	if name == "" {
		name = p.CustomerInfo.AccountID
	}
	return name
}

func (s *appState) pickDirectory(app ui.App, title string, onPicked func(string)) {
	app.FileDialog().OpenDirectory(ui.DialogOptions{Title: title}, func(accesses []ui.FileAccess, err error) {
		if err != nil || len(accesses) == 0 {
			return
		}
		path, err := accesses[0].LocalPath()
		accesses[0].Close()
		if err != nil || path == "" {
			return
		}
		if onPicked != nil {
			onPicked(path)
		}
		app.RequestUpdate()
	})
}

// mainView is the content of the main window.
func mainView(app ui.App, state *appState) ui.View {
	var body ui.View
	switch state.activeView {
	case viewSettings:
		body = state.settingsView(app)
	case viewProfiles:
		body = state.profilesView(app)
	default:
		body = state.dashboardView(app)
	}

	return ui.VBox(
		state.headerView(app),
		body,
	).Spacing(16).Padding(20).CrossAlign(layout.CrossStretch)
}

func (s *appState) headerView(app ui.App) ui.View {
	profileBadge := s.activeProfileName()
	profileStyle := modern.MutedText
	if len(s.profiles) > 0 {
		profileStyle = modern.Success
	}

	profilesLabel := "Profiles"
	if s.activeView == viewProfiles {
		profilesLabel = "Dashboard"
	}
	settingsLabel := "Settings"
	if s.activeView == viewSettings {
		settingsLabel = "Dashboard"
	}

	return ui.HBox(
		ui.VBox(
			ui.Label("Unseal").Style("app-title"),
			ui.Label("Audible library downloader & decrypter").Style(modern.MutedText),
		).Spacing(2),
		ui.HBox().MainWeight(1),
		surface(
			ui.HBox(
				ui.Label(profileBadge).Style(profileStyle),
			).Padding(6),
		).Style("pill"),
		ui.Button("Theme: "+s.themeMode.String()).Style(modern.Flat).OnClick(func() {
			s.themeMode = s.themeMode.Next()
			app.RequestUpdate()
		}),
		ui.Button(profilesLabel).Style(modern.Flat).Enabled(!s.running).OnClick(func() {
			if s.activeView == viewProfiles {
				s.activeView = viewDashboard
			} else {
				s.activeView = viewProfiles
			}
			app.RequestUpdate()
		}),
		ui.Button(settingsLabel).Enabled(!s.running).OnClick(func() {
			if s.activeView == viewSettings {
				s.activeView = viewDashboard
			} else {
				s.activeView = viewSettings
			}
			app.RequestUpdate()
		}),
	).Spacing(10).CrossAlign(layout.CrossCenter)
}

func (s *appState) dashboardView(app ui.App) ui.View {
	return ui.VBox(
		s.summaryRow(app),
		s.downloadQueueView(app),
		s.progressCard(app),
	).Spacing(14).MainWeight(1).CrossAlign(layout.CrossStretch)
}

func (s *appState) summaryRow(app ui.App) ui.View {
	dlDir := s.settings.Download.DownloadDirectory()
	if dlDir == "" {
		dlDir = "(not set)"
	}
	expDir := s.settings.Export.ExportDirectory()
	if expDir == "" {
		expDir = "(not set)"
	}
	expFormat := ".m4b only"
	if v := s.settings.Export.ExportToAax(); v != nil && *v {
		expFormat = ".aax + sidecars"
	}

	profileCard := surface(
		ui.VBox(
			ui.HBox(
				ui.Label("Profile").Style("section-title"),
				ui.HBox().MainWeight(1),
				ui.Button("Manage…").Style(modern.Flat).OnClick(func() {
					s.activeView = viewProfiles
					app.RequestUpdate()
				}),
			).CrossAlign(layout.CrossCenter),
			ui.Label(s.activeProfileName()).Style("item-title"),
			ui.Label(fmt.Sprintf("%d registered device(s)", len(s.profiles))).Style(modern.MutedText),
		).Spacing(6).Padding(14).CrossAlign(layout.CrossStretch),
	).Style(modern.Card).MainWeight(1)

	downloadCard := surface(
		ui.VBox(
			ui.HBox(
				ui.Label("Download").Style("section-title"),
				ui.HBox().MainWeight(1),
				ui.Button("Configure…").Style(modern.Flat).OnClick(func() {
					s.activeView = viewSettings
					app.RequestUpdate()
				}),
			).CrossAlign(layout.CrossCenter),
			ui.Label("Quality: "+qualityLabel(s.settings.Download.DownloadQuality())).Style("item-title"),
			ui.Label("Folder: "+dlDir).Style(modern.MutedText).WrapMode(gui.WrapWordChar),
		).Spacing(6).Padding(14).CrossAlign(layout.CrossStretch),
	).Style(modern.Card).MainWeight(1)

	exportCard := surface(
		ui.VBox(
			ui.HBox(
				ui.Label("Export").Style("section-title"),
				ui.HBox().MainWeight(1),
				ui.Button("Configure…").Style(modern.Flat).OnClick(func() {
					s.activeView = viewSettings
					app.RequestUpdate()
				}),
			).CrossAlign(layout.CrossCenter),
			ui.Label("Format: "+expFormat).Style("item-title"),
			ui.Label("Folder: "+expDir).Style(modern.MutedText).WrapMode(gui.WrapWordChar),
		).Spacing(6).Padding(14).CrossAlign(layout.CrossStretch),
	).Style(modern.Card).MainWeight(1)

	return ui.HBox(
		profileCard,
		downloadCard,
		exportCard,
	).Spacing(12).CrossAlign(layout.CrossStretch)
}

func (s *appState) downloadQueueView(app ui.App) ui.View {
	header := ui.HBox(
		ui.Label(fmt.Sprintf("Download queue (%d)", len(s.queue))).Style("section-title"),
		ui.HBox().MainWeight(1),
		ui.Button("Clear").Style(modern.Flat).Enabled(len(s.queue) > 0 && !s.running).OnClick(func() {
			s.queue = nil
			s.setStatus("Queue cleared.", statusInfo)
			app.RequestUpdate()
		}),
	).CrossAlign(layout.CrossCenter)

	var body ui.View
	if len(s.queue) == 0 {
		body = ui.VBox(
			ui.VBox().MainWeight(1),
			ui.Label("No items staged for download").Style("item-title"),
			ui.Label("Register a profile and configure your download folder to sync titles.").
				WrapMode(gui.WrapWordChar).Style(modern.MutedText),
			ui.VBox().MainWeight(1),
		).Spacing(6).Padding(20).CrossAlign(layout.CrossCenter).MainWeight(1)
	} else {
		rows := make([]ui.View, 0, len(s.queue))
		for i, item := range s.queue {
			idx := i
			rows = append(rows, surface(
				ui.HBox(
					ui.VBox(
						ui.Label(item.title).Style("item-title"),
						ui.Label(item.author).Style(modern.MutedText),
					).Spacing(2).MainWeight(1),
					ui.Label(item.status).Style(modern.MutedText),
					ui.Button("×").Style(modern.Flat).Enabled(!s.running).OnClick(func() {
						s.queue = append(s.queue[:idx], s.queue[idx+1:]...)
						app.RequestUpdate()
					}),
				).Spacing(10).Padding(10).CrossAlign(layout.CrossCenter),
			).Style("file-row"))
		}
		body = ui.ScrollView(
			ui.VBox(rows...).Spacing(8).Padding(2).CrossAlign(layout.CrossStretch),
		).Direction(ui.ScrollVertical).MainWeight(1)
	}

	return surface(
		ui.VBox(
			header,
			body,
		).Spacing(12).Padding(16).CrossAlign(layout.CrossStretch),
	).Style(modern.Card).MainWeight(1)
}

func (s *appState) progressCard(app ui.App) ui.View {
	statusStyle := modern.MutedText
	switch s.statusKind {
	case statusSuccess:
		statusStyle = modern.Success
	case statusWarning:
		statusStyle = modern.Warning
	case statusError:
		statusStyle = modern.Error
	}

	return surface(
		ui.VBox(
			progressBarRow("Download", s.dlProgress),
			progressBarRow("Decrypt", s.decProgress),
			progressBarRow("Export", s.expProgress),
			ui.HBox(
				ui.Label(s.status).WrapMode(gui.WrapWordChar).Style(statusStyle).MainWeight(1),
				ui.Button("Abort").Style(modern.Flat).Enabled(s.running).OnClick(func() {
					s.running = false
					s.setStatus("Aborted.", statusWarning)
					app.RequestUpdate()
				}),
				ui.Button().
					Content(ui.Label("Run").Style(modern.PrimaryContent)).
					Style(modern.Primary).
					Enabled(len(s.queue) > 0 && !s.running).
					OnClick(func() {
						s.setStatus("Nothing staged to run.", statusInfo)
						app.RequestUpdate()
					}),
			).Spacing(10).CrossAlign(layout.CrossCenter),
		).Spacing(10).Padding(16).CrossAlign(layout.CrossStretch),
	).Style(modern.Card)
}

func progressBarRow(label string, value float32) ui.View {
	return ui.HBox(
		ui.Label(label).Style("item-title").MinWidth(76),
		wui.ProgressBar(value).Shape(wui.ProgressLinear).Thickness(6).MainWeight(1),
		ui.Label(fmt.Sprintf("%3.0f%%", value*100)).Style(modern.MutedText).MinWidth(42),
	).Spacing(10).CrossAlign(layout.CrossCenter)
}

func qualityLabel(q config.DownloadQuality) string {
	switch q {
	case config.QualityLow:
		return "Low"
	case config.QualityNormal:
		return "Normal"
	case config.QualityExtreme:
		return "Extreme"
	default:
		return "High"
	}
}
