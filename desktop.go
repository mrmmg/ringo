package main

import (
	"fmt"
	"sync"

	"github.com/example/softphone/internal/autostart"
	"github.com/example/softphone/internal/calls"
	"github.com/example/softphone/internal/engine"
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
	"github.com/wailsapp/wails/v3/pkg/services/notifications"
)

const (
	popupW, popupH = 460, 340
	popupName      = "incoming"
	mainName       = "main"
)

// Desktop owns the extra windows, tray, notifications and lifecycle behaviour.
type Desktop struct {
	app      *application.App
	main     *application.WebviewWindow
	settings *SettingsService
	notif    *notifications.NotificationService
	queue    popupQueue

	tray   *application.SystemTray
	status *application.MenuItem
	dnd    *application.MenuItem

	mu       sync.Mutex
	quitting bool
	missed   int
	regState string
	who      string
}

func NewDesktop(settings *SettingsService, notif *notifications.NotificationService) *Desktop {
	return &Desktop{settings: settings, notif: notif}
}

func (d *Desktop) isQuitting() bool { d.mu.Lock(); defer d.mu.Unlock(); return d.quitting }

// Quit really exits (the close button only hides to the tray when configured).
func (d *Desktop) Quit() {
	d.mu.Lock()
	d.quitting = true
	d.mu.Unlock()
	d.app.Quit()
}

func (d *Desktop) ShowMain() {
	if d.main == nil {
		return
	}
	d.main.Show()
	d.main.UnMinimise()
	d.main.Focus()
}

// attach is called once the app and main window exist.
func (d *Desktop) attach(app *application.App, main *application.WebviewWindow) {
	d.app, d.main = app, main
	// Close button hides to the tray when the setting is on and a tray exists.
	main.RegisterHook(events.Common.WindowClosing, func(e *application.WindowEvent) {
		if d.isQuitting() || !d.settings.current().CloseToTray || d.tray == nil {
			return
		}
		e.Cancel()
		main.Hide()
	})
	d.buildTray()
	if d.notif != nil {
		go func() { _, _ = d.notif.RequestNotificationAuthorization() }()
	}
}

func (d *Desktop) buildTray() {
	d.tray = d.app.SystemTray.New()
	d.tray.SetIcon(appIconPNG)
	d.tray.SetTooltip("Ringo")
	menu := d.app.NewMenu()
	menu.Add("Show").OnClick(func(*application.Context) { d.ShowMain() })
	d.status = menu.Add("No account").SetEnabled(false)
	d.dnd = menu.AddCheckbox("Do not disturb", d.settings.current().Dnd)
	d.dnd.OnClick(func(*application.Context) { d.setDND(d.dnd.Checked()) })
	menu.AddSeparator()
	menu.Add("Quit").OnClick(func(*application.Context) { d.Quit() })
	d.tray.SetMenu(menu)
	d.tray.OnClick(func() { d.toggleMain() })
}

func (d *Desktop) toggleMain() {
	if d.main.IsVisible() && !d.main.IsMinimised() {
		d.main.Hide()
		return
	}
	d.ShowMain()
}

func (d *Desktop) setDND(on bool) {
	cur := d.settings.current()
	cur.Dnd = on
	_, _ = d.settings.Save(cur)
	d.app.Event.Emit("settings:changed", on)
}

// UpdateTray refreshes the tooltip/status from registration state, DND, forwarding and missed calls.
func (d *Desktop) UpdateTray(regState, who string) {
	if d.tray == nil {
		return
	}
	d.mu.Lock()
	d.regState, d.who = regState, who
	missed := d.missed
	d.mu.Unlock()
	cur := d.settings.current()
	label := map[string]string{"ok": "Connected", "registering": "Connecting", "failed": "Not connected", "disabled": "Disabled", "": "No account"}[regState]
	if who != "" {
		label = who + " · " + label
	}
	d.status.SetLabel(label)
	d.dnd.SetChecked(cur.Dnd)
	tip := "Ringo — " + label
	if cur.Dnd {
		tip += " · Do not disturb"
	}
	if cur.Forwarding.Mode != "off" && cur.Forwarding.Target != "" {
		tip += " · Forwarding to " + cur.Forwarding.Target
	}
	if missed > 0 {
		tip += fmt.Sprintf(" · %d missed", missed)
	}
	d.tray.SetTooltip(tip)
}

