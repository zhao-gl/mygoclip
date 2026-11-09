package views

import (
	"github.com/egoist/mygo/ui"

	"mygoclip/assets"
)

// appLogo is the app's own artwork, decoded once. The title bar shows it at
// 18px, the same clipboard the window and tray icons use.
var appLogo = mustBitmap(assets.Logo)

func mustBitmap(data []byte) *ui.Bitmap {
	bmp, err := ui.DecodeBitmap(data)
	if err != nil {
		panic(err)
	}
	return bmp
}

// The icons are inline SVG so the app ships without asset files: MyGo draws
// them as vectors at any size and takes currentColor from the text color.
func parse(s string) *ui.SVG { return ui.MustParseSVG([]byte(s)) }

var (
	iconSearch  = parse(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.3" stroke-linecap="round"><circle cx="7.1" cy="7.1" r="4.1"/><path d="M10.2 10.2 13.1 13"/></svg>`)
	iconText    = parse(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.3" stroke-linecap="round"><path d="M3 4.2h10M3 8h7.2M3 11.8h9"/></svg>`)
	iconCode    = parse(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.3" stroke-linecap="round" stroke-linejoin="round"><path d="M5.9 5 3.4 8l2.5 3M10.1 5l2.5 3-2.5 3"/></svg>`)
	iconLink    = parse(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.3" stroke-linecap="round" stroke-linejoin="round"><path d="M6.6 9.4 9.4 6.6"/><path d="M7.2 4.9 8 4.1a2.45 2.45 0 0 1 3.5 3.5l-.8.8"/><path d="M8.8 11.1 8 11.9a2.45 2.45 0 0 1-3.5-3.5l.8-.8"/></svg>`)
	iconImage   = parse(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.3" stroke-linecap="round" stroke-linejoin="round"><rect x="2.9" y="3.5" width="10.2" height="9" rx="1.5"/><circle cx="6" cy="6.5" r="1"/><path d="M3.4 11.2 6.3 8.6l2 1.8 1.6-1.3 2.7 2.3"/></svg>`)
	iconFile    = parse(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.3" stroke-linecap="round" stroke-linejoin="round"><path d="M9.1 2.9H5.3a1.3 1.3 0 0 0-1.3 1.3v7.6a1.3 1.3 0 0 0 1.3 1.3h5.4a1.3 1.3 0 0 0 1.3-1.3V5.7L9.1 2.9Z"/><path d="M9.1 2.9v2.8H12"/></svg>`)
	iconPin     = parse(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.25" stroke-linecap="round" stroke-linejoin="round"><path d="M5.9 2.7h4.2v3.3l1.2 1.3v.9H4.7v-.9l1.2-1.3V2.7Z"/><path d="M8 8.2v4.7"/></svg>`)
	iconGear    = parse(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.3" stroke-linecap="round"><path d="M2.8 5.1h4.4M10.6 5.1h2.6M2.8 10.9h2.6M8.8 10.9h4.4"/><circle cx="8.9" cy="5.1" r="1.4"/><circle cx="7.1" cy="10.9" r="1.4"/></svg>`)
	iconBack    = parse(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.4" stroke-linecap="round" stroke-linejoin="round"><path d="M9.8 4.2 6 8l3.8 3.8"/></svg>`)
	iconMin     = parse(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.4" stroke-linecap="round"><path d="M3.5 8h9"/></svg>`)
	iconClose   = parse(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.4" stroke-linecap="round"><path d="M4.6 4.6l6.8 6.8M11.4 4.6l-6.8 6.8"/></svg>`)
	iconChevron = parse(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round"><path d="M6.2 4.2 10 8l-3.8 3.8"/></svg>`)
	iconCheck   = parse(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M3.6 8.4 6.6 11.4 12.4 4.8"/></svg>`)
)

func iconFor(kind int) *ui.SVG {
	switch kind {
	case 1:
		return iconCode
	case 2:
		return iconLink
	case 3:
		return iconImage
	case 4:
		return iconFile
	default:
		return iconText
	}
}
