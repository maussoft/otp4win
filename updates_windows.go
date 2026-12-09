package main

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/rodrigocfd/windigo/co"
	"github.com/rodrigocfd/windigo/ui"
)

// version is set at build time by release.sh (-ldflags -X main.version=...).
var version = "dev"

const (
	appName = "otp4win"
	repoURL = "https://github.com/maussoft/otp4win"
)

// installed reports whether this is the copy the MSI installed, in
// %LOCALAPPDATA%\Programs\otp4win, and not the portable exe.
func installed() bool {
	exe, err := os.Executable()
	if err != nil {
		return false
	}
	dir := filepath.Join(os.Getenv("LOCALAPPDATA"), "Programs", "otp4win")
	return strings.EqualFold(filepath.Clean(filepath.Dir(exe)), filepath.Clean(dir))
}

// newThemedModal makes a modal window in the colours of the app.
func (me *app) newThemedModal(owner ui.Parent, opts *ui.VarOptsModal) *ui.Modal {
	wnd := ui.NewModal(owner, opts)
	apply := themeDialog(wnd, me)
	wnd.On().Wm(co.WM_SHOWWINDOW, func(p ui.Wm) uintptr {
		if p.WParam != 0 {
			apply()
		}
		return wnd.Hwnd().DefWindowProc(p.Msg, p.WParam, p.LParam)
	})
	return wnd
}

// checkForUpdates is the "Check for updates" link in Settings; see
// updatecheck.go. dlg is the Settings window.
func (me *app) checkForUpdates(dlg *ui.Modal) {
	checkUpdates(updateHooks{
		version: version,
		owner:   func() ui.Parent { return dlg },
		modal:   func(o *ui.VarOptsModal) *ui.Modal { return me.newThemedModal(dlg, o) },
		msgBox: func(text string, flags co.MB) co.ID {
			id, _ := dlg.Hwnd().MessageBox(text, appName, flags)
			return id
		},
		quit: func() {
			dlg.Hwnd().SendMessage(co.WM_CLOSE, 0, 0)
			me.wnd.Hwnd().PostMessage(co.WM_CLOSE, 0, 0)
		},
	})
}

// showAbout is the "About otp4win" link in Settings.
func (me *app) showAbout(dlg *ui.Modal) {
	link := aboutLinkLight
	switch {
	case me.pal.highContrast:
		link = aboutLinkSystem
	case me.pal.dark:
		link = aboutLinkDark
	}
	showAboutWindow(dlg, func(o *ui.VarOptsModal) *ui.Modal { return me.newThemedModal(dlg, o) },
		version, "Two-factor codes on the Windows desktop.", iconId, link)
}
