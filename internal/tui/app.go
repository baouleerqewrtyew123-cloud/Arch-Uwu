//go:build linux

// Package tui is the interactive front end. It uses only the standard
// library: raw terminal mode, ANSI truecolor and SGR mouse reporting.
package tui

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/arch-uwu/arch-uwu/internal/backup"
	"github.com/arch-uwu/arch-uwu/internal/engine"
	"github.com/arch-uwu/arch-uwu/internal/femboyness"
	"github.com/arch-uwu/arch-uwu/internal/humor"
	"github.com/arch-uwu/arch-uwu/internal/module"
	"github.com/arch-uwu/arch-uwu/internal/palette"
	"github.com/arch-uwu/arch-uwu/internal/privileged"
	"github.com/arch-uwu/arch-uwu/internal/registry"
)

// Version is shown in the UI; main overrides it.
var Version = "0.6.0"

// Every screen is laid out on a fixed 80x24 canvas that is centered in the
// real terminal.
const (
	canvasW = 80
	canvasH = 24
)

// Screen is one full-canvas view.
type Screen interface {
	Update(a *App, ev Event)
	View(a *App) []string
}

type hit struct {
	x0, y0, x1, y1 int // x1, y1 exclusive; absolute terminal cells
	fn             func(a *App, ev MouseEvent)
}

type quitEvent struct{}

type busyState struct {
	msg  string
	frac float64
}

// App is the whole UI state. It is only touched from the main loop.
type App struct {
	in, out *os.File
	w, h    int
	reg     *registry.Registry
	bk      *backup.Manager
	term    *terminal

	stack      []Screen
	modal      *Modal
	busy       *busyState
	pendingEnd bool
	hits       []hit
	frame      int
	last       string
	quit       bool
	events     chan Event
	home       string
	tagline    string

	// Cached system state; refreshed by Refresh, never during drawing.
	report    femboyness.Report
	hyprDet   module.Detection
	installed map[string]bool
	preset    palette.Preset
	mood      mascotMood // mood of the cat mascot (idle/happy/crying/working/curious)
	rev       int        // bumped by every Refresh; screens re-read derived data when it changes
}

// Run starts the TUI and blocks until the user quits.
func Run(reg *registry.Registry, bk *backup.Manager) (err error) {
	if !isTTY(os.Stdin) || !isTTY(os.Stdout) {
		return errors.New("arch-uwu needs an interactive terminal (use -status for plain output)")
	}
	t, err := makeRaw(os.Stdin)
	if err != nil {
		return err
	}
	home, _ := os.UserHomeDir()
	a := &App{
		in: os.Stdin, out: os.Stdout, reg: reg, bk: bk, home: home,
		events: make(chan Event, 128), tagline: humor.Tagline(),
	}
	a.term = t
	a.w, a.h = termSize(os.Stdout)

	io.WriteString(a.out, "\x1b[?1049h\x1b[?25l\x1b[?1000h\x1b[?1006h\x1b[2J")
	cleanup := func() {
		io.WriteString(a.out, "\x1b[?1006l\x1b[?1000l\x1b[?25h\x1b[?1049l")
		t.restore()
	}
	defer cleanup()
	defer func() { // restore the terminal even on a crash
		if r := recover(); r != nil {
			cleanup()
			panic(r)
		}
	}()

	sig := make(chan os.Signal, 4)
	signal.Notify(sig, syscall.SIGWINCH, syscall.SIGTERM, syscall.SIGHUP, syscall.SIGINT)
	defer signal.Stop(sig)
	go func() {
		for s := range sig {
			if s == syscall.SIGWINCH {
				a.events <- resizeEvent{}
			} else {
				a.events <- quitEvent{}
			}
		}
	}()
	go readInput(os.Stdin, a.events)
	go func() {
		for range time.Tick(100 * time.Millisecond) {
			select {
			case a.events <- tickEvent{}:
			default: // drop ticks when the loop is busy
			}
		}
	}()

	a.Refresh()
	a.push(newHome())
	for !a.quit {
		a.draw()
		a.handle(<-a.events)
	}
	return nil
}

