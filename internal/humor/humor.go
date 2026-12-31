// Package humor holds the optional jokes. They are purely cosmetic: nothing
// in the program depends on them, and -no-humor turns them all off.
package humor

import "math/rand"

// Enabled can be switched off with the -no-humor flag.
var Enabled = true

var lines = []string{
	"Your Arch has been diagnosed with excessive aesthetic.",
	"sudo uwu: permission granted, nya~",
	"Warning: terminal is becoming too cute.",
	"You spent 4 hours configuring your desktop. Excellent.",
	"Another day, another 300 lines of hyprland.conf.",
	"I use Arch btw.",
	"Touch grass? Package not found.",
	"Your desktop looks expensive. Your budget is still $0.",
	"Congratulations. You have successfully replaced productivity with customization.",
	"It compiled on the first try. Said no Go developer ever.",
	"Free as in freedom, cute as in pink.",
	"rm -rf boredom/ && ln -s ~/.config/hypr/hyprland.lua .",
	"Your dotfiles have more commits than your career.",
	"Pacman is not a game. Neither is this. (It is a little bit a game.)",
	"PinkDark: because #000000 is a lifestyle choice you outgrew.",
	"Your configs are embedded in the binary. Yes, really. No, you cannot unsee it.",
	"Backups made. Courage not included.",
}

// Tagline returns a random joke, or "" when humor is disabled.
func Tagline() string {
	if !Enabled {
		return ""
	}
	return lines[rand.Intn(len(lines))]
}

// Success is shown after a successful apply.
func Success() string {
	if !Enabled {
		return ""
	}
	return "Rice applied successfully!"
}

// Percent returns the "system is now N/1000 femboy" line.
func Percent(p int) string {
	if !Enabled {
		return ""
	}
	return "Your system is now " + itoa(p) + "/1000 femboy."
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b [4]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	return string(b[i:])
}
