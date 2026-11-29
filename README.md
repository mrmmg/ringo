# Ringo

A lightweight desktop SIP softphone for Windows, Linux and macOS, with a
Persian (RTL) and English (LTR) interface.

## What it is

Ringo is a small phone app that registers to a SIP server (for example an
Asterisk/Issabel PBX) and lets you place and receive calls from your computer.
It runs in the system tray, shows an always-on-top popup for incoming calls, and
keeps your call history and contacts locally.

## What it does

- **Calls:** outgoing and incoming calls, answer / decline, hold, mute, DTMF,
  blind transfer, call waiting, do-not-disturb and client-side call forwarding.
- **Fast dialing:** type a name or number and press Enter. Persian and Arabic
  digits are normalised before dialing.
- **Click-to-dial:** `tel:`, `sip:` and `ringo://dial?number=...` links open the
  app and dial, so a button on an internal website can start a call.
- **Several accounts:** all enabled accounts stay registered; you pick the
  active one from the header.
- **Contacts and history:** favorites for quick dial, CSV import (add-only, with
  a downloadable sample), remote CSV sync, recent calls grouped by day.
- **Audio:** device selection, noise suppression and automatic gain control,
  several ringtones, a separate ringing device.
- **Network:** configurable SIP/RTP ports, STUN, keepalive and DSCP.
- **Phone-sized window**, light/dark theme, time-zone setting.
- **Updates:** checks the public GitHub releases API from Settings > Advanced.

## Screenshots

<details>
<summary>Show screenshots</summary>

<p align="center">
<table align="center">
  <tr>
    <td align="center"><img src="art/1-main-page.png" width="150" alt="Home"></td>
    <td align="center"><img src="art/2-main-page-quick-access-call-page.png" width="150" alt="Quick dial"></td>
    <td align="center"><img src="art/3-main-page-incoming-call.png" width="150" alt="Incoming call"></td>
    <td align="center"><img src="art/4-recent-calls-page.png" width="150" alt="Recent calls"></td>
    <td align="center"><img src="art/5-contacts-page.png" width="150" alt="Contacts"></td>
    <td align="center"><img src="art/6-settings-main-page.png" width="150" alt="Settings"></td>
  </tr>
  <tr>
    <td align="center"><sub>Home</sub></td>
    <td align="center"><sub>Quick dial</sub></td>
    <td align="center"><sub>Incoming call</sub></td>
    <td align="center"><sub>Recent calls</sub></td>
    <td align="center"><sub>Contacts</sub></td>
    <td align="center"><sub>Settings</sub></td>
  </tr>
</table>
</p>

</details>

## The problem it solves

Companies running their own PBX usually hand staff a generic softphone that is
heavy, English-only, or awkward with right-to-left text and Persian digits.
Ringo is a small, fast alternative focused on the shortest path to a call, with
first-class Persian support, and it does not need a cloud account or any
telemetry: accounts, contacts and history stay on your machine, and SIP
passwords are kept in the operating system keyring.

## Install

Download the installer for your system from the
[Releases](https://github.com/mrmmg/ringo/releases) page:

| System | File |
|---|---|
| Windows 10 / 11 | `ringo_<version>_windows_amd64_setup.exe` |
| Linux | `ringo_<version>_linux_amd64.AppImage` |
| macOS | `ringo_<version>_macos_universal.dmg` |

Builds are not code-signed yet, so Windows and macOS warn on first launch:

- **Windows:** SmartScreen shows "Windows protected your PC". Click **More info**,
  then **Run anyway**.
- **macOS:** Gatekeeper refuses to open the app. Right-click (or Control-click) the
  app, choose **Open**, then confirm. If it still says the app is damaged, run
  `xattr -dr com.apple.quarantine /Applications/Ringo.app`.
- **Linux:** make the AppImage executable (`chmod +x ringo_*.AppImage`) and run it.

## Build from source

Requirements: Go, Node.js 22, the [Wails 3](https://v3.wails.io) CLI
(`go install github.com/wailsapp/wails/v3/cmd/wails3@v3.0.0`), a C toolchain
(the audio backend uses cgo) and, on Linux, `libgtk-4-dev`,
`libwebkitgtk-6.0-dev` and `libasound2-dev`.

```
wails3 dev                 # run with hot reload
SOFTPHONE_MOCK=1 wails3 dev   # run against a simulated engine, no PBX needed
wails3 build               # production build into bin/
go test ./...              # Go tests
cd frontend && npx vitest run   # frontend tests
```

## Releases

Versions follow [Semantic Versioning](https://semver.org/), including
pre-releases such as `1.0.0-rc1`. Pushing a tag like `v1.0.0-rc1` makes GitHub
Actions build all three platforms and publish a release. See
[CHANGELOG.md](CHANGELOG.md).

## License

MIT, see [LICENSE](LICENSE). Third-party assets and the icon attribution are in
[NOTICE.md](NOTICE.md).
