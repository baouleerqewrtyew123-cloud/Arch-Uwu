import os, pty, re, select, struct, fcntl, termios, time, sys, shutil, tempfile

SP = os.environ.get("UWU_TMP", "/tmp")
BIN = sys.argv[1] if len(sys.argv) > 1 else "./arch-uwu"
ANSI = re.compile(r"\x1b\[[0-9;?<]*[A-Za-z]")

root = tempfile.mkdtemp(prefix="uwu-home-", dir=SP)
cfg = f"{root}/.config/hypr"
os.makedirs(cfg)
USER_CONF = "monitor=,preferred,auto,1\n$mod = SUPER\nbind = $mod, Q, killactive\n"
open(f"{cfg}/hyprland.conf", "w").write(USER_CONF)
os.makedirs(f"{root}/bin")
fake = f"{root}/bin/Hyprland"
open(fake, "w").write("#!/bin/sh\nexit 0\n")
os.chmod(fake, 0o755)

# Fake apps: the smoke test only proves arch-uwu's own behaviour, never the apps'.
for name, body in {
    "kitty": "exit 0", "waybar": "exit 0", "fish": "exit 0", "fastfetch": "exit 0", "rofi": "exit 0",
    "pkill": "exit 0", "pgrep": "exit 1",
    "fc-list": "echo 'JetBrainsMono Nerd Font,JetBrainsMono NF'",
    "cava": "exit 0", "tmux": "exit 0", "yazi": "exit 0",
}.items():
    open(f"{root}/bin/{name}", "w").write("#!/bin/sh\n" + body + "\n")
    os.chmod(f"{root}/bin/{name}", 0o755)
WB = f"{root}/.config/waybar"
os.makedirs(WB)
USER_WB = '// my own bar\n{ "layer": "top", "modules-left": ["clock"] }\n'
open(f"{WB}/config", "w").write(USER_WB)
open(f"{WB}/style.css", "w").write("window { color: red; }\n")

env = {
    "HOME": root, "PATH": f"{root}/bin:/usr/bin:/bin", "TERM": "xterm-256color",
    "XDG_CONFIG_HOME": f"{root}/.config", "XDG_DATA_HOME": f"{root}/.local/share",
}

def spawn(cols, rows):
    pid, fd = pty.fork()
    if pid == 0:
        os.execve(BIN, [BIN], env)
    fcntl.ioctl(fd, termios.TIOCSWINSZ, struct.pack("HHHH", rows, cols, 0, 0))
    os.kill(pid, 28)  # SIGWINCH so the app re-reads the size
    return pid, fd

buf = ""
def pump(fd, t=0.5):
    global buf
    end = time.time() + t
    while time.time() < end:
        r, _, _ = select.select([fd], [], [], 0.05)
        if r:
            try:
                d = os.read(fd, 65536)
            except OSError:
                return
            if not d:
                return
            buf += d.decode("utf-8", "replace")

def screen():
    return ANSI.sub("", buf)

def expect(fd, text, t=4.0):
    end = time.time() + t
    while time.time() < end:
        pump(fd, 0.2)
        if text in screen():
            return True
    print("TIMEOUT waiting for:", repr(text))
    print("--- last screen text ---")
    print(screen()[-1500:])
    return False

def send(fd, s):
    os.write(fd, s.encode())
    pump(fd, 0.3)

def clear():
    global buf
    buf = ""

fails = []
def check(name, ok):
    print(("PASS " if ok else "FAIL ") + name)
    if not ok:
        fails.append(name)

# ---- 1. too small terminal --------------------------------------------------
pid, fd = spawn(60, 20)
check("small terminal message", expect(fd, "Terminal too small"))
os.write(fd, b"\x03")
pump(fd, 0.5)
os.waitpid(pid, 0)

# ---- 2. full flow at 100x30 ---------------------------------------------------
buf = ""
pid, fd = spawn(100, 30)
check("home renders banner", expect(fd, "THE ULTIMATE RICE ENGINE"))
check("femboyness 0% on a clean system", "FEMBOYNESS: 0%" in screen())
check("wallpapers and animations are active", "Wallpapers" in screen() and "Animation Settings" in screen())
check("hyprland detected as installed", "installed, not running" in screen())

