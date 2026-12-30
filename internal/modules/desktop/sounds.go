package desktop

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/arch-uwu/arch-uwu/internal/fsx"
	"github.com/arch-uwu/arch-uwu/internal/module"
	"github.com/arch-uwu/arch-uwu/internal/modules/themed"
	"github.com/arch-uwu/arch-uwu/internal/palette"
)

const soundID = "sounds"

// SoundEvent is a sound arch-uwu itself plays. Only these two have a hook:
// there is no system-wide "error"/"notification"/"complete" sound daemon, so
// those events are covered only by the freedesktop sound theme that GTK
// (libcanberra) applications read from settings.ini.
type SoundEvent struct{ ID, Label, ThemeName, When string }

var SoundEvents = []SoundEvent{
	{"login", "Login", "desktop-login", "when the Hyprland session starts"},
	{"greeting", "Greeting", "service-login", "2 s after the session started"},
}

var SoundVolumes = []int{25, 50, 75, 100}

// SoundSettings is what the user selects.
type SoundSettings struct {
	Theme           string // "keep" or a sound theme name
	Events          string // gtk-enable-event-sounds: keep|on|off
	Login, Greeting string // off|theme|custom
	Volume          int    // percent (pw-play, paplay; aplay has no volume)
}

func DefaultSounds() SoundSettings {
	return SoundSettings{Theme: "keep", Events: "keep", Login: "off", Greeting: "off", Volume: 50}
}

func (s SoundSettings) mode(ev string) string {
	if ev == "login" {
		return s.Login
	}
	return s.Greeting
}

func (s SoundSettings) off() bool {
	return s.Theme == "keep" && s.Events == "keep" && s.Login == "off" && s.Greeting == "off"
}

type Sounds struct{ S SoundSettings }

func NewSounds() *Sounds { s := &Sounds{S: DefaultSounds()}; s.Refresh(); return s }

func (s *Sounds) ID() string                { return soundID }
func (s *Sounds) Name() string              { return "Sounds" }
func (s *Sounds) Category() module.Category { return module.CatSounds }

func soundRoots() []string { return []string{filepath.Join(dataHome(), "sounds"), "/usr/share/sounds"} }

// SoundThemes lists freedesktop sound themes (directories with index.theme).
func SoundThemes() []string {
	seen := map[string]bool{}
	var out []string
	for _, r := range soundRoots() {
		ents, _ := os.ReadDir(r)
		for _, e := range ents {
			if themeNameRe.MatchString(e.Name()) && !seen[e.Name()] && exists(filepath.Join(r, e.Name(), "index.theme")) {
				seen[e.Name()] = true
				out = append(out, e.Name())
			}
		}
	}
	return out
}

func themeSound(theme, name string) string {
	for _, r := range soundRoots() {
		for _, sub := range []string{"stereo", ""} {
			for _, ext := range []string{".oga", ".ogg", ".wav"} {
				if p := filepath.Join(r, theme, sub, name+ext); fileExists(p) {
					return p
				}
			}
		}
	}
	return ""
}

func customDir() string { return filepath.Join(StateDir(), "sounds") }

func customSound(ev string) string {
	m, _ := filepath.Glob(filepath.Join(customDir(), ev+".*"))
	if len(m) > 0 {
		return m[0]
	}
	return ""
}

// SoundFile resolves the file an event plays (empty if unavailable).
func (s *Sounds) SoundFile(ev SoundEvent, mode string) string {
	switch mode {
	case "custom":
		return customSound(ev.ID)
	case "theme":
		th := s.S.Theme
		if th == "keep" {
			th = "freedesktop"
		}
		return themeSound(th, ev.ThemeName)
	}
	return ""
}

// ImportSound copies the user's own file for an event (replacing the previous
// import for that event). The folder is arch-uwu's own.
func ImportSound(ev, src string) error {
	ext := strings.ToLower(filepath.Ext(src))
	if indexOf([]string{".oga", ".ogg", ".wav", ".mp3", ".flac"}, ext) < 0 {
		return errors.New("not a sound file (oga, ogg, wav, mp3, flac)")
	}
	b, err := os.ReadFile(src)
	if err != nil || len(b) == 0 || len(b) > 32<<20 {
		return errors.New("cannot read the file, or it is empty / larger than 32 MiB")
	}
	if err := os.MkdirAll(customDir(), 0o755); err != nil {
		return err
	}
	old, _ := filepath.Glob(filepath.Join(customDir(), ev+".*"))
	for _, o := range old {
		os.Remove(o)
	}
	return fsx.WriteAtomic(filepath.Join(customDir(), ev+ext), b, 0o644)
}

