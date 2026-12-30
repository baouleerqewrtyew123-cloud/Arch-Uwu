package desktop_test

import (
	"bytes"
	"context"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/arch-uwu/arch-uwu/internal/modules/desktop"
	"github.com/arch-uwu/arch-uwu/internal/modules/themed"
)

func wallSandbox(t *testing.T) (home, cfg, state string) {
	home, cfg = sandbox(t)
	write(t, filepath.Join(cfg, "hypr", "hyprland.conf"), baseConf+"exec-once = swww-daemon\n")
	return home, cfg, desktop.StateDir()
}

func okChecks(t *testing.T, name string, cs []themedCheck) {
	t.Helper()
	for _, c := range cs {
		if !c.OK {
			t.Errorf("%s: check %q fails (%s)", name, c.Name, c.Detail)
		}
	}
}

type themedCheck = struct {
	Name   string
	OK     bool
	Detail string
}

func TestWallpaperApplyCheckIdempotentRemove(t *testing.T) {
	_, cfg, state := wallSandbox(t)
	mainBefore := read(filepath.Join(cfg, "hypr", "hyprland.conf"))
	w := desktop.NewWallpaper()
	w.S = desktop.WallSettings{Pick: "uwu-lavender-glow.png", Transition: "wipe", Duration: "2", FPS: "120", Interval: 15}
	if err := run(t, w, false); err != nil {
		t.Fatal(err)
	}
	for _, c := range w.Check() {
		if !c.OK {
			t.Errorf("check %q fails (%s)", c.Name, c.Detail)
		}
	}
	// The generated wallpaper is a real 1920x1080 PNG.
	b, _ := os.ReadFile(filepath.Join(state, "wallpapers", "uwu-lavender-glow.png"))
	img, err := png.Decode(bytes.NewReader(b))
	if err != nil || img.Bounds().Dx() != 1920 || img.Bounds().Dy() != 1080 {
		t.Fatalf("generated wallpaper is not a 1920x1080 png: %v", err)
	}
	if got := read(filepath.Join(state, "lockscreen.png")); got != string(b) {
		t.Error("lock screen copy differs from the wallpaper")
	}
	script := read(filepath.Join(state, "bin", "uwu-wallpaper"))
	for _, want := range []string{"PICK=uwu-lavender-glow.png", "TYPE=wipe", "DURATION=2", "FPS=120", "INTERVAL=15", "swww img"} {
		if !strings.Contains(script, want) {
			t.Errorf("script lacks %q", want)
		}
	}
	if st, _ := os.Stat(filepath.Join(state, "bin", "uwu-wallpaper")); st.Mode()&0o111 == 0 {
		t.Error("script is not executable")
	}
	if !strings.Contains(read(filepath.Join(cfg, "hypr", "arch-uwu-wallpaper.conf")), "exec-once = '"+filepath.Join(state, "bin", "uwu-wallpaper")+"' start") {
		t.Error("autostart line missing")
	}
	// Settings are read back from disk.
	w2 := desktop.NewWallpaper()
	if w2.S != w.S {
		t.Errorf("read back %+v want %+v", w2.S, w.S)
	}
	if plan, err := w.Plan(); err != nil || len(plan) != 0 {
		t.Fatalf("not idempotent: %v %v", plan, err)
	}
	// Changing a transition is an update of the script only.
	w.S.Transition = "grow"
	plan, _ := w.Plan()
	if len(plan) != 1 || !strings.HasSuffix(plan[0].Path, "uwu-wallpaper") {
		t.Fatalf("plan for a transition change: %+v", plan)
	}
	// Imported images survive Restore Defaults; everything of ours goes.
	write(t, filepath.Join(state, "wallpapers", "mine.jpg"), "jpg")
	if err := run(t, w, true); err != nil {
		t.Fatal(err)
	}
	if read(filepath.Join(cfg, "hypr", "hyprland.conf")) != mainBefore {
		t.Error("hyprland.conf not restored")
	}
	for _, f := range []string{"bin/uwu-wallpaper", "lockscreen.png"} {
		if _, err := os.Stat(filepath.Join(state, f)); err == nil {
			t.Errorf("%s still exists", f)
		}
	}
	if _, err := os.Stat(filepath.Join(state, "wallpapers", "mine.jpg")); err != nil {
		t.Error("the user's imported image was deleted")
	}
}