// Refresh re-reads the real system state. It may run subprocesses, so it is
// called at startup and after operations, not on every frame.
func (a *App) Refresh() {
	a.rev++
	a.report = femboyness.Compute(a.reg.All)
	a.hyprDet = a.reg.Hyprland.Detect()
	a.installed = map[string]bool{}
	for _, app := range registry.Apps {
		a.installed[app.Name] = app.Installed()
	}
	a.preset = palette.Default()
	if p, ok := palette.ByID(a.reg.Hyprland.Preset()); ok {
		a.preset = p
	}
}

func (a *App) push(s Screen) { a.stack = append(a.stack, s) }
func (a *App) pop() {
	if len(a.stack) > 1 {
		a.stack = a.stack[:len(a.stack)-1]
	}
}
func (a *App) top() Screen { return a.stack[len(a.stack)-1] }

func (a *App) ox() int {
	if a.w > canvasW {
		return (a.w - canvasW) / 2
	}
	return 0
}

func (a *App) oy() int {
	if a.h > canvasH {
		return (a.h - canvasH) / 3
	}
	return 0
}

// hit registers a clickable rectangle in canvas coordinates.
func (a *App) hit(x, y, w, h int, fn func(a *App, ev MouseEvent)) {
	a.hits = append(a.hits, hit{a.ox() + x, a.oy() + y, a.ox() + x + w, a.oy() + y + h, fn})
}

// --- main loop ---------------------------------------------------------------

func (a *App) handle(ev Event) {
	switch e := ev.(type) {
	case resizeEvent:
		a.w, a.h = termSize(a.out)
		a.last = ""
		io.WriteString(a.out, "\x1b[2J")
	case tickEvent:
		a.frame++
	case progressEvent:
		if a.busy != nil {
			a.busy.frac, a.busy.msg = e.frac, e.msg
		}
	case doneEvent:
		a.busy = nil
		if a.mood == moodWork {
			a.mood = moodIdle
		}
		e.fn(a)
		if a.pendingEnd {
			a.quit = true
		}
	case quitEvent:
		if a.busy != nil {
			a.pendingEnd = true // never abandon a write half-way
		} else {
			a.quit = true
		}
	case KeyEvent:
		if e.Key == KeyCtrlC {
			if a.busy == nil {
				a.quit = true
			}
			return
		}
		if a.busy != nil {
			return
		}
		if a.modal != nil {
			a.modal.update(a, e)
			return
		}
		a.top().Update(a, e)
	case MouseEvent:
		if a.busy != nil {
			return
		}
		for i := len(a.hits) - 1; i >= 0; i-- {
			h := a.hits[i]
			if e.X >= h.x0 && e.X < h.x1 && e.Y >= h.y0 && e.Y < h.y1 {
				h.fn(a, e)
				return
			}
		}
		if a.modal == nil {
			a.top().Update(a, e)
		}
	}
}

func (a *App) draw() {
	a.hits = a.hits[:0]
	var lines []string
	switch {
	case a.w < canvasW || a.h < canvasH:
		lines = []string{
			"",
			paint(mocha.Yellow, fmt.Sprintf(" Terminal too small: need %dx%d, have %dx%d", canvasW, canvasH, a.w, a.h)),
			paint(mocha.Overlay1, " Resize the window (Ctrl-C quits)."),
		}
	default:
		var body []string
		switch {
		case a.busy != nil:
			body = a.busyView()
		case a.modal != nil:
			body = a.modal.view(a)
		default:
			body = a.top().View(a)
		}
		pre := strings.Repeat(" ", a.ox())
		for i := 0; i < a.oy(); i++ {
			lines = append(lines, "")
		}
		for _, l := range body {
			lines = append(lines, pre+l)
		}
	}
	for len(lines) < a.h {
		lines = append(lines, "")
	}
	lines = lines[:a.h]
	frame := "\x1b[H" + strings.Join(lines, "\x1b[K\r\n") + "\x1b[K"
	if frame == a.last {
		return
	}
	a.last = frame
	io.WriteString(a.out, frame)
}