// Player picks pw-play, paplay or aplay (whichever exists) and returns the
// command words that play file at the volume (aplay cannot set one).
func Player(file string, vol int) []string {
	if _, err := themed.LookPath("pw-play"); err == nil {
		return []string{"pw-play", fmt.Sprintf("--volume=%.2f", float64(vol)/100), file}
	}
	if _, err := themed.LookPath("paplay"); err == nil {
		return []string{"paplay", fmt.Sprintf("--volume=%d", vol*65536/100), file}
	}
	if _, err := themed.LookPath("aplay"); err == nil {
		return []string{"aplay", "-q", file}
	}
	return nil
}

// Preview plays the sound of an event once.
func (s *Sounds) Preview(ctx context.Context, ev SoundEvent, mode string) error {
	f := s.SoundFile(ev, mode)
	if f == "" {
		return errors.New("no sound file for " + ev.Label + " in that mode")
	}
	p := Player(f, s.S.Volume)
	if p == nil {
		return errors.New("none of pw-play, paplay, aplay is installed")
	}
	cctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	return themed.Run(cctx, p[0], p[1:]...)
}

func quoteWords(w []string) string {
	var q []string
	for _, x := range w {
		q = append(q, shQuote(x))
	}
	return strings.Join(q, " ")
}

func soundHypr() string { return filepath.Join(hyprDir(), hyprFile(soundID)) }

func (s *Sounds) hyprText() (string, error) {
	var cmds []string
	for _, ev := range SoundEvents {
		m := s.S.mode(ev.ID)
		if m == "off" {
			continue
		}
		f := s.SoundFile(ev, m)
		if f == "" {
			return "", fmt.Errorf("%s: no %s sound file found", ev.Label, m)
		}
		p := Player(f, s.S.Volume)
		if p == nil {
			return "", &module.NotUsableError{Module: soundID, Reason: "none of pw-play, paplay, aplay is installed (arch-uwu never installs programs)"}
		}
		c := quoteWords(p)
		if ev.ID == "greeting" {
			c = "sh -c " + shQuote("sleep 2; "+c)
		}
		cmds = append(cmds, c)
	}
	cm := hyprCmt(hyprDir())
	return fmt.Sprintf("%s %s - session sounds\n%s uwu-opts: login=%s greeting=%s volume=%d\n%s",
		cm, themed.Header, cm, s.S.Login, s.S.Greeting, s.S.Volume, execOnce(cmds...)), nil
}

func (s *Sounds) gtkEdits() []themed.Edit {
	re := regexp.MustCompile(`^\s*gtk-(sound-theme-name|enable-event-sounds)\s*=`)
	mk := func(label, sub string) themed.Edit {
		return themed.ShadowEdit(label,
			func(string) string { d, _ := os.UserConfigDir(); return filepath.Join(d, sub, "settings.ini") },
			soundID,
			func(lines []string) ([]bool, error) {
				hit := make([]bool, len(lines))
				for i, l := range lines {
					hit[i] = re.MatchString(l)
				}
				return hit, nil
			},
			func(string, palette.Preset, themed.Opts) string {
				b := "[Settings]"
				if s.S.Theme != "keep" {
					b += "\ngtk-sound-theme-name=" + s.S.Theme
				}
				if s.S.Events != "keep" {
					b += "\ngtk-enable-event-sounds=" + map[string]string{"on": "1", "off": "0"}[s.S.Events]
				}
				return b
			})
	}
	return []themed.Edit{mk("GTK 3 settings.ini sound theme", "gtk-3.0"), mk("GTK 4 settings.ini sound theme", "gtk-4.0")}
}

func (s *Sounds) gtkWanted() bool  { return s.S.Theme != "keep" || s.S.Events != "keep" }
func (s *Sounds) hookWanted() bool { return s.S.Login != "off" || s.S.Greeting != "off" }

// Refresh loads the applied settings from the real files.
func (s *Sounds) Refresh() {
	s.S = DefaultSounds()
	cfg, _ := os.UserConfigDir()
	if ini, ok := readFile(filepath.Join(cfg, "gtk-3.0", "settings.ini")); ok {
		if m := regexp.MustCompile(`(?m)^gtk-sound-theme-name=(\S+)`).FindStringSubmatch(ini); m != nil {
			s.S.Theme = m[1]
		}
		if m := regexp.MustCompile(`(?m)^gtk-enable-event-sounds=([01])`).FindStringSubmatch(ini); m != nil {
			s.S.Events = map[string]string{"1": "on", "0": "off"}[m[1]]
		}
	}
	if src, ok := readFile(soundHypr()); ok && ownFile(soundHypr()) {
		o := parseOptsLine(src)
		if v := o["login"]; v != "" {
			s.S.Login = v
		}
		if v := o["greeting"]; v != "" {
			s.S.Greeting = v
		}
		if v, err := strconv.Atoi(o["volume"]); err == nil {
			s.S.Volume = v
		}
	}
}

