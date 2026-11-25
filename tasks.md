# SIP Softphone: Implementation Plan (`tasks.md`)

A cross-platform desktop SIP softphone with a Persian-first (RTL) and English (LTR) UI.
This file is the single source of work for the implementation. Read it fully before writing code.

---

## 0. Inputs and how to use them

You are given:

1. This file (`tasks.md`), placed in the repository root.
2. The design package (zip), extracted to `design/` in the repository root:
   - `design/README.md`: summary of design and technical decisions.
   - `design/tokens.css`: design tokens (light and dark). Source of truth for color, spacing, radius, type scale.
   - `design/project/canvas.json`: layout and page index of the design canvas.
   - `design/project/*.dc.html`: one file per designed screen or component sheet.

Suggested repository layout:

```
repo/
  tasks.md
  design/                  # extracted zip, reference only, never imported by the app
  main.go                  # Wails entry point
  internal/                # Go backend packages
  frontend/                # Vue 3 frontend
  sidecars/                # baresip build scripts and binaries (per target triple)
  resources/ringtones/     # bundled ringtones
```

### Design file map

| File | Page in canvas | What it is | Implement as |
|---|---|---|---|
| `Command.dc.html` | 1 · Initial designs | **Chosen design.** Home screen: command field, dialpad popover, recents, quick access, tabs | Home view |
| `Recents.dc.html` | 2 · Command expanded | Recents list, filters, detail panel | Recents view |
| `Contact.dc.html` | 2 | Contact list and detail | Contacts view |
| `Settings.dc.html` | 2 | Settings with Account, Audio, Appearance sections (partial) | Settings view (must be extended, see T-110) |
| `Incoming.dc.html` | 2 | Incoming call popup, 460×340 | Separate always-on-top window |
| `Call.dc.html` | 2 | Active call screen | In-call view |
| `Colors.dc.html`, `ColorsDark.dc.html` | 3 · Color and components | Token swatches | Reference for tokens |
| `Foundations.dc.html` | 3 | Type scale, spacing, radius, rules | Reference for Tailwind theme |
| `CompActions.dc.html`, `CompData.dc.html` | 3 | Component specs with suggested names | Reference for the Vue component library |
| `Main.dc.html`, `Compact.dc.html` | 1 | Rejected explorations | Do not implement. `Compact` is only the source of the dark theme values |

### How to read a `.dc.html` file

They are plain HTML with a tiny template syntax. Translate as follows:

| In the design file | In Vue |
|---|---|
| `<sc-for list="{{items}}" as="x">` | `v-for="x in items"` |
| `<sc-if value="{{cond}}">` | `v-if="cond"` |
| `{{ x.name }}` | `{{ x.name }}` |
| `onClick="{{fn}}"` | `@click="fn"` |
| inline `style="..."` with hex colors | Tailwind utilities that map to tokens (never raw hex) |
| `renderVals()` in the `<script>` block | Mock data only. Replace with real stores |
| `$preview` width/height | Size of the design frame, not a window constraint |

Rules that always apply:

- Never hard-code a hex color. Use tokens. If a color is missing, add a token and note it in the PR.
- Artboards are frames without OS chrome. Use the native title bar in v1.
- The sample names, numbers, and times in the design are fake.
- Where the design shows something this plan defers (see "Scope"), hide that control in v1 instead of shipping a dead button.

---

## 1. Scope

### Product goals

- Fastest possible path to place a call: type a name or number, press Enter.
- Dialpad, contacts, recent calls with status, and app settings.
- Minimal, modern UI that follows the supplied design.
- Works with an **Issabel** (Asterisk) PBX over **UDP** (no WSS, no WebRTC).

### Platforms

| Platform | Phase |
|---|---|
| Windows 10/11 | v1 |
| Linux (x64; deb, AppImage, rpm) | v1 |
| macOS (Apple Silicon and Intel) | v1 |
| Android | Phase 2 (after v1 ships). Architecture must not block it. Wails has no mobile target, so this needs a separate shell (see T-200) |

### v1 features

- Multiple SIP accounts; one **active** account chosen by the user (default shown on screen). All enabled accounts stay registered and can receive calls.
- Outgoing and incoming calls: answer, reject, hang up, hold, mute, DTMF, blind transfer, call waiting.
- Call history stored locally.
- System tray. Closing or minimizing hides to tray.
- Incoming call popup window with caller details and Answer / Decline, even when the app is in the tray.
- Contacts: CRUD, favorites (quick access), CSV import (add-only), remote CSV sync (add-only).
- Settings modeled on Zoiper: accounts, audio devices and processing, ringtones, behavior, network, call forwarding, appearance (language, theme), advanced.
- Multiple ringtones (bundled set plus user files).
- Languages: Persian (RTL) and English (LTR). Themes: light, dark, system.

### Deferred (not in v1)

Attended transfer, conference, call recording, BLF/presence (the design shows presence dots; hide them until implemented), video, IM, Android build, deep links (`tel:` / `sip:`), push-based wake-up.

---

## 2. Locked decisions

