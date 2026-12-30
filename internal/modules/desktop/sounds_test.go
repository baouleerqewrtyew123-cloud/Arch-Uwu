package desktop_test

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/arch-uwu/arch-uwu/internal/modules/desktop"
	"github.com/arch-uwu/arch-uwu/internal/modules/themed"
)

func soundSandbox(t *testing.T) (home, cfg, state string, calls *[]string) {
	home, cfg = sandbox(t)
	snd := filepath.Join(home, ".local", "share", "sounds", "freedesktop")
	write(t, filepath.Join(snd, "index.theme"), "[Sound Theme]\n")
	write(t, filepath.Join(snd, "stereo", "desktop-login.oga"), "a")
	write(t, filepath.Join(snd, "stereo", "service-login.oga"), "b")
	for p, c := range userFiles(cfg) {
		write(t, p, c)
	}
	var log []string
	themed.Run = func(_ context.Context, n string, a ...string) error {
		log = append(log, n+" "+strings.Join(a, " "))
		return nil
	}
	return home, cfg, desktop.StateDir(), &log
}

func TestSoundsConfApplyCheckPreviewRemove(t *testing.T) {
	home, cfg, state, calls := soundSandbox(t)
	before := map[string]string{}
	for p := range userFiles(cfg) {
		before[p] = read(p)
	}
	mainBefore := read(filepath.Join(cfg, "hypr", "hyprland.conf"))
	s := desktop.NewSounds()
	s.S = desktop.SoundSettings{Theme: "freedesktop", Events: "off", Login: "theme", Greeting: "theme", Volume: 75}
	if err := run(t, s, false); err != nil {
		t.Fatal(err)
	}
	for _, c := range s.Check() {
		if !c.OK {
			t.Errorf("check %q fails (%s)", c.Name, c.Detail)
		}
	}
	hf := read(filepath.Join(cfg, "hypr", "arch-uwu-sounds.conf"))
	login := filepath.Join(home, ".local", "share", "sounds", "freedesktop", "stereo", "desktop-login.oga")
	if !strings.Contains(hf, "exec-once = 'pw-play' '--volume=0.75' '"+login+"'") || !strings.Contains(hf, "sleep 2;") {
		t.Errorf("hypr file wrong:\n%s", hf)
	}
	ini := read(filepath.Join(cfg, "gtk-3.0", "settings.ini"))
	if !strings.Contains(ini, "gtk-sound-theme-name=freedesktop") || !strings.Contains(ini, "gtk-enable-event-sounds=0") || !strings.Contains(ini, "gtk-font-name=Sans 10") {
		t.Errorf("settings.ini wrong:\n%s", ini)
	}
	if got := desktop.NewSounds().S; got != s.S {
		t.Errorf("read back %+v want %+v", got, s.S)
	}
	if plan, err := s.Plan(); err != nil || len(plan) != 0 {
		t.Fatalf("not idempotent: %v %v", plan, err)
	}
	// Preview plays through the real player seam; volume is applied.
	if err := s.Preview(context.Background(), desktop.SoundEvents[0], "theme"); err != nil {
		t.Fatal(err)
	}
	if last := (*calls)[len(*calls)-1]; last != "pw-play --volume=0.75 "+login {
		t.Errorf("preview call: %s", last)
	}
	// Custom file: import, switch login to it.
	src := filepath.Join(home, "ding.wav")
	write(t, src, "RIFF")
	if err := desktop.ImportSound("login", src); err != nil {
		t.Fatal(err)
	}
	if desktop.ImportSound("login", filepath.Join(home, "x.txt")) == nil {
		t.Error("non-sound imported")
	}
	s.S.Login = "custom"
	if err := run(t, s, false); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(read(filepath.Join(cfg, "hypr", "arch-uwu-sounds.conf")), filepath.Join(state, "sounds", "login.wav")) {
		t.Error("custom file not wired")
	}
	// Turning the hooks off removes the Hyprland file and block, GTK stays.
	s.S.Login, s.S.Greeting = "off", "off"
	if err := run(t, s, false); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(cfg, "hypr", "arch-uwu-sounds.conf")); err == nil {
		t.Error("hook file not removed")
	}
	if read(filepath.Join(cfg, "hypr", "hyprland.conf")) != mainBefore {
		t.Error("main config not restored after hooks off")
	}
	if err := run(t, s, true); err != nil {
		t.Fatal(err)
	}
	for p, b := range before {
		if read(p) != b {
			t.Errorf("%s not restored", p)
		}
	}
	if _, err := os.Stat(filepath.Join(state, "sounds", "login.wav")); err != nil {
		t.Error("the user's imported sound was deleted")
	}
}

func TestSoundsPlayerFallbackAndMissing(t *testing.T) {
	_, _, _, _ = soundSandbox(t)
	have := map[string]bool{"paplay": true}
	themed.LookPath = func(n string) (string, error) {
		if have[n] {
			return "/usr/bin/" + n, nil
		}
		return "", os.ErrNotExist
	}
	if p := desktop.Player("/f.oga", 50); p[0] != "paplay" || p[1] != "--volume=32768" {
		t.Errorf("paplay: %v", p)
	}
	have = map[string]bool{"aplay": true}
	if p := desktop.Player("/f.oga", 50); p[0] != "aplay" {
		t.Errorf("aplay: %v", p)
	}
	have = map[string]bool{}
	s := desktop.NewSounds()
	s.S.Login = "theme"
	s.S.Theme = "freedesktop"
	notUsable(t, s)
	if err := s.Preview(context.Background(), desktop.SoundEvents[0], "theme"); err == nil {
		t.Error("preview without a player succeeded")
	}
	// A theme without the sound is refused, not faked.
	have = map[string]bool{"pw-play": true}
	s.S.Greeting = "custom"
	if _, err := s.Plan(); err == nil {
		t.Error("custom greeting without a file was planned")
	}
	s.S = desktop.SoundSettings{Theme: "nope", Events: "keep", Login: "off", Greeting: "off", Volume: 50}
	if _, err := s.Plan(); err == nil {
		t.Error("missing theme accepted")
	}
}

func TestSoundsLuaMode(t *testing.T) {
	_, cfg, _, _ := soundSandbox(t)
	toLua(t, cfg, "local mod = 1\n")
	s := desktop.NewSounds()
	s.S = desktop.SoundSettings{Theme: "keep", Events: "keep", Login: "theme", Greeting: "off", Volume: 100}
	if err := run(t, s, false); err != nil {
		t.Fatal(err)
	}
	lua := filepath.Join(cfg, "hypr", "arch-uwu-sounds.lua")
	if texlua, err := exec.LookPath("texlua"); err == nil {
		stub := filepath.Join(t.TempDir(), "stub.lua")
		write(t, stub, `local cmds = {}
hl = { on = function(ev, fn) assert(ev == "hyprland.start"); fn() end, exec_cmd = function(c) cmds[#cmds+1] = c end }
dofile(arg[1])
assert(#cmds == 1 and cmds[1]:find("pw%-play") and cmds[1]:find("desktop%-login"), table.concat(cmds, "|"))`)
		if out, err := exec.Command(texlua, stub, lua).CombinedOutput(); err != nil {
			t.Fatalf("Lua fails: %v %s", err, out)
		}
	}
	for _, c := range s.Check() {
		if !c.OK {
			t.Errorf("check %q fails (%s)", c.Name, c.Detail)
		}
	}
	if err := run(t, s, true); err != nil {
		t.Fatal(err)
	}
	if read(filepath.Join(cfg, "hypr", "hyprland.lua")) != "local mod = 1\n" {
		t.Error("hyprland.lua not restored")
	}
}