// --- background work ---------------------------------------------------------

// async runs work off the UI goroutine. work reports progress and returns a
// function that is executed on the UI goroutine when it finishes.
func (a *App) async(msg string, work func(p engine.Progress) func(*App)) {
	a.busy = &busyState{msg: msg}
	a.mood = moodWork
	events := a.events
	go func() {
		fn := work(func(f float64, m string) { events <- progressEvent{f, m} })
		events <- doneEvent{fn}
	}()
}

var spinner = []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"}

func (a *App) busyView() []string {
	acc := a.preset
	msg := truncate(a.busy.msg, 54)
	body := []string{
		"",
		center(paint(acc.Accent, spinner[a.frame%len(spinner)])+" "+msg, 60),
		"",
	}
	body = append(body, a.mascotArtLines(60)...)
	body = append(body,
		"",
		center(bar(a.busy.frac, 40, acc.Accent, mocha.Surface1)+fmt.Sprintf(" %3d%%", int(a.busy.frac*100)), 60),
		"",
		center(paint(mocha.Overlay1, "please wait - do not close the terminal"), 60),
	)
	return place(box("Working — котик старается", body, 62, acc.Accent), 62)
}

// place centers a block on the canvas.
func place(block []string, w int) []string {
	top := (canvasH - len(block)) / 2
	if top < 0 {
		top = 0
	}
	left := strings.Repeat(" ", (canvasW-w)/2)
	out := make([]string, 0, canvasH)
	for i := 0; i < top; i++ {
		out = append(out, "")
	}
	for _, l := range block {
		out = append(out, left+l)
	}
	return out
}

// --- shared flows ------------------------------------------------------------

// planLines formats a list of planned changes for a confirmation dialog.
func (a *App) planLines(plans []engine.Plan) []string {
	var out []string
	for _, p := range plans {
		for _, c := range p.Changes {
			out = append(out, fmt.Sprintf("• %s  (%s)", shortPath(c.Path, a.home), c.Desc))
		}
	}
	if engine.NeedsRoot(plans) {
		out = append(out, "",
			"System files (marked 'needs sudo') are written as administrator.",
			"After you confirm, sudo asks for your password ONCE in this terminal.",
			"arch-uwu never sees or stores it and is not run as root.")
	}
	return out
}

// elevateFn asks sudo for the password on the real terminal (a test seam).
var elevateFn = privileged.Auth

// elevate hands the terminal to "sudo -v": the TUI leaves the alternate
// screen and raw mode, sudo prompts for the password itself, then the TUI
// comes back. Must run on the UI goroutine.
func (a *App) elevate() error {
	inputPaused.Store(true)
	defer inputPaused.Store(false)
	time.Sleep(120 * time.Millisecond) // let the reader settle
	io.WriteString(a.out, "\x1b[?1006l\x1b[?1000l\x1b[?25h\x1b[?1049l")
	if a.term != nil {
		a.term.restore()
	}
	io.WriteString(a.out, "arch-uwu needs administrator rights (sudo) to change system files.\r\n")
	err := elevateFn(os.Stdin, os.Stdout, os.Stderr)
	if t, rerr := makeRaw(os.Stdin); rerr == nil {
		a.term = t
	}
	io.WriteString(a.out, "\x1b[?1049h\x1b[?25l\x1b[?1000h\x1b[?1006h\x1b[2J")
	return err
}

func skippedLines(skipped map[string]string) []string {
	var out []string
	for id, why := range skipped {
		out = append(out, fmt.Sprintf("Skipped %s: %s", id, why))
	}
	return out
}

// runPlans backs up, applies and verifies in the background, then reports.
//
// jokes controls whether the result dialog may contain humor and the score;
// it is off for "restore defaults", where "Rice applied!" would be wrong.
func (a *App) runPlans(title, label string, jokes bool, build func() ([]engine.Plan, map[string]string, error)) {
	plans, skipped, err := build()
	if err != nil {
		a.info("Error", wrap(err.Error(), 66), mocha.Red)
		return
	}
	a.runPlanSet(title, label, jokes, plans, skipped)
}