func (s *Sounds) Detect() module.Detection {
	d := module.Detection{ConfigDir: StateDir(), ConfigFound: true, Installed: Player("x", 50) != nil}
	if !d.Installed {
		d.Note = "none of pw-play, paplay, aplay is installed (previews and session sounds need one)"
	}
	return d
}

func (s *Sounds) Paths() []string {
	cfg, _ := os.UserConfigDir()
	return []string{soundHypr(), hyprMain(hyprDir()),
		filepath.Join(cfg, "gtk-3.0", "settings.ini"), filepath.Join(cfg, "gtk-4.0", "settings.ini")}
}

func (s *Sounds) Plan() ([]module.Change, error) {
	if s.S.off() {
		return s.Remove()
	}
	if s.S.Theme != "keep" && indexOf(SoundThemes(), s.S.Theme) < 0 {
		return nil, fmt.Errorf("sound theme %q is not installed (arch-uwu never installs themes)", s.S.Theme)
	}
	var ch []module.Change
	add := func(c *module.Change, err error) error {
		if err != nil {
			return err
		}
		if c != nil {
			ch = append(ch, *c)
		}
		return nil
	}
	for _, e := range s.gtkEdits() {
		var err error
		if s.gtkWanted() {
			err = add(editChange(e, nil))
		} else {
			err = add(editRemoval(e))
		}
		if err != nil {
			return nil, err
		}
	}
	inc := hyprIncludeEdit("Hyprland config plays the session sounds", soundID)
	if s.hookWanted() {
		if err := hyprUsable(); err != nil {
			return nil, &module.NotUsableError{Module: soundID, Reason: err.Error()}
		}
		if err := hyprRequires(soundID)("", nil); err != nil {
			return nil, &module.NotUsableError{Module: soundID, Reason: err.Error()}
		}
		body, err := s.hyprText()
		if err != nil {
			return nil, err
		}
		if cur, ok := readFile(soundHypr()); !ok || cur != body {
			ch = append(ch, module.Change{Path: soundHypr(), Content: []byte(body), Mode: 0o644, Desc: "session sounds (exec-once)"})
		}
		if err := add(editChange(inc, nil)); err != nil {
			return nil, err
		}
	} else if ownFile(soundHypr()) {
		ch = append(ch, module.Change{Path: soundHypr(), Delete: true, Desc: "delete (generated by arch-uwu)"})
		if err := add(editRemoval(inc)); err != nil {
			return nil, err
		}
	}
	return ch, nil
}

func (s *Sounds) Remove() ([]module.Change, error) {
	var ch []module.Change
	for _, e := range s.gtkEdits() {
		c, err := editRemoval(e)
		if err != nil {
			return nil, err
		}
		if c != nil {
			ch = append(ch, *c)
		}
	}
	if ownFile(soundHypr()) {
		ch = append(ch, module.Change{Path: soundHypr(), Delete: true, Desc: "delete (generated by arch-uwu)"})
		c, err := editRemoval(hyprIncludeEdit("", soundID))
		if err != nil {
			return nil, err
		}
		if c != nil {
			ch = append(ch, *c)
		}
	}
	return ch, nil
}

func (s *Sounds) Check() []module.Check {
	if s.S.off() {
		return nil
	}
	var out []module.Check
	add := func(n string, ok bool, d string) { out = append(out, module.Check{Name: n, OK: ok, Detail: d}) }
	if s.gtkWanted() {
		for _, e := range s.gtkEdits() {
			add(e.Label+" is applied", editApplied(e, nil), "")
		}
	}
	if s.S.Theme != "keep" {
		add("sound theme is installed", indexOf(SoundThemes(), s.S.Theme) >= 0, s.S.Theme)
	}
	if s.hookWanted() {
		hf, _ := readFile(soundHypr())
		main, _ := readFile(hyprMain(hyprDir()))
		add("Hyprland plays the session sounds", ownFile(soundHypr()) && fsx.HasBlock(main, hyprCmt(hyprDir()), soundID), soundHypr())
		for _, ev := range SoundEvents {
			m := s.S.mode(ev.ID)
			if m == "off" {
				continue
			}
			f := s.SoundFile(ev, m)
			add(ev.Label+" sound file exists and is wired", f != "" && strings.Contains(hf, shQuote(f)), f)
		}
		add("a sound player is installed", Player("x", 50) != nil, "pw-play, paplay or aplay")
	}
	return out
}