| # | Decision |
|---|---|
| D1 | **Wails** (Go) backend, **v3 preferred** because the plan needs several windows and a system tray; the exact version is confirmed by the T-000 spike. **Vue 3** (Composition API, `<script setup>`, TypeScript) frontend. **Tailwind CSS** with a custom theme built from `design/tokens.css`. |
| D2 | SIP/RTP is **not** done in the webview (no JsSIP or SIP.js; browsers cannot do raw UDP). The SIP engine lives in the Go side. |
| D3 | Desktop SIP engine: **baresip as a sidecar**, controlled through its `ctrl_tcp` module (JSON over netstring frames). It sits behind a Go interface `SipEngine` so it can be replaced by an embedded library on Android later. |
| D4 | One **active account** for display and default outgoing calls. **All enabled accounts register** and ring. |
| D5 | Incoming calls use a **custom frameless always-on-top window** (the `Incoming` design), not only an OS notification. An OS notification is a fallback only. |
| D6 | Call forwarding is **client-side** (answer an incoming INVITE with a redirect, per account). It works only while the app is running. |
| D7 | Storage: **SQLite** for data (`modernc.org/sqlite`, pure Go, no cgo), **OS keyring** for SIP passwords and remote-sync secrets (`go-keyring`). |
| D8 | i18n: `vue-i18n`, locales `fa` and `en`. Layout uses logical Tailwind utilities (`ms-*`, `me-*`, `ps-*`, `pe-*`, `start-*`, `end-*`, `text-start`), never left/right, so RTL and LTR share one code path. |
| D9 | Fonts are bundled locally (Vazirmatn via `@fontsource/vazirmatn`), no CDN calls. |
| D10 | The frontend talks to the backend only through one typed IPC layer that wraps the Wails generated bindings and events. No desktop-only APIs inside views. This keeps the UI reusable for Android. |

---

## 3. Conventions

- Language: TypeScript strict mode. Go 1.23+, `gofmt`, `go vet` and `golangci-lint` clean.
- All code comments, commit messages, identifiers, and docs are in **English**. User-facing strings live only in locale files.
- No alignment padding in code. Keep formatting plain (Prettier defaults for TS/Vue, gofmt for Go).
- Prefer explicit error types over broad catch-alls (sentinel and typed errors with `errors.Is/As` in Go, typed error results at the IPC boundary).
- State: Pinia stores per domain (`accounts`, `calls`, `contacts`, `settings`, `history`).
- Tests: Vitest for frontend logic, `go test` for Go (CSV parsing, number normalization, state machine, config generation). Manual PBX test plan in section 8.
- Components follow the names in the design system pages, for example `Button/primary` becomes `BaseButton` with `variant="primary"`.
- Accessibility: real `<button>`/`<a>`/`<input>` elements, `aria-label` on icon-only buttons, visible focus ring using `--accent`, text contrast at least 4.5:1, presence always shown as text next to the dot.
- Numbers and extensions always render with `dir="ltr"`. In `fa`, display digits as Persian digits through one shared formatter. Stored and dialed values stay ASCII.
- Dates: `fa` uses the Persian calendar (`Intl.DateTimeFormat('fa-IR-u-ca-persian')`), `en` uses Gregorian.

---

## 4. Architecture

```
Vue 3 UI (main window)        Incoming popup window
        │  typed IPC (bindings + events)  │
        ▼                               ▼
Wails Go core
  ├─ accounts / contacts / history / settings   (SQLite, keyring)
  ├─ call manager (state machine, call waiting, forwarding, DND)
  ├─ audio (device list, ringtone player)
  ├─ tray, windows, autostart, single instance
  ├─ contact sync scheduler (goroutine + ticker)
  └─ SipEngine trait
        └─ BaresipEngine ── spawns sidecar ── ctrl_tcp (127.0.0.1, netstring JSON)
                                   │
                                   └─ SIP/UDP + RTP to Issabel
```

### 4.1 SipEngine interface (sketch)

```go
type SipEngine interface {
	Start(ctx context.Context) error
	Stop(ctx context.Context) error
	Register(ctx context.Context, acc AccountConfig, secret string) error
	Unregister(ctx context.Context, id AccountID) error
	Dial(ctx context.Context, id AccountID, target string) (CallID, error)
	Answer(ctx context.Context, id CallID) error
	Reject(ctx context.Context, id CallID, code int) error
	Hangup(ctx context.Context, id CallID) error
	Hold(ctx context.Context, id CallID, on bool) error
	Mute(ctx context.Context, on bool) error
	SendDTMF(ctx context.Context, id CallID, digit rune) error
	TransferBlind(ctx context.Context, id CallID, target string) error
	SetAudioDevices(ctx context.Context, input, output *string) error
	Subscribe() (events <-chan EngineEvent, cancel func())
}
```

`EngineEvent` covers at least: `RegistrationOk`, `RegistrationFailed{reason}`, `Unregistered`, `CallIncoming`, `CallRinging`, `CallEstablished`, `CallHeld`, `CallClosed{code, reason}`, `Dtmf`, `EngineExited`.

### 4.2 Call state machine