// runPlanSet applies plans that were already built and shown to the user, so
// what is applied is exactly what was confirmed. If any file needs root,
// sudo is asked once before anything is written.
func (a *App) runPlanSet(title, label string, jokes bool, plans []engine.Plan, skipped map[string]string) {
	if engine.NeedsRoot(plans) {
		if err := a.elevate(); err != nil {
			a.info("Nothing was changed", append(wrap(err.Error(), 66), "", "No file was written."), mocha.Red)
			return
		}
	}
	a.async(title, func(p engine.Progress) func(*App) {
		res, err := engine.Run(context.Background(), a.bk, label, plans, p)
		return func(a *App) {
			a.Refresh()
			a.reg.Hyprland.Refresh() // editing drafts now mirror what is on disk
			a.showResult(res, err, skipped, jokes)
		}
	})
}

func (a *App) showResult(res *engine.Result, err error, skipped map[string]string, jokes bool) {
	var rb *engine.RollbackError
	switch {
	case errors.As(err, &rb):
		body := wrap(rb.Error(), 66)
		body = append(body, "", "Your files are back to how they were. Nothing was lost.")
		a.mood = moodCry
		a.info("Apply failed - rolled back", body, mocha.Red)
	case err != nil:
		a.mood = moodCry
		a.info("Error", wrap(err.Error(), 66), mocha.Red)
	case res.NoOp:
		a.mood = moodIdle
		a.info("Already up to date", append([]string{"Nothing needed changing."}, skippedLines(skipped)...), mocha.Blue)
	case jokes && a.report.Total == 100:
		a.mood = moodHappy
		a.info(a.report.Level, strings.Split(femboyness.Congrats, "\n"), a.preset.Accent)
	default:
		a.mood = moodHappy
		body := []string{}
		if s := humor.Success(); jokes && s != "" {
			body = append(body, s, "")
		}
		body = append(body, fmt.Sprintf("%d file(s) written, backup %s", len(res.Written), res.SnapshotID))
		for _, p := range res.Written {
			body = append(body, "• "+shortPath(p, a.home))
		}
		if jokes {
			body = append(body, "", fmt.Sprintf("Femboyness: %d%% (%s)", a.report.Total, a.report.Level))
			if s := humor.Percent(a.report.Total); s != "" {
				body = append(body, s)
			}
		}
		for _, w := range res.Warnings {
			body = append(body, "! "+w)
		}
		body = append(body, skippedLines(skipped)...)
		body = append(body, "", "Undo anytime: Backup & Restore.")
		a.info("Done", body, mocha.Green)
	}
}

// applyAll implements "Apply Full Rice" for every registered module.
func (a *App) applyAll() {
	plans, skipped, err := engine.Plans(a.reg.All)
	if err != nil {
		a.info("Error", wrap(err.Error(), 66), mocha.Red)
		return
	}
	if len(plans) == 0 {
		a.info("Nothing to do", append([]string{"Everything that can be applied is already applied."}, skippedLines(skipped)...), mocha.Blue)
		return
	}
	body := append([]string{"These files will be changed. They are backed up first:", ""}, a.planLines(plans)...)
	body = append(body, skippedLines(skipped)...)
	a.confirm("Apply Full Rice", body, "Apply", func(a *App) {
		a.runPlanSet("Applying rice", "apply full rice", true, plans, skipped)
	})
}

// wrap breaks s into lines of at most w cells, on spaces.
func wrap(s string, w int) []string {
	var out []string
	for _, para := range strings.Split(s, "\n") {
		line := ""
		for _, word := range strings.Fields(para) {
			switch {
			case line == "":
				line = word
			case visibleWidth(line)+1+visibleWidth(word) <= w:
				line += " " + word
			default:
				out = append(out, line)
				line = word
			}
		}
		out = append(out, line)
	}
	return out
}

// draw0 registers the hit areas of the current screen without printing
// (used by tests).
func (a *App) draw0() {
	a.hits = a.hits[:0]
	if a.modal != nil {
		a.modal.view(a)
		return
	}
	a.top().View(a)
}