func TestWallpaperChecksSeeBrokenState(t *testing.T) {
	_, cfg, state := wallSandbox(t)
	w := desktop.NewWallpaper()
	w.S = desktop.WallSettings{Pick: "uwu-mocha-dusk.png", Transition: "fade", Duration: "1", FPS: "60"}
	if err := run(t, w, false); err != nil {
		t.Fatal(err)
	}
	failed := func(name string) bool {
		for _, c := range w.Check() {
			if c.Name == name {
				return !c.OK
			}
		}
		t.Fatalf("no check %q", name)
		return false
	}
	w.S.Transition = "wave" // selection differs from the script
	if !failed("script settings match the selection") {
		t.Error("stale script not noticed")
	}
	w.S.Transition = "fade"
	os.Remove(filepath.Join(state, "wallpapers", "uwu-mocha-dusk.png"))
	if !failed("the chosen wallpaper exists") {
		t.Error("missing image not noticed")
	}
	write(t, filepath.Join(cfg, "hypr", "hyprland.conf"), baseConf) // no include, no swww-daemon
	if !failed("Hyprland starts the wallpaper with the session") || !failed("swww-daemon is started with your session") {
		t.Error("missing autostart not noticed")
	}
}

func TestWallpaperNeedsSwwwAndSkipsInsteadOfInstalling(t *testing.T) {
	wallSandbox(t)
	themed.LookPath = func(n string) (string, error) {
		if n == "swww" {
			return "", os.ErrNotExist
		}
		return "/usr/bin/fake", nil
	}
	w := desktop.NewWallpaper()
	w.S.Pick = "random"
	nu := notUsable(t, w)
	if !strings.Contains(nu.Reason, "swww is not installed") {
		t.Errorf("reason: %s", nu.Reason)
	}
}

func TestWallpaperLuaMode(t *testing.T) {
	_, cfg, state := wallSandbox(t)
	user := "local mod = \"SUPER\"\nhl.exec_cmd(\"swww-daemon\")\n"
	toLua(t, cfg, user)
	w := desktop.NewWallpaper()
	w.S = desktop.WallSettings{Pick: "uwu-pastel-bokeh.png", Transition: "fade", Duration: "1", FPS: "60"}
	if err := run(t, w, false); err != nil {
		t.Fatal(err)
	}
	lua := filepath.Join(cfg, "hypr", "arch-uwu-wallpaper.lua")
	if !strings.Contains(read(filepath.Join(cfg, "hypr", "hyprland.lua")), `require("arch-uwu-wallpaper")`) {
		t.Fatal("not required")
	}
	if texlua, err := exec.LookPath("texlua"); err == nil {
		stub := filepath.Join(t.TempDir(), "stub.lua")
		write(t, stub, `local started, cmds = false, {}
hl = { on = function(ev, fn) assert(ev == "hyprland.start"); started = true; fn() end,
       exec_cmd = function(c) assert(type(c) == "string"); cmds[#cmds+1] = c end }
dofile(arg[1])
assert(started and #cmds == 1 and cmds[1]:find("uwu%-wallpaper' start", 1), "autostart wrong: " .. table.concat(cmds, "|"))`)
		if out, err := exec.Command(texlua, stub, lua).CombinedOutput(); err != nil {
			t.Fatalf("generated Lua fails: %v\n%s", err, out)
		}
	}
	for _, c := range w.Check() {
		if !c.OK && c.Name != "swww-daemon is started with your session" {
			t.Errorf("check %q fails (%s)", c.Name, c.Detail)
		}
	}
	if err := run(t, w, true); err != nil {
		t.Fatal(err)
	}
	if read(filepath.Join(cfg, "hypr", "hyprland.lua")) != user {
		t.Fatal("hyprland.lua not restored")
	}
	_ = state
}

// ---- the script itself, run by the real /bin/sh with a fake swww --------------

