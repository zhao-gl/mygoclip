// Package assets holds the images the app ships with, embedded so that a
// build is still one file with nothing to install beside it.
package assets

import _ "embed"

// Icon is the 512px app tile: a dark rounded square with the mint glyph, the
// wordmark left out because the window draws it at 16–48px. It is the window
// icon of both windows.
//
//go:embed icon.png
var Icon []byte

// Logo is the 64px tile without the wordmark, for the title bar where it shows
// at 20px — the letters would be a smudge that small.
//
//go:embed logo.png
var Logo []byte

// Tray is a 32px PNG for the notification area.
//
//go:embed tray.png
var Tray []byte

// ICO is the multi-size Windows icon. It is also compiled into the exe itself
// (rsrc_windows_amd64.syso), which is what Task Manager and Explorer show.
//
//go:embed icon.ico
var ICO []byte