Outgoing: `Idle → Dialing → RingingOut → Active ⇄ Held → Ended`.
Incoming: `RingingIn → Active | Rejected | Missed(timeout or remote cancel) | Forwarded`.
Several calls can coexist (call waiting): exactly one is foreground, others are held or ringing. Cover the machine with unit tests.

### 4.3 IPC surface (names are suggestions, keep them stable once chosen)

Each command is an exported method on a Go service bound to the frontend; Wails generates the TypeScript bindings. A name below maps to `Service.Method` (for example `accounts_list` becomes `AccountsService.List`). Events use the Wails event bus.

Commands:
`accounts_list | accounts_create | accounts_update | accounts_delete | accounts_set_active | accounts_test_connection`,
`call_dial | call_answer | call_reject | call_hangup | call_hold | call_mute | call_dtmf | call_transfer_blind`,
`history_list | history_clear | history_delete`,
`contacts_list | contacts_search | contacts_create | contacts_update | contacts_delete | contacts_set_favorite`,
`contacts_import_csv_preview | contacts_import_csv_commit`,
`sync_sources_list | sync_source_save | sync_source_delete | sync_run_now`,
`settings_get | settings_set`,
`audio_list_devices | ringtone_list | ringtone_add | ringtone_remove | ringtone_preview`,
`app_quit | window_show_main`.

Events:
`sip:registration`, `call:incoming`, `call:state`, `call:ended`, `contacts:changed`, `sync:status`, `settings:changed`, `engine:status`.

### 4.4 Data model (SQLite)

```
accounts(id, display_name, username, auth_username, domain, port, transport,
         outbound_proxy, register, reg_expiry, keepalive, stun_server, srtp,
         codecs_json, dtmf_mode, ringtone_id NULL, enabled, is_active, sort_order,
         created_at, updated_at)                 -- password in keyring key "sip:<id>"
contacts(id, name, email, notes, favorite, source, remote_key NULL, created_at, updated_at)
contact_numbers(id, contact_id, kind, value, normalized)   -- kind: extension|mobile|office|other
calls(id, account_id, direction, remote_uri, remote_number, remote_name, contact_id NULL,
      started_at, answered_at NULL, ended_at NULL, duration_s, result, end_code)
      -- direction: in|out ; result: answered|missed|rejected|failed|forwarded
forwarding_rules(account_id, mode, target, no_answer_secs)  -- mode: always|busy|no_answer
sync_sources(id, url, interval_min, auth_type, last_synced_at, last_status, etag, enabled)
sync_tombstones(source_id, remote_key)
ringtones(id, name, path, builtin)
settings(key, value_json)
```

Add proper indexes (`contact_numbers.normalized`, `calls.started_at`). Use migrations (versioned SQL files).

---

## 5. Task list

Legend: `[ ]` open. Each task lists acceptance criteria (AC). Complete phases in order, except that **Phase 2 (engine spike) starts in parallel with Phase 0 and 1** because it carries the highest risk.

### Phase 0: Project setup

- [ ] **T-000 Wails spike (go/no-go).** Wails v3 is preferred because the plan needs several windows (main plus the incoming popup) and a system tray. Check the current Wails v3 release status and API stability first. Prove on Windows, Linux, and macOS:
  1. Two windows, one frameless, always-on-top, skip-taskbar, 460×340, placed on the monitor with the cursor.
  2. System tray with changing icon and menu, left click toggles the main window.
  3. Single-instance lock (a second launch focuses the first).
  4. Close button hides to tray.
  5. Spawn a sidecar and make sure it is killed on quit.
  6. Generated TypeScript bindings and events consumed by the Vue app.
  - Deliverable: `docs/wails-spike.md` with a capability table, versions, and a **go/no-go**. If no-go, fall back to Tauri 2 as in the earlier version of this plan.

- [ ] **T-001 Scaffold.** Wails + Go module + Vue 3 + TypeScript + Vite + Pinia + Vue Router (memory/hash history) + `vue-i18n` + Tailwind. Package manager: pnpm.
  - AC: `wails3 dev` (confirm the CLI name in T-000) opens a window on Windows, Linux, and macOS. Lint, typecheck, `go vet`, and `golangci-lint` pass in CI.
- [ ] **T-002 Window config.** Main window default 1040×680, min 880×600, native decorations, single-instance lock (a second launch focuses the first).
  - AC: launching twice never creates two processes.
- [ ] **T-003 Tailwind theme from tokens.** Copy `design/tokens.css` into `src/styles/tokens.css`. Map tokens to the Tailwind theme (prefer Tailwind v4 CSS-first `@theme` referencing CSS variables, otherwise `theme.extend` with `var(--token)`). Map `--r-*` to border radius, `--space-*` to spacing, `--fs-*` to font sizes.
  - AC: utilities such as `bg-surface`, `text-text-2`, `border-border`, `rounded-lg`, `text-accent` exist. Switching `data-theme="dark"` on `<html>` flips every color with no component changes. A grep for hex colors in `src/**/*.vue` returns nothing.
- [ ] **T-004 Fonts and RTL base.** Bundle Vazirmatn (400/500/600/700) locally. `<html lang dir>` follows the active locale.
  - AC: no network request for fonts. Switching locale flips `dir` live.
