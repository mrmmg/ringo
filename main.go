package main

import (
	"embed"
	"log/slog"
	"path/filepath"

	"context"
	"log"
	"os"
	"time"

	"github.com/example/softphone/internal/autostart"
	"github.com/example/softphone/internal/calls"
	"github.com/example/softphone/internal/engine"
	"github.com/example/softphone/internal/engine/gosip"
	"github.com/example/softphone/internal/media"
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/services/notifications"
)

// Wails uses Go's `embed` package to embed the frontend files into the binary.
// Any files in the frontend/dist folder will be embedded into the binary and
// made available to the frontend.
// See https://pkg.go.dev/embed for more information.

//go:embed all:frontend/dist
var assets embed.FS

// main function serves as the application's entry point. It initializes the application, creates a window,
// and starts a goroutine that emits a time-based event every second. It subsequently runs the application and
// logs any error that might occur.
func main() {

	// Create a new Wails application by providing the necessary options.
	// Variables 'Name' and 'Description' are for application metadata.
	// 'Assets' configures the asset server with the 'FS' variable pointing to the frontend files.
	// 'Bind' is a list of Go struct instances. The frontend has access to the methods of these instances.
	// 'Mac' options tailor the application when running an macOS.
	// SOFTPHONE_MOCK=1 runs the UI against the simulator (no PBX needed).
	dir, err := os.UserConfigDir()
	if err != nil {
		log.Fatal(err)
	}
	dir = filepath.Join(dir, "softphone")
	if err := os.MkdirAll(filepath.Join(dir, "logs"), 0o700); err != nil {
		log.Fatal(err)
	}

	var eng engine.SipEngine
	var mock *engine.MockEngine
	var audio *media.Audio
	var gs *gosip.Engine
	if os.Getenv("SOFTPHONE_MOCK") != "" {
		mock = engine.NewMock()
		eng = mock
	} else {
		gs = gosip.New()
		if au, err := media.NewAudio(); err != nil {
			log.Printf("audio unavailable, calls will be silent: %v", err)
		} else {
			audio = au
			gs.SetAudio(au)
		}
		eng = gs
	}

	level := new(slog.LevelVar)
	var settings *SettingsService
	var desktop *Desktop
	settings = NewSettingsService(dir, level, func(c Settings) error {
		applySettings(gs, c)
		if desktop != nil {
			desktop.Refresh()
		}
		return ApplyLifecycle(c)
	})
	applySettings(gs, settings.current()) // saved settings take effect before the engine starts
	if err := eng.Start(context.Background()); err != nil {
		log.Fatalf("SIP engine failed to start: %v", err)
	}

	var app *application.App
	appFn := func() *application.App { return app }
	accounts, err := NewAccountService(eng, appFn)
	if err != nil {
		log.Fatal(err)
	}
	ringer := NewAudioService(audio, dir, settings)
	notif := notifications.New()
	desktop = NewDesktop(settings, notif)
	mgr := calls.NewManager(eng, lazySink{func() eventSink { return eventSink{app: app, ringer: ringer, desktop: desktop} }})
	go mgr.Run(context.Background())

	app = application.New(application.Options{
		Name:        "softphone",
		Description: "SIP softphone",
		Services: []application.Service{
			application.NewService(NewCallService(mgr, mock, accounts.Active)),
			application.NewService(accounts),
			application.NewService(settings),
			application.NewService(NewStoreService(dir)),
			application.NewService(ringer),
			application.NewService(NewSyncService(settings)),
			application.NewService(notif),
			application.NewService(&AppService{desktop: desktop}),
		},
		// A second launch focuses the running instance instead of starting another.
		SingleInstance: &application.SingleInstanceOptions{
			UniqueID: "com.example.softphone",
			OnSecondInstanceLaunch: func(application.SecondInstanceData) {
				desktop.ShowMain()
			},
		},
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},
	})

	// Create a new window with the necessary options.
	// 'Title' is the title of the window.
	// 'Mac' options tailor the window when running on macOS.
	// 'BackgroundColour' is the background colour of the window.
	// 'URL' is the URL that will be loaded into the webview.
	startHidden := hasArg(autostart.Arg) && settings.current().StartMinimized
	mainWin := app.Window.NewWithOptions(application.WebviewWindowOptions{
		Name:   mainName,
		Hidden: startHidden, // autostart + "start minimized": live in the tray
		Title:  "Softphone",
		// Window sized to the golden ratio (1000 / 618 ≈ 1.618).
		Width:     1040,
		Height:    680,
		MinWidth:  880,
		MinHeight: 600,
		Mac: application.MacWindow{
			InvisibleTitleBarHeight: 50,
			Backdrop:                application.MacBackdropTranslucent,
			TitleBar:                application.MacTitleBarHiddenInset,
		},
		BackgroundColour: application.NewRGB(242, 244, 248),
		URL:              "/",
	})

	desktop.attach(app, mainWin)
	accounts.onStatus = desktop.UpdateTray
	accounts.start(context.Background())
	// Apply "start on login" once at startup so the OS entry matches the saved setting.
	if err := ApplyLifecycle(settings.current()); err != nil {
		log.Printf("autostart: %v", err)
	}
	desktop.Refresh()

	// Run the application. This blocks until the application has been exited.
	err = app.Run()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = eng.Stop(ctx) // hang up calls and unregister before exiting
	if audio != nil {
		audio.Close()
	}

	// If an error occurred while running the application, log it and exit.
	if err != nil {
		log.Fatal(err)
	}
}

// lazySink resolves the app after it is constructed (the manager is built first).
type lazySink struct{ get func() eventSink }

func (l lazySink) CallState(c calls.Call) { l.get().CallState(c) }
func (l lazySink) CallEnded(c calls.Call) { l.get().CallEnded(c) }

// applySettings pushes engine-related settings down. gs is nil in mock mode.
func applySettings(gs *gosip.Engine, c Settings) {
	if gs == nil {
		return
	}
	gs.SetForwarding(c.Forwarding.Mode, c.Forwarding.Target, c.Forwarding.Seconds)
	gs.SetNetwork(c.Network.SipPort, c.Network.RtpMin, c.Network.RtpMax)
	gs.SetBehavior(c.Dnd, c.DndCode, c.CallWaiting, c.AutoAnswer)
	in, out := c.InputDevice, c.OutputDevice
	_ = gs.SetAudioDevices(context.Background(), &in, &out)
}

func hasArg(a string) bool {
	for _, x := range os.Args[1:] {
		if x == a {
			return true
		}
	}
	return false
}