func scriptEnv(t *testing.T) (env []string, log string) {
	bin := t.TempDir()
	log = filepath.Join(t.TempDir(), "swww.log")
	write(t, filepath.Join(bin, "swww"), "#!/bin/sh\n[ \"$1\" = query ] && exit 0\necho \"$@\" >> '"+log+"'\n")
	os.Chmod(filepath.Join(bin, "swww"), 0o755)
	return append(os.Environ(), "PATH="+bin+":"+os.Getenv("PATH"), "XDG_RUNTIME_DIR="+t.TempDir()), log
}

func logLines(log string) []string {
	b, _ := os.ReadFile(log)
	var out []string
	for _, l := range strings.Split(strings.TrimSpace(string(b)), "\n") {
		if l != "" {
			out = append(out, l)
		}
	}
	return out
}

func waitLines(t *testing.T, log string, n int) []string {
	for i := 0; i < 100; i++ {
		if l := logLines(log); len(l) >= n {
			return l
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatalf("only %d swww calls, wanted %d: %v", len(logLines(log)), n, logLines(log))
	return nil
}

func TestWallpaperScriptRunsWithRealShell(t *testing.T) {
	_, _, state := wallSandbox(t)
	w := desktop.NewWallpaper()
	w.S = desktop.WallSettings{Pick: "uwu-mocha-dusk.png", Transition: "grow", Duration: "1.5", FPS: "144", Interval: 1}
	if err := run(t, w, false); err != nil {
		t.Fatal(err)
	}
	script := filepath.Join(state, "bin", "uwu-wallpaper")
	if out, err := exec.Command("sh", "-n", script).CombinedOutput(); err != nil {
		t.Fatalf("sh -n: %v %s", err, out)
	}
	env, log := scriptEnv(t)
	cmd := func(args ...string) *exec.Cmd { c := exec.Command(script, args...); c.Env = env; return c }
	env = append(env, "UWU_WALLPAPER_SLEEP=0.2")

	// once: exactly the swww call the UI promises.
	if out, err := cmd("once").CombinedOutput(); err != nil {
		t.Fatalf("once: %v %s", err, out)
	}
	want := "img " + filepath.Join(state, "wallpapers", "uwu-mocha-dusk.png") + " --transition-type grow --transition-duration 1.5 --transition-fps 144"
	if l := logLines(log); len(l) != 1 || l[0] != want {
		t.Fatalf("swww call:\n got  %v\n want %s", l, want)
	}
	// apply starts the auto-change loop in the background...
	if out, err := cmd("apply").CombinedOutput(); err != nil {
		t.Fatalf("apply: %v %s", err, out)
	}
	waitLines(t, log, 4) // once + apply + two timer ticks
	// ...and stop really stops it.
	if out, err := cmd("stop").CombinedOutput(); err != nil {
		t.Fatalf("stop: %v %s", err, out)
	}
	time.Sleep(300 * time.Millisecond)
	n := len(logLines(log))
	time.Sleep(700 * time.Millisecond)
	if m := len(logLines(log)); m != n {
		t.Fatalf("the loop kept running after stop (%d -> %d calls)", n, m)
	}
	// An unknown subcommand is a usage error, not a silent success.
	if err := cmd("bogus").Run(); err == nil {
		t.Error("bogus subcommand succeeded")
	}
}

func TestWallpaperRandomNeverRepeatsAndLoopStopsWhenScriptIsRemoved(t *testing.T) {
	_, _, state := wallSandbox(t)
	w := desktop.NewWallpaper()
	w.S = desktop.WallSettings{Pick: "random", Transition: "fade", Duration: "1", FPS: "60", Interval: 5}
	if err := run(t, w, false); err != nil {
		t.Fatal(err)
	}
	script := filepath.Join(state, "bin", "uwu-wallpaper")
	env, log := scriptEnv(t)
	env = append(env, "UWU_WALLPAPER_SLEEP=0.2")
	cmd := func(args ...string) *exec.Cmd { c := exec.Command(script, args...); c.Env = env; return c }
	for i := 0; i < 8; i++ {
		if out, err := cmd("once").CombinedOutput(); err != nil {
			t.Fatalf("%v %s", err, out)
		}
	}
	l := logLines(log)
	seen := map[string]bool{}
	for i, line := range l {
		f := strings.Fields(line)[1]
		seen[f] = true
		if i > 0 && f == strings.Fields(l[i-1])[1] {
			t.Fatalf("random picked the same image twice in a row: %s", f)
		}
	}
	if len(seen) < 3 {
		t.Errorf("random only used %d different images in 8 picks", len(seen))
	}
	if err := cmd("apply").Run(); err != nil {
		t.Fatal(err)
	}
	waitLines(t, log, 11)
	os.Remove(script) // Restore Defaults while the loop runs
	time.Sleep(600 * time.Millisecond)
	n := len(logLines(log))
	time.Sleep(700 * time.Millisecond)
	if m := len(logLines(log)); m != n {
		t.Fatalf("the loop survived the removal of its script (%d -> %d)", n, m)
	}
}

func TestWallpaperImportAndPreview(t *testing.T) {
	home, _, state := wallSandbox(t)
	src := filepath.Join(home, "my photo.png")
	if err := os.WriteFile(src, desktop.BuiltinBytes("uwu-mocha-dusk.png"), 0o644); err != nil {
		t.Fatal(err)
	}
	name, err := desktop.Import(src)
	if err != nil || name != "my_photo.png" {
		t.Fatalf("import: %q %v", name, err)
	}
	if n2, _ := desktop.Import(src); n2 != "my_photo-2.png" {
		t.Errorf("second import overwrote or misnamed: %s", n2)
	}
	if _, err := desktop.Import(filepath.Join(home, "notes.txt")); err == nil {
		t.Error("a non-image was imported")
	}
	if _, err := os.Stat(filepath.Join(state, "wallpapers", "my_photo.png")); err != nil {
		t.Error("imported file missing")
	}
	grid, ok := desktop.WallpaperPreview("my_photo.png", 32, 16)
	if !ok || len(grid) != 16 || len(grid[0]) != 32 {
		t.Fatalf("preview of imported png: %v", ok)
	}
	for _, b := range desktop.BuiltinWallpapers {
		g, ok := desktop.WallpaperPreview(b, 32, 16)
		if !ok || len(g) != 16 {
			t.Errorf("builtin %s: preview not usable", b)
		}
		if b == "uwu-lavender-glow.png" && ok && g[9][16] == g[0][0] {
			t.Error("lavender glow has no glow")
		}
	}
	write(t, filepath.Join(state, "wallpapers", "x.webp"), "RIFF")
	if _, ok := desktop.WallpaperPreview("x.webp", 8, 4); ok {
		t.Error("webp cannot be decoded by the standard library but a preview was claimed")
	}
	var imgs []string
	for _, im := range desktop.NewWallpaper().Images() {
		imgs = append(imgs, im.Name)
	}
	if !strings.Contains(strings.Join(imgs, ","), "my_photo.png") || !strings.Contains(strings.Join(imgs, ","), "uwu-pastel-stripes.png") {
		t.Errorf("images: %v", imgs)
	}
	_ = context.Background
}

func TestHyprlockWallpaperBackground(t *testing.T) {
	_, cfg, state := wallSandbox(t)
	m := mod(t, "hyprlock")
	m.SetOpt("layout", "lavender")
	m.SetOpt("background", "wallpaper")
	if err := run(t, m, false); err != nil {
		t.Fatal(err)
	}
	conf := read(filepath.Join(cfg, "hypr", "hyprlock.conf"))
	if !strings.Contains(conf, "path = "+filepath.Join(state, "lockscreen.png")) || !strings.Contains(conf, "blur_passes") {
		t.Fatalf("hyprlock.conf has no wallpaper background:\n%s", conf)
	}
	for _, c := range m.Check() {
		if !c.OK {
			t.Errorf("check %q fails (%s)", c.Name, c.Detail)
		}
	}
	os.Remove(filepath.Join(state, "lockscreen.png"))
	for _, c := range m.Check() {
		if c.Name == "lock screen background image exists" && c.OK {
			t.Error("missing image not noticed")
		}
	}
	// With no image at all the choice is refused, not faked.
	m2 := mod(t, "hyprlock")
	m2.SetOpt("layout", "lavender")
	m2.SetOpt("background", "wallpaper")
	if _, err := m2.Plan(); err == nil {
		t.Error("planned a wallpaper lock screen without an image")
	}
}
