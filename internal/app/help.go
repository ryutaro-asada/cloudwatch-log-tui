package app

import (
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
	"github.com/ryutaro-asada/cloudwatch-log-tui/internal/view"
)

const helpPage = "help"

const groupKeys = `Log Groups and Streams

j / k       Move down / up
Tab         Switch between groups and streams
/           Search log groups from the groups table
Enter / Esc Leave the search field
Enter       Select a group or open a stream

Select All Log Streams to clear the stream selection.
Move to a paging row to load the next or previous page.`

const eventKeys = `Log Events

Tab         Move to the next control
Enter       Open a list, select, apply a filter or press a button
Esc         Close a list, or go back from a closed list
j / k       Change a time value or the save format
o           Toggle newest / oldest first
p           Toggle indented JSON
1 2 3 4     Last 5m, 15m, 1h, 3h
5 6 7       Last 12h, 1d, 7d`

func (a *App) globalInputCapture(event *tcell.EventKey) *tcell.EventKey {
	if event.Key() != tcell.KeyRune || event.Modifiers()&^tcell.ModShift != 0 {
		return event
	}
	switch event.Rune() {
	case 'q':
		if a.pageKeysEnabled() {
			a.Stop()
			return nil
		}
	case '?':
		if a.view.Pages.HasPage(helpPage) {
			return tcell.NewEventKey(tcell.KeyEscape, 0, tcell.ModNone)
		}
		if a.pageKeysEnabled() {
			a.showHelp()
			return nil
		}
	}
	return event
}

func (a *App) showHelp() {
	pages := a.view.Pages
	page, _ := pages.GetFrontPage()
	focus := a.tvApp.GetFocus()
	keys := groupKeys
	if page == view.PageNames[view.LogEventPage] {
		keys = eventKeys
	}
	help := tview.NewTextView().SetWordWrap(true).
		SetText(keys + "\n\n? / Esc     Close help\nq / Ctrl-C  Quit").ScrollToBeginning()
	help.SetBorder(true).SetTitle(" Help · Esc to close ").SetBorderPadding(0, 0, 1, 1)
	// A mouse-opened drop-down closed with Esc can still capture the next
	// mouse event. Route clicks and scrolling directly to the help view.
	a.tvApp.SetMouseCapture(func(event *tcell.EventMouse, action tview.MouseAction) (*tcell.EventMouse, tview.MouseAction) {
		switch action {
		case tview.MouseLeftDown, tview.MouseScrollUp, tview.MouseScrollDown:
			help.MouseHandler()(action, event, func(p tview.Primitive) { a.tvApp.SetFocus(p) })
			return nil, action
		}
		return event, action
	})
	help.SetDoneFunc(func(tcell.Key) {
		a.tvApp.SetMouseCapture(nil)
		pages.SwitchToPage(page).RemovePage(helpPage)
		a.tvApp.SetFocus(focus)
	})
	pages.AddAndSwitchToPage(helpPage, help, true)
	// A resized grid can hide its focused widget, so Pages may not transfer focus.
	a.tvApp.SetFocus(help)
}