# Wallpaper, cursor/sound and animation screens open and show real rows.
for n, text in ((4, "Import my image"), (5, "Apply cursor"), (6, "Intensity")):
    clear()
    for _ in range(n): send(fd, "\x1b[B")
    send(fd, "\r")
    check("screen %d opens" % n, expect(fd, text))
    clear(); send(fd, "\x1b")
    for _ in range(n): send(fd, "\x1b[A")

# Every entry before Femboyness is active now: Down x7 from item 1 lands on item 8.
clear()
for _ in range(7): send(fd, "\x1b[B")
send(fd, "\r")
check("Down x7 lands on Femboyness", expect(fd, "computed from the real config files"))
check("femboyness screen marks hyprland 0.0/15", "0.0/15" in screen())
clear(); send(fd, "\x1b")  # Esc
for _ in range(7): send(fd, "\x1b[A")  # back to item 1
send(fd, "\r")
check("enter opens Hyprland screen", expect(fd, "Border thickness"))
check("preview rows disabled without a session", "Preview Changes (unavailable)" in screen())

# Edit a value: select "Border radius" (Down x2), change right x3 => 15
clear()
send(fd, "\x1b[B"); send(fd, "\x1b[B")
send(fd, "\x1b[C"); send(fd, "\x1b[C"); send(fd, "\x1b[C")
check("value changes on arrow keys", "15 px" in screen())

# Up from first row wraps to last enabled action: Apply to config.
clear()
for _ in range(2): send(fd, "\x1b[A")  # back to row 0
send(fd, "\x1b[A")                     # wrap -> Apply
send(fd, "\r")
check("confirm dialog lists files", expect(fd, "These files will be changed"))
check("dialog names arch-uwu.conf", "arch-uwu.conf" in screen())
clear(); send(fd, "y")
check("result dialog after apply", expect(fd, "file(s) written"))
send(fd, "\r")

conf = open(f"{cfg}/arch-uwu.conf").read()
main = open(f"{cfg}/hyprland.conf").read()
check("generated file exists with header", conf.startswith("# managed by arch-uwu"))
check("rounding 15 written", "rounding = 15" in conf)
check("user config untouched above the block", main.startswith(USER_CONF))
check("one managed source line", main.count("source = ") == 1 and "arch-uwu.conf" in main)
bk = os.listdir(f"{root}/.local/share/arch-uwu/backups")
check("a backup snapshot was created", len(bk) == 1)

# Score now > 0 and visible on home.
clear(); send(fd, "\x1b")
pump(fd, 0.5)
check("home shows nonzero femboyness", re.search(r"FEMBOYNESS: (\d+)%", screen()) and int(re.search(r"FEMBOYNESS: (\d+)%", screen()).group(1)) >= 12)

# ---- 3. mouse: click "Backup & Restore" ----------------------------------------
# canvas 80x24 centered in 100x30 => ox=10, oy=(30-24)/3=2; menu rows start at canvas y=9
clear()
ox, oy = 10, 2
item9_y = oy + 9 + 8          # 9th item (index 8)
os.write(fd, f"\x1b[<0;{ox+5};{item9_y+1}M".encode()); pump(fd, 0.5)
check("mouse click opens Backup & Restore", expect(fd, "a backup is made automatically"))
check("backup list shows the snapshot", "hyprland settings" in screen())

# ---- 4. Restore Defaults via keyboard ----------------------------------------
clear(); send(fd, "d")
check("restore defaults confirm", expect(fd, "Remove everything arch-uwu added"))
clear(); send(fd, "y")
check("restore defaults done", expect(fd, "file(s) written"))
send(fd, "\r")
main2 = open(f"{cfg}/hyprland.conf").read()
check("hyprland.conf identical to the original", main2 == USER_CONF)
check("generated file removed", not os.path.exists(f"{cfg}/arch-uwu.conf"))

