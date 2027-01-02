package app

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

func TestHelpFollowsPageAndRestoresFocus(t *testing.T) {
	h := newHarness(t, defaultHandler)
	a := h.app
	w := a.view.Widgets
	open := func(want string) {
		h.typeText("?")
		h.waitFor("help showing "+want, func() bool {
			help, ok := a.tvApp.GetFocus().(*tview.TextView)
			return ok && strings.Contains(help.GetText(true), want)
		})
	}
	h.key(tcell.KeyTab)
	h.waitFor("stream table", w.LogStream.Table.HasFocus)
	open("Search log groups")
	h.key(tcell.KeyEscape)
	h.waitFor("back to streams", w.LogStream.Table.HasFocus)

	h.openEvents(1, 1)
	h.ui(func() { a.tvApp.SetFocus(w.LogEvent.Back) })
	open("JSON")
	h.typeText("op1?")
	h.waitFor("back to button", w.LogEvent.Back.HasFocus)
	if len(h.fake.callsOf("FilterLogEvents")) != 1 || a.prettyJSON {
		t.Fatal("page shortcuts ran behind help")
	}
}

func TestHelpAndQuitLeaveTextAndOpenDropDownsAlone(t *testing.T) {
	a := New(context.Background(), nil)
	capture := a.tvApp.GetInputCapture()
	if capture == nil {
		t.Fatal("missing shortcuts")
	}
	check := func() {
		for _, r := range "q?" {
			e := tcell.NewEventKey(tcell.KeyRune, r, tcell.ModNone)
			if capture(e) != e {
				t.Fatalf("%q intercepted", r)
			}
		}
	}
	w := a.view.Widgets
	for _, field := range []*tview.InputField{w.LogGroup.Search, w.LogEvent.FilterPattern, w.LogEvent.OutputFile} {
		a.tvApp.SetFocus(field)
		check()
	}
	setFocus := func(p tview.Primitive) { a.tvApp.SetFocus(p) }
	for _, dd := range []*tview.DropDown{w.LogEvent.StartMonth, w.LogEvent.OutputFormat} {
		a.tvApp.SetFocus(dd)
		dd.InputHandler()(tcell.NewEventKey(tcell.KeyEnter, 0, tcell.ModNone), setFocus)
		if !dd.IsOpen() {
			t.Fatal("dropdown did not open")
		}
		check()
		dd.InputHandler()(tcell.NewEventKey(tcell.KeyEscape, 0, tcell.ModNone), setFocus)
		if dd.IsOpen() {
			t.Fatal("dropdown did not close")
		}
	}
}

func TestQuitStopsApplication(t *testing.T) {
	a := New(context.Background(), nil)
	sim := tcell.NewSimulationScreen("UTF-8")
	a.tvApp.SetScreen(sim)
	done := make(chan error, 1)
	go func() { done <- a.Run() }()
	sim.InjectKey(tcell.KeyRune, 'q', tcell.ModNone)
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(2 * time.Second):
		a.Stop()
		t.Fatal("q did not stop the application")
	}
}

func (h *harness) click(widget tview.Primitive) {
	var x, y int
	h.ui(func() {
		left, top, width, height := widget.GetRect()
		x, y = left+width/2, top+height/2
	})
	h.sim.InjectMouse(x, y, tcell.Button1, tcell.ModNone)
	h.sim.InjectMouse(x, y, tcell.ButtonNone, tcell.ModNone)
}

func TestHelpKeepsFocusAcrossHeaderAndStatusClicks(t *testing.T) {
	h := newHarness(t, defaultHandler)
	w := h.app.view.Widgets
	h.click(w.Header)
	h.typeText("?")
	h.waitFor("help", func() bool { return h.app.view.Pages.HasPage(helpPage) })
	h.click(w.Status)
	h.key(tcell.KeyEscape)
	h.waitFor("back to groups", w.LogGroup.Table.HasFocus)
}

func TestHelpAfterSwitchingDropDownsWithMouse(t *testing.T) {
	h := newHarness(t, defaultHandler)
	h.openEvents(1, 1)
	a := h.app
	w := a.view.Widgets.LogEvent
	h.ui(func() { a.tvApp.SetFocus(w.OutputFormat) })
	h.key(tcell.KeyEnter)
	h.waitFor("open format", w.OutputFormat.IsOpen)
	h.click(w.StartYear)
	h.key(tcell.KeyEscape)
	h.typeText("?")
	h.waitFor("help", func() bool { return a.view.Pages.HasPage(helpPage) })

	// The previous drop-down must not receive clicks through help.
	h.click(w.StartYear)
	h.typeText("?")
	h.waitFor("back to year", func() bool {
		return !a.view.Pages.HasPage(helpPage) && w.StartYear.HasFocus() && !w.StartYear.IsOpen()
	})
}

func TestHelpHintKeepsAccountVisible(t *testing.T) {
	h := newHarness(t, defaultHandler)
	const header = "Profile: env  Region: us-east-1  Account: 123456789012"
	h.ui(func() {
		h.app.setHeader("[yellow]123456789012[-]")
		for _, want := range []string{header, header + "  ? Help"} {
			h.sim.SetSize(len(want), 24)
			h.app.tvApp.ForceDraw()
			var line strings.Builder
			for col := range want {
				r, _, _, _ := h.sim.GetContent(col, 0)
				line.WriteRune(r)
			}
			if line.String() != want {
				t.Errorf("header at width %d = %q, want %q", len(want), line.String(), want)
			}
		}
	})
}

func TestHelpWhenTheLogViewerIsHiddenByResize(t *testing.T) {
	h := newHarness(t, defaultHandler)
	h.openEvents(1, 1)
	a := h.app
	viewer := a.view.Widgets.LogEvent.ViewLog
	h.ui(func() {
		a.tvApp.SetFocus(viewer)
		h.sim.SetSize(120, 12)
		a.tvApp.ForceDraw()
	})
	h.typeText("?")
	h.waitFor("help", func() bool { return a.view.Pages.HasPage(helpPage) })
	h.ui(func() {
		h.sim.SetSize(120, 32)
		a.tvApp.ForceDraw()
	})
	h.key(tcell.KeyEscape)
	h.waitFor("back to log viewer", func() bool {
		return !a.view.Pages.HasPage(helpPage) && viewer.HasFocus()
	})
}
