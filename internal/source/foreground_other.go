//go:build !windows

package source

// foregroundApp is empty where the desktop does not tell which application
// is in front; rows then show "剪贴板" as their source.
func foregroundApp() string { return "" }
