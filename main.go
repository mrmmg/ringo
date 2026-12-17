package main

import (
	"embed"
	"log/slog"
	"path/filepath"

	"context"
	"log"
	"os"
	"runtime"
	"time"

	"github.com/example/softphone/internal/autostart"
	"github.com/example/softphone/internal/calls"
	"github.com/example/softphone/internal/engine"
	"github.com/example/softphone/internal/engine/gosip"
	"github.com/example/softphone/internal/logging"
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

	level := new(slog.LevelVar)
	defer logging.Setup(dir, level)()
	slog.Info("ringo starting", "version", Version, "os", runtime.GOOS, "arch", runtime.GOARCH)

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
			slog.Error("audio unavailable, calls will be silent", "err", err)
		} else {
			audio = au
			gs.SetAudio(au)
		}
		eng = gs
	}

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

	callsvc := NewCallService(mgr, mock, accounts.Active)
	app = application.New(application.Options{
		Name:        "Ringo",
		Description: "Ringo SIP softphone",
		Services: []application.Service{
			application.NewService(callsvc),
			application.NewService(accounts),
			application.NewService(settings),
			application.NewService(NewUpdateService()),
			application.NewService(NewStoreService(dir)),
			application.NewService(ringer),
			application.NewService(NewSyncService(settings)),
			application.NewService(notif),
			application.NewService(&AppService{desktop: desktop}),
		},
		// A second launch focuses the running instance instead of starting another.
		SingleInstance: &application.SingleInstanceOptions{
			UniqueID: "com.example.ringo",
			OnSecondInstanceLaunch: func(d application.SecondInstanceData) {
				desktop.ShowMain()
				// A tel:/sip: link clicked while we are already running.
				go dialWhenReady(accounts, callsvc, dialTarget(d.Args))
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
		Title:  "Ringo",
		// Tall, phone-like window (same as the openvpn-wails app) so it takes little screen space.
		Width:     440,
		Height:    820,
		MinWidth:  420,
		MinHeight: 560,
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
	// Click-to-dial: the OS starts us with the link when no instance is running.
	go dialWhenReady(accounts, callsvc, dialTarget(os.Args[1:]))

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

// dialWhenReady places a click-to-dial call once the active account is
// registered: the OS can start us with the link before SIP is up.
func dialWhenReady(accts *AccountService, svc *CallService, target string) {
	if target == "" {
		return
	}
	for i := 0; i < 50; i++ {
		if id := accts.Active(); id != "" && accts.Statuses()[id].State == "ok" {
			break
		}
		time.Sleep(200 * time.Millisecond)
	}
	if _, err := svc.Dial(target); err != nil {
		slog.Warn("click-to-dial failed", "target", target, "err", err)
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
	gs.SetNAT(c.Network.Stun, c.Network.Dscp)
	gs.SetAudioProcessing(c.NoiseSuppression, c.Agc)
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
