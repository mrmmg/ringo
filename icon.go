package main

import _ "embed"

// The window/tray icon. Flaticon's free licence requires the credit to be
// visible in the app: it lives in Settings → Advanced → About and in NOTICE.md.
//
//go:embed phone-call.png
var appIconPNG []byte

const iconAttributionURL = "https://www.flaticon.com/free-icons/telephone"
const iconAttributionText = "Telephone icons created by lakonicon - Flaticon"