- [ ] **T-005 i18n skeleton.** `fa` and `en` locale files, a typed key helper, number/date formatter (Persian digits and Persian calendar in `fa`).
  - AC: a unit test covers digit conversion, and a missing key fails the build or test.
- [ ] **T-006 Theme store.** `light | dark | system`, persisted, applied before first paint to avoid flash.
  - AC: `system` follows the OS and updates live.
- [ ] **T-007 CI.** GitHub Actions (or equivalent) matrix: Windows, Ubuntu, macOS. Steps: install, lint, typecheck, unit tests, `go vet`, `golangci-lint`, `go test ./...`, Wails build (unsigned) on main.
  - AC: green pipeline on all three runners.

### Phase 1: Design system implementation

Build from `CompActions.dc.html`, `CompData.dc.html`, and `Foundations.dc.html`. One component per design name. Add a dev-only `/gallery` route that renders every component in every state, in light/dark and RTL/LTR.

- [ ] **T-020 Base controls.** `BaseButton` (primary, secondary, tonal, decline, accept, end-call), `IconButton` (call, outline), `BaseSwitch`, `Segmented`, `FilterChip`, `TopTabs`.
- [ ] **T-021 Fields.** `CommandField`, `SearchField`, `TextField` with label, `SelectField`, `PasswordField`.
- [ ] **T-022 Call UI.** `CallControl` (on/off), `KeypadKey`, `Keypad`, `DialpadPopover`.
- [ ] **T-023 Data display.** `Avatar` (38/44/72/112), `PresenceDot` (hidden in v1, but built), `CallRow` (in/out/missed icons), `ContactCard`, `QuickDialTile`, `StatusBanner` (ok/error), `SettingsGroup` and `SettingsRow`.
- [ ] **T-024 Gallery and checks.** Gallery route plus a Playwright (or Vitest browser) smoke test that opens it.
  - AC for T-020 to T-024: every component matches its design sheet at 100% zoom (spacing, radius, type size, token colors). Keyboard focus is visible. Icon-only buttons have labels. Layout is correct in RTL and LTR without per-component hacks.

### Phase 2: SIP engine (start immediately, in parallel)

- [ ] **T-030 Spike and go/no-go.** Prove on all three OSes, against the real Issabel server, using baresip with `ctrl_tcp`:
  1. Register over UDP, place and receive a call, two-way audio.
  2. Required control commands exist and work: dial, accept, reject with a chosen SIP code, hangup, hold/resume, mute, DTMF, blind transfer (REFER).
  3. Answering an incoming INVITE with a **302 redirect** (for forwarding). If baresip cannot, document the fallback (for example answer then immediately REFER, or a tiny custom module).
  4. Audio device enumeration and selection per OS (WASAPI, CoreAudio, PulseAudio/PipeWire-pulse, ALSA).
  5. Echo cancellation, noise suppression, AGC module availability per OS.
  6. Command names and event names for the exact baresip version you bundle (do not assume, check `/help` and the module docs).
  - Deliverable: `docs/engine-spike.md` with a capability table, versions, and a **go/no-go** for baresip. If no-go, evaluate PJSIP (pjsua2) behind the same interface. Note the license: PJSIP is GPLv2/commercial, baresip is BSD-3.
- [ ] **T-031 Build and bundle baresip.** Reproducible build scripts per target triple (Windows x64, macOS arm64 and x64, Linux x64) with the modules needed: account, g711, g722, opus, audio driver for the OS, ctrl_tcp, echo/noise modules if available, plus `libre`/`librem` statically linked where possible. Ship it next to the executable (or embed it) and let the Go backend locate it at runtime.
  - AC: the Wails build on each OS produces an installer that contains a working sidecar. No system-installed baresip is required.
- [ ] **T-032 Engine supervisor.** Spawn the sidecar with a private config dir in the app data folder, a free localhost port for `ctrl_tcp`, **no accounts on disk** (accounts are pushed at runtime so passwords never touch disk). Restart with backoff on crash. Kill on app quit (also on crash of the parent).
  - AC: killing the sidecar process makes the app recover and re-register within 10 seconds. No orphan process remains after quitting.
- [ ] **T-033 ctrl_tcp client.** Netstring framing, JSON commands with tokens, response correlation, event stream. Fully unit-tested framing and parsing (split packets, multiple frames per read, malformed input).
  - AC: fuzz-style tests pass. The client never panics on bad input.
- [ ] **T-034 `BaresipEngine` implements `SipEngine`.** Includes account config string generation (transport, outbound proxy, registration interval, auth user, SRTP, codecs).
  - AC: integration test (manual, documented) registers extension 102 and places a call to 104 on the test PBX.
- [ ] **T-035 Security note and mitigation.** `ctrl_tcp` has no authentication. Bind to `127.0.0.1` only, random port per run, and document the residual risk (any local process could connect).

### Phase 3: Accounts

- [ ] **T-040 Accounts backend.** CRUD, secrets in OS keyring (`go-keyring`), validation, ordering, enable/disable, set active (exactly one active, enforced in a transaction).
  - AC: passwords are never written to SQLite, logs, or the baresip config. Deleting an account removes its keyring entry.
