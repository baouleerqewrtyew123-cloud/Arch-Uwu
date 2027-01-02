// Package module defines the contract every customization module implements.
//
// A module is a pure planner: it knows how to detect its application, which
// files it owns, what those files should contain (Plan) and how to verify the
// real on-disk state (Check). It never writes files itself. Writing, backups,
// verification and rollback live in package engine, so every module gets the
// same safety guarantees for free.
//
// To add a module, see README.md ("Adding a module").
package module

import (
	"context"
	"fmt"
	"io/fs"
)

// Category is a Femboyness scoring bucket.
type Category string

// The Femboyness categories. Their weights live in package femboyness.
const (
	CatHyprland    Category = "hyprland"
	CatWaybar      Category = "waybar"
	CatTerminal    Category = "terminal"
	CatGTKQt       Category = "gtkqt"
	CatWallpapers  Category = "wallpapers"
	CatCursor      Category = "cursor"
	CatSounds      Category = "sounds"
	CatApps        Category = "apps"
	CatLogin       Category = "login"
	CatEffects     Category = "effects"
	CatConsistency Category = "consistency"
)

// Detection describes what was found on this system.
type Detection struct {
	Installed   bool   // the program is in PATH
	Running     bool   // a live instance can be talked to
	ConfigDir   string // where its config lives
	ConfigFound bool   // the config the module patches exists
	Note        string // human-readable reason when something is missing
}

// Usable reports whether the module may touch this system.
func (d Detection) Usable() bool { return d.Installed && d.ConfigFound }

// Change is one planned file operation.
type Change struct {
	Path    string
	Content []byte      // ignored when Delete is set
	Mode    fs.FileMode // used only when the file is created
	Delete  bool
	Desc    string // short human-readable description for the confirmation list
	// Root marks a file only an administrator may write (system files in /etc or /opt). The
	// engine applies all Root changes of a run in ONE sudo call; see package
	// privileged. User files never set it.
	Root bool
}

// Check is one verified fact about the real on-disk state.
type Check struct {
	Name   string
	OK     bool
	Detail string
}

// Module is the contract for a customization module.
type Module interface {
	ID() string
	Name() string
	Category() Category

	// Detect inspects the system. It must not modify anything.
	Detect() Detection

	// Paths lists every file the module may modify or create.
	// It is used for manual backups and must not depend on user settings.
	Paths() []string

	// Plan returns the changes needed to reach the desired state.
	// Files that already match are omitted, so an empty result means
	// "already up to date". If the module cannot run here it returns a
	// *NotUsableError.
	Plan() ([]Change, error)

	// Check verifies the REAL state on disk. Femboyness is computed from it,
	// so a check must only pass if the setting would actually take effect.
	Check() []Check
}

// Remover is implemented by modules that can strip their own changes
// ("Restore Defaults"). It must touch only what the module created.
type Remover interface {
	Remove() ([]Change, error)
}

// Live is implemented by modules that can talk to a running application.
type Live interface {
	// Reload makes the running application re-read its config.
	Reload(ctx context.Context) error
	// Validate returns an error if the running application rejected
	// the module's config. It returns nil when nothing can be validated.
	Validate(ctx context.Context) error
}

// Themed is implemented by modules that can tell which preset is applied.
// An empty string means "not themed".
type Themed interface {
	Preset() string
}

// NotUsableError means the module was skipped, not that something broke.
type NotUsableError struct {
	Module string
	Reason string
}

func (e *NotUsableError) Error() string { return fmt.Sprintf("%s: %s", e.Module, e.Reason) }