// Refresh re-renders the tray from the last known registration state.
func (d *Desktop) Refresh() {
	d.mu.Lock()
	st, who := d.regState, d.who
	d.mu.Unlock()
	d.UpdateTray(st, who)
}

func (d *Desktop) ClearMissed() {
	d.mu.Lock()
	d.missed = 0
	d.mu.Unlock()
	d.Refresh()
}

// OnCallState opens/closes the incoming popup and notifies; wired from the call sink.
func (d *Desktop) OnCallState(c calls.Call) {
	if c.State == calls.RingingIn {
		if d.queue.add(c.ID) {
			d.showIncoming(c)
		}
		return
	}
	d.dismiss(c.ID)
}

func (d *Desktop) OnCallEnded(c calls.Call) {
	d.dismiss(c.ID)
	if c.Result == calls.ResultMissed {
		d.mu.Lock()
		d.missed++
		d.mu.Unlock()
		d.Refresh()
		if d.settings.current().MissedNotify {
			d.notify("missed-"+string(c.ID), "Missed call", c.Remote)
		}
	}
}

func (d *Desktop) dismiss(id engine.CallID) {
	if d.queue.remove(id) {
		d.closePopup()
	}
}

func (d *Desktop) notify(id, title, body string) {
	if d.notif == nil {
		return
	}
	go func() {
		_ = d.notif.SendNotification(notifications.NotificationOptions{ID: id, Title: title, Body: body})
	}()
}

func (d *Desktop) closePopup() {
	if w, ok := d.app.Window.GetByName(popupName); ok {
		w.Close()
	}
}

// showIncoming opens the always-on-top popup, or falls back to an OS notification.
func (d *Desktop) showIncoming(c calls.Call) {
	cur := d.settings.current()
	if cur.Dnd {
		return // the manager rejects the call; no popup, no noise
	}
	focused := d.mainFocused()
	if !cur.Popup || focused {
		// The in-app incoming card is visible when the main window has focus; otherwise notify.
		if !focused {
			d.notify("incoming-"+string(c.ID), "Incoming call", c.Remote)
		}
		return
	}
	if _, exists := d.app.Window.GetByName(popupName); exists {
		return
	}
	x, y := d.popupPosition()
	d.app.Window.NewWithOptions(application.WebviewWindowOptions{
		Name: popupName, Title: "Incoming call", URL: "/#/incoming",
		Width: popupW, Height: popupH, X: x, Y: y, InitialPosition: application.WindowXY,
		Frameless: true, AlwaysOnTop: true, DisableResize: true,
		Windows:          application.WindowsWindow{HiddenOnTaskbar: true}, // other OSes: frameless always-on-top windows are not listed
		BackgroundColour: application.NewRGB(242, 244, 248),
	})
}

// mainFocused reports whether the user can see the in-app incoming card. A window
// hidden to the tray can keep a stale "active" flag (GTK never clears it for an
// unmapped surface), so visibility is checked as well as focus.
func (d *Desktop) mainFocused() bool {
	return d.main.IsVisible() && !d.main.IsMinimised() && d.main.IsFocused()
}

// popupPosition puts the popup top-right of the primary screen (cursor-screen lookup is OS-specific).
func (d *Desktop) popupPosition() (int, int) {
	scr := d.app.Screen.GetPrimary()
	if scr == nil {
		return 100, 100
	}
	return placeTopRight(scr.WorkArea.X, scr.WorkArea.Y, scr.WorkArea.Width, popupW, 16)
}

// ApplyLifecycle applies autostart; errors are returned to the UI (e.g. running via go run).
func ApplyLifecycle(c Settings) error { return autostart.Set(c.Autostart) }