- [ ] **T-041 Registration lifecycle.** Register all enabled accounts at start. Re-register on network change and after resume from sleep. Surface per-account state (`registering | ok | failed(reason) | disabled`).
  - AC: unplugging and replugging the network recovers registration without user action.
- [ ] **T-042 Accounts UI.** Account list, add/edit form (display name, username/extension, auth username, password, server/domain, port, transport UDP/TCP/TLS, outbound proxy, registration expiry, keepalive, STUN, SRTP, codec order, DTMF mode, enabled), "test connection" with clear result, active-account switcher chip in the header (dropdown) showing name and registration state.
  - AC: the form matches the Settings design language. The transport selector has **UDP/TCP/TLS** (no WSS). Errors from the PBX appear as `StatusBanner/error` with a readable reason.
- [ ] **T-043 First-run onboarding.** Empty state with "Add your first account". No dead screens when no account exists.

### Phase 4: Calling core

- [ ] **T-050 Call manager.** State machine from section 4.2, backed by engine events, with unit tests for every transition including call waiting and glare cases (incoming while dialing).
- [ ] **T-051 Outgoing calls.** From the command field (Enter), dialpad, recents, contacts, and quick-access tiles. Input resolution: if the text matches a contact, show matches; otherwise dial as typed. Normalize digits (Persian and Arabic-Indic to ASCII) before dialing. Dial through the active account unless another is chosen.
  - AC: typing `۱۰۴` and pressing Enter dials `104`.
- [ ] **T-052 In-call screen** (`Call.dc.html`). Timer, caller info with contact lookup, mute, hold, keypad (DTMF), transfer (blind, with quick-transfer chips from favorites), end call. Hide **record** (deferred). Replace **speaker** with a quick output-device picker.
  - AC: every control reflects real state from the engine. DTMF reaches the PBX (verify with an IVR or a DTMF-detect test extension).
- [ ] **T-053 Call waiting.** Second incoming call during an active call: show it, allow answer (holds the first) or reject. A small call switcher for held calls.
- [ ] **T-054 History.** Persist every call (answered, missed, rejected, failed, forwarded). Recents view with filters (all, missed, incoming, outgoing), grouped by day, detail panel with stats and per-contact history. Clear history and delete single entries.
  - AC: a missed call appears immediately, in red, with a missed-call counter in the tray tooltip.
- [ ] **T-055 Contact lookup service.** One shared function that matches a remote number or extension to a contact (by normalized number, also matching the extension against the dialed domain account). Used by the incoming window, in-call screen, history, and notifications.

### Phase 5: Incoming window, tray, app lifecycle

- [ ] **T-060 Incoming call window** (`Incoming.dc.html`). Separate Wails window: frameless, always on top, skip taskbar, not resizable, 460×340, shown on the monitor with the cursor (or primary), top-right placement with margin. Shows caller name or number, extension, which **account** is being called, Answer, Decline, and mute-ringer. Closes automatically when the call is answered, rejected, canceled by the caller, or forwarded. Multiple simultaneous incoming calls stack or queue.
  - AC: with the main window minimized or hidden to tray, an incoming call shows the popup within 500 ms and does not steal text input focus unexpectedly on Windows/macOS (document Linux window manager differences).
- [ ] **T-061 Answer and decline behavior.** Answer opens or focuses the main window on the Call screen. Decline sends 603 (or 486 when configured as busy). The popup can be dismissed with Esc (acts as ignore, keeps ringing in the app).
- [ ] **T-062 OS notification fallback.** If the popup cannot be shown, send an OS notification with caller details. Treat action buttons as best effort (support differs by OS). Always send a "Missed call" notification when a call is missed.
- [ ] **T-063 Ringtone playback.** Played by the app (not by the sidecar) through a **separate ring output device** (default: same as output). Loops until the call is answered or ends. Respects volume and DND.
  - AC: ringtone stops within 200 ms of answer or cancel.
- [ ] **T-064 System tray.** Icon states (registered, partially registered, not registered, DND, missed calls badge where the OS allows). Menu: Show, active account and status, DND toggle, account switch submenu, Quit. Left click toggles the main window. Close button hides to tray (setting). Quit really exits and stops the sidecar.
  - AC: works on Windows (notification area), macOS (menu bar), and Linux. On Linux, document which tray mechanism Wails uses (StatusNotifier or `libayatana-appindicator`) and that GNOME needs the AppIndicator extension. Show a one-time hint if no tray host is detected.
- [ ] **T-065 Lifecycle.** Autostart per OS (setting; registry Run key, LaunchAgent, XDG autostart `.desktop`), start minimized to tray (setting), clean shutdown (unregister, then stop engine), restore window position and size.

### Phase 6: Contacts

- [ ] **T-070 Contacts backend and UI** (`Contact.dc.html`). CRUD with multiple numbers (extension, mobile, office, other), email, notes, favorite flag (feeds Quick access on Home). Search by name and number, Persian and Latin digits both match.
  - AC: searching `۱۰۴` finds a contact stored as `104` and the reverse.
