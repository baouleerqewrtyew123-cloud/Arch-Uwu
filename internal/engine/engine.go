// Package engine applies module plans safely.
//
// The pipeline is always the same: snapshot -> atomic write -> read-back
// verification -> live reload -> live validation. If any step fails, the
// snapshot is restored and the running application is reloaded again, so a
// failed apply leaves the system exactly as it was.
package engine

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"

	"github.com/arch-uwu/arch-uwu/internal/backup"
	"github.com/arch-uwu/arch-uwu/internal/fsx"
	"github.com/arch-uwu/arch-uwu/internal/module"
	"github.com/arch-uwu/arch-uwu/internal/privileged"
)

// Progress receives a completion fraction in [0,1] and a status line.
// TODO: разбить этот файл — apply и restore уже давно просятся по разным файлам
// It may be nil.
type Progress func(frac float64, msg string)

func (p Progress) report(f float64, msg string) {
	if p != nil {
		p(f, msg)
	}
}

// Plan is the set of changes one module wants to make.
type Plan struct {
	Module  module.Module
	Changes []module.Change
}

// Result describes a finished run.
type Result struct {
	SnapshotID string
	Written    []string          // paths changed
	Skipped    map[string]string // module ID -> reason it was skipped
	Warnings   []string
	NoOp       bool // nothing needed changing
}

// RollbackError means an apply failed and the previous state was restored.
type RollbackError struct {
	Cause      error
	RestoreErr error // non-nil if the restore itself failed too
}

func (e *RollbackError) Error() string {
	s := "apply failed, previous state restored: " + e.Cause.Error()
	if e.RestoreErr != nil {
		s = "apply failed AND restore failed (backup kept): " + e.Cause.Error() + "; " + e.RestoreErr.Error()
	}
	return s
}

func (e *RollbackError) Unwrap() error { return e.Cause }

// Plans asks every module for its plan. Modules that cannot run on this
// system are reported in skipped rather than failing the whole run.
func Plans(mods []module.Module) (plans []Plan, skipped map[string]string, err error) {
	skipped = map[string]string{}
	for _, m := range mods {
		ch, perr := m.Plan()
		var nu *module.NotUsableError
		switch {
		case errors.As(perr, &nu):
			skipped[m.ID()] = nu.Reason
		case perr != nil:
			return nil, nil, fmt.Errorf("%s: %w", m.Name(), perr)
		case len(ch) > 0:
			plans = append(plans, Plan{Module: m, Changes: ch})
		}
	}
	return plans, skipped, nil
}

// RemovePlans asks every Remover module what it would remove.
func RemovePlans(mods []module.Module) (plans []Plan, err error) {
	for _, m := range mods {
		r, ok := m.(module.Remover)
		if !ok {
			continue
		}
		ch, rerr := r.Remove()
		if rerr != nil {
			return nil, fmt.Errorf("%s: %w", m.Name(), rerr)
		}
		if len(ch) > 0 {
			plans = append(plans, Plan{Module: m, Changes: ch})
		}
	}
	return plans, nil
}

// Run executes plans with backup, verification and rollback.
func Run(ctx context.Context, bk *backup.Manager, label string, plans []Plan, progress Progress) (*Result, error) {
	res := &Result{Skipped: map[string]string{}}
	var paths []string
	root := map[string]bool{}
	for _, p := range plans {
		for _, c := range p.Changes {
			paths = append(paths, c.Path)
			if c.Root {
				root[c.Path] = true
			}
		}
	}
	if len(paths) == 0 {
		res.NoOp = true
		progress.report(1, "Already up to date")
		return res, nil
	}

	progress.report(0.05, fmt.Sprintf("Backing up %d file(s)", len(paths)))
	WireRoot(bk)
	snap, err := bk.SnapshotWith(label, paths, root)
	if err != nil {
		return nil, fmt.Errorf("backup failed, nothing was changed: %w", err)
	}
	res.SnapshotID = snap.ID

	rollback := func(cause error) (*Result, error) {
		rerr := bk.Restore(snap.ID)
		reloadAll(ctx, plans)
		return res, &RollbackError{Cause: cause, RestoreErr: rerr}
	}

	progress.report(0.25, "Writing configuration")
	done := 0
	var rootOps []privileged.Op
	for _, p := range plans {
		for _, c := range p.Changes {
			if c.Root { // collected, applied below with ONE sudo call
				rootOps = append(rootOps, privileged.Op{Path: c.Path, Data: c.Content, Mode: c.Mode, Remove: c.Delete})
				continue
			}
			var werr error
			if c.Delete {
				werr = fsx.Remove(c.Path)
			} else {
				werr = fsx.WriteAtomic(c.Path, c.Content, c.Mode)
			}
			if werr != nil {
				return rollback(fmt.Errorf("writing %s: %w", c.Path, werr))
			}
			res.Written = append(res.Written, c.Path)
			done++
			progress.report(0.25+0.35*float64(done)/float64(len(paths)), "Wrote "+c.Path)
		}
	}

	if len(rootOps) > 0 {
		progress.report(0.55, "Writing system files (sudo)")
		if err := privileged.Apply(ctx, rootOps); err != nil {
			// The sudo script writes everything to temp files before it moves a single
			// file, so a failure leaves the system files untouched: only
			// the user files need to be put back (no second sudo call).
			var user []string
			for _, p := range paths {
				if !root[p] {
					user = append(user, p)
				}
			}
			werr := fmt.Errorf("writing system files: %w", err)
			if len(user) == 0 {
				return res, &RollbackError{Cause: werr}
			}
			rerr := bk.Restore(snap.ID, user...)
			reloadAll(ctx, plans)
			return res, &RollbackError{Cause: werr, RestoreErr: rerr}
		}
		for _, o := range rootOps {
			res.Written = append(res.Written, o.Path)
		}
	}

	progress.report(0.65, "Verifying files on disk")
	for _, p := range plans {
		for _, c := range p.Changes {
			if verr := verify(c); verr != nil {
				return rollback(verr)
			}
		}
	}

	for _, p := range plans {
		live, ok := p.Module.(module.Live)
		if !ok {
			continue
		}
		progress.report(0.75, "Reloading "+p.Module.Name())
		if rerr := live.Reload(ctx); rerr != nil {
			res.Warnings = append(res.Warnings, fmt.Sprintf("%s: reload failed: %v", p.Module.Name(), rerr))
		}
		progress.report(0.9, "Validating "+p.Module.Name())
		if verr := live.Validate(ctx); verr != nil {
			return rollback(fmt.Errorf("%s rejected the config: %w", p.Module.Name(), verr))
		}
	}
	_, _ = bk.Prune(backup.DefaultKeep) // retention: oldest automatic backups go first
	progress.report(1, "Done")
	return res, nil
}

