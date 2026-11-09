package views

// Version is what the settings page prints. The release build overrides it:
//
//	go build -ldflags "-X mygoclip/internal/views.Version=1.0.0"
var Version = "1.0.0"

// mygoVersion is the UI framework the app is drawn with.
const mygoVersion = "0.8.3"