- [ ] **T-071 Number normalization utility.** Shared (Go and TS, or a single Go implementation exposed over the bindings): convert Persian/Arabic-Indic digits to ASCII, strip spaces, dashes, parentheses, dots; keep a leading `+`; treat `00` prefix as `+`. Unit tests with edge cases.
- [ ] **T-072 CSV import (add-only).**
  - Input: user picks a file. Accept UTF-8 with or without BOM. Auto-detect delimiter (`,` `;` tab) because Excel locales differ.
  - Columns (header row required, case-insensitive): `name`, `extension`, `mobile`, `office`, `email`, `group` (optional), `notes` (optional). Also accept `number` as an alias of `mobile`. Unknown columns are ignored.
  - Dedupe: a row is a duplicate if **any** of its normalized numbers equals a number of an existing contact, or if the same number appears twice in the file. Duplicates are skipped, **existing contacts are never modified**.
  - A **preview** step shows: rows to add, duplicates to skip, invalid rows with line numbers and reasons. The user confirms before anything is written. The commit runs in one transaction.
  - Result summary: added N, skipped M, invalid K.
  - Limits: 5 MB, 50,000 rows. Good error messages for wrong encoding or missing header.
  - AC: importing the same file twice adds zero contacts the second time. A Persian-digit number and its ASCII twin are treated as duplicates. Unit tests cover quoting, embedded newlines, BOM, `;` delimiter, empty cells.
- [ ] **T-073 Remote CSV sync (add-only).**
  - Settings: one or more sources with URL (https; http allowed with a visible warning), interval (manual, 5, 15 default, 60, 360 min), auth (none, bearer token, basic), secrets in keyring, enabled flag.
  - Runs in the Go core on a scheduler (goroutine with a ticker), also when the window is hidden. Uses `ETag` / `If-Modified-Since` when available. Timeout 20 s, size limit 5 MB, TLS verification always on for https.
  - Same CSV format and dedupe rules as T-072 and never updates or deletes local contacts.
  - Contacts created by sync are tagged with `source` and a stable `remote_key` (normalized primary number).
  - **Tombstones:** if the user deletes a synced contact, remember its `remote_key` so the next sync does not add it back. Provide "Reset sync memory" to clear tombstones.
  - UI: status per source (last sync time, added count, last error), "Sync now", enable/disable.
  - AC: against a local test server, edits to the CSV that add rows produce only new contacts. Deleted contacts do not return. Network failure shows an error and keeps the previous data. Sync runs while the app is in the tray.
- [ ] **T-074 Quick access.** Favorites show on Home as `QuickDialTile` (presence hidden in v1). Reorder by drag or by simple move up/down controls.

### Phase 7: Settings

Zoiper is the reference for scope. Build the screen as a sidebar of sections (extend `Settings.dc.html`; see T-110 for the design gap). All settings persist in the `settings` table and apply live where possible.

- [ ] **T-080 Accounts section.** (see Phase 3)
- [ ] **T-081 Audio section.**
  - Input (microphone) and output (speaker) device selection, plus a separate ringing device. Live mic level meter. "Play test sound" and "Test microphone".
  - Processing toggles: echo cancellation, noise suppression, automatic gain control (only the ones the engine supports on that OS; hide unsupported ones).
  - Codec order and enable/disable per account (Opus, G.722, PCMU, PCMA at minimum).
  - Hot-plug: device list refreshes when a device appears or disappears. If the selected device vanishes, fall back to the system default and show a notice.
- [ ] **T-082 Ringtones.** Bundled set of at least 5 ringtones (original or CC0, loopable, OGG or WAV under 30 s, with licensing notes in `resources/ringtones/LICENSES.md`). User can add own files (wav, mp3, ogg), preview, remove custom ones, pick a **default** ringtone and optionally an **override per account**. Separate volume control.
  - AC: preview plays on the selected ring device. Removing a ringtone that is in use falls back to the default.
- [ ] **T-083 Behavior section** (Zoiper-style):
  - Start on system login, start minimized to tray, close button hides to tray, minimize to tray.
  - Auto-answer (off, after N seconds, only for selected extensions or intercom header), call waiting on/off.
  - Do Not Disturb (global and per account) with response code choice (486 busy or 603 decline).
  - Confirm before hanging up active call (optional), play DTMF tones locally on keypad press (optional).
  - Missed-call notifications on/off, incoming popup on/off (falls back to OS notification).
- [ ] **T-084 Call forwarding.** Per account rules: always, when busy, when no answer (with timeout, 5 to 60 s), target number. Implemented client-side per decision D6 (redirect response, or the fallback found in T-030). Show a persistent indicator when forwarding is active (Home header chip and tray tooltip). Forwarded calls appear in history as `forwarded`.
  - AC: calling the test extension from another phone with "always forward" enabled reaches the target, and the app logs the call as forwarded. The UI states that forwarding works only while the app is running.