# ---- 4b. Terminal / Bar / Launcher screen: keyboard, mouse, replace-confirmation --
clear(); send(fd, "\x1b")   # backup screen -> home
send(fd, "2"); send(fd, "\r")
check("themes screen opens", expect(fd, "Cat logo"))
check("themes screen lists waybar layout", "Layout" in screen() and "keep my config" in screen())
check("kitty font option listed", "Font" in screen())
# mouse: click the Cat logo row (flat row 7 => canvas y 3+7+1) and the value cycles
clear()
os.write(fd, f"\x1b[<0;{ox+5};{oy+11+1}M".encode()); pump(fd, 0.5)
check("mouse click on the cat row cycles the logo", expect(fd, "‹ Sitting"))
# keyboard: walk to the Layout row (index 9) and change it
# the click selected row 7 (cat); the Layout row is 2 below it
for _ in range(2): send(fd, "\x1b[B")
clear(); send(fd, "\x1b[C")
check("right arrow changes the waybar layout", expect(fd, "‹ Top"))
check("details warn that the config is replaced", "replaces your Waybar" in screen())
clear(); send(fd, "\x1b[A"); send(fd, "\r")   # up to the Waybar row, apply it
check("confirm names the replaced file", expect(fd, "REPLACES your own file"))
clear(); send(fd, "y")
check("waybar apply result", expect(fd, "file(s) written"))
send(fd, "\r")
wbcfg = open(f"{WB}/config").read()
check("waybar config replaced by a managed layout", wbcfg.startswith("// managed by arch-uwu") and '"position": "top"' in wbcfg)
check("user waybar config kept as .arch-uwu-orig", open(f"{WB}/config.arch-uwu-orig").read() == USER_WB)
check("waybar style.css imports our css first", open(f"{WB}/style.css").read().startswith("/* >>> arch-uwu:waybar"))
send(fd, "\x1b")   # back to home

# ---- 4c. Application Themes: scrolling list, toggle, apply selected, remove ----
send(fd, "\x1b")   # make sure we are on home
clear(); send(fd, "3"); send(fd, "\r")
check("application themes screen opens", expect(fd, "Application Themes") and expect(fd, "Neovim (LazyVim)"))
send(fd, "\x1b[A"); clear(); send(fd, "\r")   # wrap to [Apply selected]
check("apply selected confirms", expect(fd, "These files will be changed"))
clear(); send(fd, "y")
check("apply selected result", expect(fd, "file(s) written"))
send(fd, "\r")
check("cava gradient written", "gradient_color_1" in open(f"{root}/.config/cava/config").read())
check("tmux sources the theme", "source-file" in open(f"{root}/.config/tmux/tmux.conf").read())
# walk down to the cava row and remove just that theme
send(fd, "\x1b[B"); send(fd, "\x1b[B")
for _ in range(30):
    clear(); send(fd, "\x1b[B")
    if "▸ [x] cava" in screen(): break
clear(); send(fd, " ")
check("space excludes an app", expect(fd, "[ ] cava"))
clear(); send(fd, "x")
check("remove theme confirm", expect(fd, "Remove the arch-uwu theme from cava"))
clear(); send(fd, "y")
check("remove theme result", expect(fd, "file(s) written"))
send(fd, "\r")
check("cava config removed again", not os.path.exists(f"{root}/.config/cava/config"))
check("other app themes stay", os.path.exists(f"{root}/.config/tmux/arch-uwu.conf"))
send(fd, "\x1b")

# ---- 5. quit cleanly and restore the terminal ---------------------------------
send(fd, "\x1b")      # back to home
send(fd, "q")
pump(fd, 0.5)
_, status = os.waitpid(pid, 0)
check("exit code 0", os.WIFEXITED(status) and os.WEXITSTATUS(status) == 0)
check("terminal state restored (alt screen off, cursor on, mouse off)",
      "\x1b[?1049l" in buf and "\x1b[?25h" in buf and "\x1b[?1000l" in buf)

shutil.rmtree(root, ignore_errors=True)
print()
print("FAILED:" if fails else "ALL PASSED", fails if fails else "")
sys.exit(1 if fails else 0)