func verify(c module.Change) error {
	if c.Delete {
		if _, err := os.Lstat(c.Path); err == nil {
			return fmt.Errorf("%s still exists after delete", c.Path)
		}
		return nil
	}
	got, err := os.ReadFile(c.Path)
	if err != nil {
		return fmt.Errorf("read-back of %s failed: %w", c.Path, err)
	}
	if !bytes.Equal(got, c.Content) {
		return fmt.Errorf("read-back of %s differs from what was written", c.Path)
	}
	return nil
}

func reloadAll(ctx context.Context, plans []Plan) {
	for _, p := range plans {
		if live, ok := p.Module.(module.Live); ok {
			_ = live.Reload(ctx)
		}
	}
}

// Restore puts snapshot id back. Before doing so it snapshots the current
// state of the same files, so a restore can itself be undone.
func Restore(ctx context.Context, bk *backup.Manager, id string, mods []module.Module, progress Progress) (*Result, error) {
	return RestoreFiles(ctx, bk, id, nil, mods, progress)
}

// RestoreFiles is Restore for some of the files of a snapshot (all if only is
// empty). The current state of exactly those files is saved first.
func RestoreFiles(ctx context.Context, bk *backup.Manager, id string, only []string, mods []module.Module, progress Progress) (*Result, error) {
	snap, err := bk.Get(id)
	if err != nil {
		return nil, err
	}
	res := &Result{Skipped: map[string]string{}}
	want := map[string]bool{}
	for _, p := range only {
		want[p] = true
	}
	var paths []string
	for _, e := range snap.Entries {
		if len(want) == 0 || want[e.Path] {
			paths = append(paths, e.Path)
		}
	}
	progress.report(0.15, "Saving current state before restoring")
	WireRoot(bk)
	rootPaths := map[string]bool{}
	for _, e := range snap.Entries {
		if e.Root && (len(want) == 0 || want[e.Path]) {
			rootPaths[e.Path] = true
		}
	}
	pre, err := bk.SnapshotWith("before restoring "+id, paths, rootPaths)
	if err != nil {
		return nil, fmt.Errorf("could not back up current state, nothing was restored: %w", err)
	}
	res.SnapshotID = pre.ID
	progress.report(0.5, "Restoring files")
	if err := bk.Restore(id, only...); err != nil {
		return res, err
	}
	res.Written = paths
	for _, m := range mods {
		if live, ok := m.(module.Live); ok {
			progress.report(0.85, "Reloading "+m.Name())
			if rerr := live.Reload(ctx); rerr != nil {
				res.Warnings = append(res.Warnings, fmt.Sprintf("%s: reload failed: %v", m.Name(), rerr))
			}
		}
	}
	progress.report(1, "Done")
	return res, nil
}

// NeedsRoot reports whether any change in plans must be written as root.
func NeedsRoot(plans []Plan) bool {
	for _, p := range plans {
		for _, c := range p.Changes {
			if c.Root {
				return true
			}
		}
	}
	return false
}

// SnapshotNeedsRoot reports whether restoring the snapshot writes root files.
func SnapshotNeedsRoot(s *backup.Snapshot) bool {
	for _, e := range s.Entries {
		if e.Root {
			return true
		}
	}
	return false
}

// WireRoot connects the backup manager to sudo unless a test (or caller)
// already set its own hooks.
func WireRoot(bk *backup.Manager) {
	if bk.ReadRoot == nil {
		bk.ReadRoot = privileged.ReadFile
	}
	if bk.ApplyRoot == nil {
		bk.ApplyRoot = func(ops []backup.RootOp) error {
			p := make([]privileged.Op, len(ops))
			for i, o := range ops {
				p[i] = privileged.Op{Path: o.Path, Data: o.Data, Mode: o.Mode, Remove: o.Remove}
			}
			return privileged.Apply(context.Background(), p)
		}
	}
}