- [ ] **T-085 Network section.** SIP local port (auto or fixed), RTP port range, STUN server (global default, per-account override), keepalive interval, DSCP/TOS (optional, best effort).
- [ ] **T-086 Appearance section.** Language (Persian, English; switches direction, fonts, number formatting live), theme (light, dark, system). Optional: UI density (compact/comfortable) can wait.
- [ ] **T-087 Advanced section.** Log level, "Open logs folder", "Export diagnostic bundle" (zip of app log, engine log, versions; **redact passwords and tokens**), reset all settings, about and licenses (baresip, libre, Opus, Vazirmatn, and others).
- [ ] **T-088 Keyboard shortcuts.** In-app: `Ctrl/Cmd+K` focuses the command field, `Enter` dials, `Ctrl/Cmd+Enter` answers, `Esc` declines or ignores, `Ctrl/Cmd+M` mutes. List them in settings. Global (system-wide) answer/decline hotkeys are optional and off by default.

### Phase 8: Quality, packaging, release

- [ ] **T-090 RTL/LTR and theme audit.** Walk every screen in all 4 combinations (fa/en × light/dark). No clipped text, correct icon mirroring (arrows for in/out calls keep their meaning), numbers stay LTR, no physical left/right classes in code (lint rule or grep check).
- [ ] **T-091 Accessibility pass.** Keyboard-only usage of all main flows, screen reader labels, contrast check on both themes, reduced-motion respect for the ringing pulse animation.
- [ ] **T-092 Error states.** Registration failed, server unreachable, no microphone, microphone permission denied (macOS/Windows), engine crashed, audio device lost, sync failed, CSV invalid. Each has a visible, translated, actionable message (use `StatusBanner`).
- [ ] **T-093 Permissions and platform config.**
  - macOS: `NSMicrophoneUsageDescription`, hardened runtime, entitlements for audio input and network, notarization, universal or per-arch builds including the sidecar.
  - Windows: installer (NSIS or MSI) that also bundles/installs WebView2 if missing, code signing, note about the Windows Firewall prompt for UDP.
  - Linux: `.deb`, `.rpm`, AppImage with the sidecar (Wails does not package these itself; use nfpm and appimagetool). Document dependencies (appindicator, PipeWire/PulseAudio).
- [ ] **T-094 Auto-update.** Self-update through a Go library (for example `go-selfupdate`) or an installer-based flow. Releases are signed and the signature is verified before applying. Update channel configurable.
- [ ] **T-095 Privacy and logging.** Never log passwords, tokens, or full SIP `Authorization` headers. Redact in the engine log capture and diagnostic bundle. Local data only, no telemetry.
- [ ] **T-096 Docs.** `README.md` (build, dev, release), `docs/architecture.md`, `docs/pbx-setup.md` (Issabel extension settings used for testing: UDP, codecs, NAT, RTP range), `docs/engine-spike.md`.
- [ ] **T-097 Release checklist.** Version bump, changelog, signed installers for 3 OS, smoke test on clean VMs.

### Phase 9: Design gaps to close (do together with the matching phase)

The design covers the main flows but not everything above. Close the gaps using **only existing components and tokens**, then get the screens reviewed. Do not invent a new visual language.

- [ ] **T-110 Settings screens.** Design and build: accounts list and add/edit form, ringtones (list, preview, add), audio devices with level meter, behavior toggles, call forwarding, network, contacts import and sync, appearance, advanced. The existing `Settings.dc.html` account form must change the transport selector from WSS/UDP/TCP to **UDP/TCP/TLS**.
- [ ] **T-111 Missing states.** Empty states (no account, no contacts, no history), loading and syncing, registration failed banner (component exists), forwarding-active chip, DND-active indicator, import preview dialog, call-waiting UI.
- [ ] **T-112 Sizes.** Confirm minimum window size behavior. The design is drawn at 1040×680, so define what collapses below that (for example hide the recents side panel under 960 px).

### Phase 10: Later (out of v1, keep architecture ready)

- [ ] **T-200 Android.**
  - Wails has no mobile target, so Android needs a separate shell (native Kotlin app or gomobile) that reuses the Vue frontend in a WebView. **Sidecars are not supported on mobile**, so the SIP engine must be an embedded native library behind the same `SipEngine` interface (candidates: baresip or PJSIP built for Android; check licenses, PJSIP is GPL/commercial). Decide the shell before starting Phase 10.
  - Responsive layout based on the compact design direction. Bottom tab bar, single column.
  - Incoming calls while the app is in the background: a **foreground service** that keeps registration alive (no push is available from Issabel), full-screen incoming call UI, microphone and notification permissions, battery-optimization exemption guidance. Evaluate the Android Telecom `ConnectionService` for system call integration.
  - AC (when scheduled): registers over UDP/TCP, receives a call with the screen off, with clear battery-usage disclosure in settings.
- [ ] **T-201 BLF/presence.** SIP SUBSCRIBE (dialog event) and PBX configuration. Then enable `PresenceDot` across lists.
- [ ] **T-202 Attended transfer and conference.**
- [ ] **T-203 Call recording** (local files, consent notice, retention setting).
- [ ] **T-204 Deep links** (`tel:`, `sip:`) and click-to-call.
- [ ] **T-205 Per-contact ringtones, groups, contact photos.**

