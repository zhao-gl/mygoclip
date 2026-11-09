// Package source names the application the user copied from, so a row can
// say where its content came from.
package source

import (
	"path/filepath"
	"strings"
	"unicode"
)

// Active returns the name of the application in front, or "" when the
// platform does not tell.
func Active() string {
	name := foregroundApp()
	if name == "" {
		return ""
	}
	return friendly(name)
}

func friendly(exe string) string {
	name := strings.TrimSuffix(filepath.Base(exe), filepath.Ext(exe))
	switch strings.ToLower(name) {
	case "chrome", "google chrome":
		return "Chrome"
	case "msedge":
		return "Edge"
	case "firefox":
		return "Firefox"
	case "code", "code - insiders":
		return "VS Code"
	case "goland":
		return "GoLand"
	case "idea64", "idea":
		return "IDEA"
	case "explorer":
		return "资源管理器"
	case "windowsterminal", "wt":
		return "终端"
	case "powershell", "pwsh":
		return "PowerShell"
	case "cmd":
		return "命令提示符"
	case "notepad":
		return "记事本"
	case "feishu", "lark":
		return "飞书"
	case "wechat":
		return "微信"
	case "wecom", "wxwork":
		return "企业微信"
	case "qq", "qqnt":
		return "QQ"
	case "dingtalk":
		return "钉钉"
	case "telegram":
		return "Telegram"
	case "slack":
		return "Slack"
	case "notion":
		return "Notion"
	case "obsidian":
		return "Obsidian"
	case "safari":
		return "Safari"
	case "finder":
		return "访达"
	case "terminal", "iterm2":
		return "终端"
	case "mygoclip":
		return "mygoclip"
	}
	if name == "" {
		return ""
	}
	r := []rune(name)
	r[0] = unicode.ToUpper(r[0])
	return string(r)
}