---

## 6. Risks and mitigations

| Risk | Impact | Mitigation |
|---|---|---|
| baresip cannot do a needed command (302 redirect, specific reject codes, DTMF mode, device switching) | Forwarding or DND incomplete | T-030 spike with explicit go/no-go. Fallbacks documented. PJSIP behind the same interface |
| Bundling baresip with the right audio modules per OS is slow or fragile | Delays everything | Do T-030 and T-031 first. Reproducible scripts. Pin versions |
| `ctrl_tcp` is unauthenticated | Local processes could control calls | Bind to localhost, random port, document the risk. Consider an embedded engine long term |
| Linux tray availability (GNOME without AppIndicator) | No tray icon | Detect and show a hint. Keep the close-to-tray setting off by default if no tray host is found |
| OS notification action buttons are inconsistent across OSes | Cannot rely on them for Answer/Decline | Use the custom incoming window (D5). Notifications are fallback only |
| Android background incoming calls without push | Missed calls, battery use | Foreground service, user disclosure, deferred to phase 2 |
| Issabel NAT or codec mismatches | One-way audio, no audio | Document the test PBX setup, expose STUN/RTP range settings, include a diagnostics bundle |
| Persian digits in CSV, search, and dialing | Wrong dedupe or dial strings | Single normalization utility (T-071) used everywhere, with tests |
| Wails v3 maturity, multi-window and tray behavior differ per OS | Incoming popup or tray unreliable | T-000 spike with go/no-go before any other work. Fallback: Tauri 2 |
| Wails has no Android target | Phase 2 needs a different shell | Keep the frontend behind the IPC layer (D10) and decide the Android shell before T-200 |

---

## 7. Suggested order of work

1. **Week 1:** T-000 to T-007 (setup) and T-030 to T-031 (engine spike and bundling) in parallel.
2. **Then:** T-020 to T-024 (components) while T-032 to T-035 (engine integration) finish.
3. **Milestone M1, first real call:** T-040 to T-042, T-050 to T-052. A user can add one account, register, place and receive a call, and see it in history.
4. **Milestone M2, desktop behavior:** T-060 to T-065 (incoming popup, ringtone, tray, lifecycle), T-053 to T-055.
5. **Milestone M3, data and settings:** Phase 6 (contacts, CSV, sync) and Phase 7 (settings, ringtones, forwarding), together with T-110 to T-112.
6. **Milestone M4, release:** Phase 8.
7. **After release:** Phase 10, starting with Android.

---

## 8. Manual test plan (against the Issabel PBX)

Prepare at least two extensions (for example 102 under test and 104 on another softphone or desk phone) and one extension with forwarding to a third.

| # | Scenario | Expected |
|---|---|---|
| 1 | Register 102 over UDP | Account shows registered within 5 s |
| 2 | Wrong password | Error banner with readable reason, no crash |
| 3 | Outgoing call to 104 via command field | Rings, two-way audio, timer runs, history entry |
| 4 | Incoming call from 104 with main window hidden | Popup in under 500 ms, ringtone plays on the ring device |
| 5 | Decline from popup | Caller hears busy/decline, history shows rejected |
| 6 | Caller cancels while ringing | Popup closes, missed-call notification, red history entry |
| 7 | Hold/resume, mute | Remote side hears silence on hold. Mute stops outgoing audio |
| 8 | DTMF to an IVR | Digits are recognized |
| 9 | Blind transfer to a third extension | Third extension rings, local call ends |
| 10 | Second incoming call during active call | Waiting UI appears, answering holds the first call |
| 11 | DND on, then incoming call | Rejected with the configured code, logged |
| 12 | Forwarding always on, then incoming call | Goes to the target, logged as forwarded |
| 13 | Kill the network for 30 s, restore | Re-registers automatically |
| 14 | Kill the sidecar process | App restarts it and re-registers |
| 15 | Unplug headset during a call | Falls back to default device with a notice, audio continues |
| 16 | Import the same CSV twice | Second import adds 0 contacts |
| 17 | Remote sync with a new row, then delete that contact, then sync again | New row added once, deleted contact does not return |
| 18 | Switch language and theme | Direction, fonts, digits, and colors change live with no layout breakage |
| 19 | Quit from tray | Process and sidecar both exit |

---

## 9. Assumptions to confirm early

- Issabel accepts UDP registration on the standard SIP port from the client network, with RTP ports reachable (same as Zoiper today).
- Codecs available on the PBX include at least G.711 (PCMU/PCMA). Opus and G.722 are used only if enabled on both sides.
- Remote CSV endpoints are reachable from client machines and return the same column format as the import.
- Ringtone assets will be supplied or generated by the project owner. If not provided, create original tones and document the license.
- App name, bundle identifier, and icon are not decided. Use placeholders (`com.example.softphone`) until supplied.

---

## 10. Definition of done (per task)

A task is done when its acceptance criteria pass, code is typed and linted, new logic has tests, user-visible strings exist in both `fa` and `en`, the screen is checked in light/dark and RTL/LTR, no secrets reach logs or disk, and the manual test row (section 8) that covers it passes.
