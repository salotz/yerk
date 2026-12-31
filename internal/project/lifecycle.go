package project

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/salotz/yerk/internal/config"
	"github.com/salotz/yerk/internal/gitcmd"
	"github.com/salotz/yerk/internal/locals"
	"github.com/salotz/yerk/internal/presence"
	"github.com/salotz/yerk/internal/state"
	"github.com/salotz/yerk/internal/workspace"
)

// Classify builds lifecycle states from disk (ADR 027). Does not mutate checkouts.
func (r Resolver) Classify(ctx context.Context, p config.Project) (state.Lifecycle, error) {
	lc := state.Lifecycle{Replicas: map[string]string{}}

	ws, err := r.WorkspacePath(p)
	if err != nil {
		return lc, err
	}
	lc.Project, err = r.classifyProject(ws, p)
	if err != nil {
		return lc, err
	}

	layout, _, err := r.layoutFor(p)
	if err != nil {
		return lc, err
	}
	live, err := layout.ListLiveReplicas(p)
	if err != nil {
		return lc, err
	}
	seen := map[string]struct{}{}
	add := func(name string) error {
		name = strings.TrimSpace(name)
		if name == "" {
			return nil
		}
		if _, ok := seen[name]; ok {
			return nil
		}
		seen[name] = struct{}{}
		st, err := r.classifyReplica(ctx, p, name)
		if err != nil {
			return err
		}
		lc.Replicas[name] = st
		return nil
	}
	for _, n := range live {
		if err := add(n); err != nil {
			return lc, err
		}
	}
	def, err := r.DefaultReplicaName(ctx, p, false)
	if err != nil {
		return lc, err
	}
	if err := add(def); err != nil {
		return lc, err
	}
	return lc, nil
}

func (r Resolver) classifyProject(ws string, p config.Project) (string, error) {
	fi, err := os.Stat(ws)
	if err != nil {
		if os.IsNotExist(err) {
			return state.ProjectDeclared, nil
		}
		return state.ProjectInvalid, nil
	}
	if !fi.IsDir() {
		return state.ProjectInvalid, nil
	}
	files, err := locals.Collect(r.Cfg, p.Domain, p.Name, "workspace")
	if err != nil {
		return "", err
	}
	ok, err := locals.AllExist(ws, files)
	if err != nil {
		return "", err
	}
	if ok {
		return state.ProjectPrepared, nil
	}
	return state.ProjectWorkspace, nil
}

func (r Resolver) classifyReplica(ctx context.Context, p config.Project, replica string) (string, error) {
	path, err := r.ReplicaPath(p, replica)
	if err != nil {
		return "", err
	}
	switch presence.Classify(path) {
	case presence.Missing:
		return state.ReplicaAbsent, nil
	case presence.Invalid:
		return state.ReplicaInvalid, nil
	}
	files, err := locals.Collect(r.Cfg, p.Domain, p.Name, "replica")
	if err != nil {
		return "", err
	}
	ok, err := locals.AllExist(path, files)
	if err != nil {
		return "", err
	}
	if !ok {
		return state.ReplicaPresent, nil
	}
	return state.ReplicaPrepared, nil
}

func (r Resolver) writeLifecycle(p config.Project) error {
	lc, err := r.Classify(context.Background(), p)
	if err != nil {
		return err
	}
	return state.PutLifecycle(p.Domain, p.Name, lc)
}

// RefreshLifecycle classifies disk and writes state.json lifecycle fields.
func (r Resolver) RefreshLifecycle(p config.Project) error {
	return r.writeLifecycle(p)
}

// EnsureWorkspace creates the project workspace directory (mkdir).
func (r Resolver) EnsureWorkspace(ctx context.Context, p config.Project) (string, error) {
	ws, err := r.WorkspacePath(p)
	if err != nil {
		return "", err
	}
	from, err := r.classifyProject(ws, p)
	if err != nil {
		return "", err
	}
	if err := r.runLifecycleHooks(ctx, "project.ensure.pre", p, "", ws, from, state.ProjectWorkspace); err != nil {
		return "", err
	}
	if err := workspace.EnsureDir(ws); err != nil {
		return "", err
	}
	if err := r.BindOnInit(p); err != nil {
		return "", err
	}
	if err := r.writeLifecycle(p); err != nil {
		return "", err
	}
	if err := r.runLifecycleHooks(ctx, "project.ensure.post", p, "", ws, from, state.ProjectWorkspace); err != nil {
		return "", err
	}
	return ws, nil
}

// PrepareWorkspace installs workspace locals. Workspace dir must exist.
func (r Resolver) PrepareWorkspace(ctx context.Context, p config.Project, force bool) error {
	ws, err := r.WorkspacePath(p)
	if err != nil {
		return err
	}
	fi, err := os.Stat(ws)
	if err != nil {
		if os.IsNotExist(err) {
			return fmt.Errorf("workspace missing; run yerk project ensure %s first", p.ID())
		}
		return err
	}
	if !fi.IsDir() {
		return fmt.Errorf("workspace path is not a directory: %s", ws)
	}
	from, err := r.classifyProject(ws, p)
	if err != nil {
		return err
	}
	if err := r.runLifecycleHooks(ctx, "project.prepare.pre", p, "", ws, from, state.ProjectPrepared); err != nil {
		return err
	}
	files, err := locals.Collect(r.Cfg, p.Domain, p.Name, "workspace")
	if err != nil {
		return err
	}
	method, err := locals.Method(r.Cfg)
	if err != nil {
		return err
	}
	if err := locals.Install(ctx, ws, files, false, locals.Options{Method: method, Force: force}); err != nil {
		return err
	}
	if err := r.BindOnInit(p); err != nil {
		return err
	}
	if err := r.writeLifecycle(p); err != nil {
		return err
	}
	return r.runLifecycleHooks(ctx, "project.prepare.post", p, "", ws, from, state.ProjectPrepared)
}

// UnprepareWorkspace removes workspace locals.
func (r Resolver) UnprepareWorkspace(ctx context.Context, p config.Project) error {
	ws, err := r.WorkspacePath(p)
	if err != nil {
		return err
	}
	from, err := r.classifyProject(ws, p)
	if err != nil {
		return err
	}
	if err := r.runLifecycleHooks(ctx, "project.unprepare.pre", p, "", ws, from, state.ProjectWorkspace); err != nil {
		return err
	}
	files, err := locals.Collect(r.Cfg, p.Domain, p.Name, "workspace")
	if err != nil {
		return err
	}
	if err := locals.Uninstall(ctx, ws, files, false, nil); err != nil {
		return err
	}
	if err := r.writeLifecycle(p); err != nil {
		return err
	}
	return r.runLifecycleHooks(ctx, "project.unprepare.post", p, "", ws, from, state.ProjectWorkspace)
}

// PrepareReplica installs replica locals.
func (r Resolver) PrepareReplica(ctx context.Context, p config.Project, replica string, force bool) error {
	replica = strings.TrimSpace(replica)
	if replica == "" {
		var err error
		replica, err = r.DefaultReplicaName(ctx, p, false)
		if err != nil {
			return err
		}
	}
	path, err := r.ReplicaPath(p, replica)
	if err != nil {
		return err
	}
	switch presence.Classify(path) {
	case presence.Missing:
		return fmt.Errorf("replica %q is missing at %s; materialize or create it first", replica, path)
	case presence.Invalid:
		return fmt.Errorf("replica path exists but is not a usable git checkout: %s", path)
	}
	from, err := r.classifyReplica(ctx, p, replica)
	if err != nil {
		return err
	}
	if err := r.runLifecycleHooks(ctx, "replica.prepare.pre", p, replica, path, from, state.ReplicaPrepared); err != nil {
		return err
	}
	files, err := locals.Collect(r.Cfg, p.Domain, p.Name, "replica")
	if err != nil {
		return err
	}
	method, err := locals.Method(r.Cfg)
	if err != nil {
		return err
	}
	if err := locals.Install(ctx, path, files, true, locals.Options{Method: method, Force: force, Git: r.Git}); err != nil {
		return err
	}
	if err := r.BindOnInit(p); err != nil {
		return err
	}
	if err := r.writeLifecycle(p); err != nil {
		return err
	}
	return r.runLifecycleHooks(ctx, "replica.prepare.post", p, replica, path, from, state.ReplicaPrepared)
}

// UnprepareReplica removes replica locals.
func (r Resolver) UnprepareReplica(ctx context.Context, p config.Project, replica string) error {
	replica = strings.TrimSpace(replica)
	if replica == "" {
		var err error
		replica, err = r.DefaultReplicaName(ctx, p, false)
		if err != nil {
			return err
		}
	}
	path, err := r.ReplicaPath(p, replica)
	if err != nil {
		return err
	}
	if presence.Classify(path) == presence.Missing {
		return fmt.Errorf("replica %q is missing at %s; nothing to unprepare", replica, path)
	}
	from, err := r.classifyReplica(ctx, p, replica)
	if err != nil {
		return err
	}
	if err := r.runLifecycleHooks(ctx, "replica.unprepare.pre", p, replica, path, from, state.ReplicaPresent); err != nil {
		return err
	}
	files, err := locals.Collect(r.Cfg, p.Domain, p.Name, "replica")
	if err != nil {
		return err
	}
	if err := locals.Uninstall(ctx, path, files, true, r.Git); err != nil {
		return err
	}
	if err := r.writeLifecycle(p); err != nil {
		return err
	}
	return r.runLifecycleHooks(ctx, "replica.unprepare.post", p, replica, path, from, state.ReplicaPresent)
}

// DestroyOptions controls replica/workspace teardown.
type DestroyOptions struct {
	// Force skips VCS hang-around confirmation.
	Force bool
	// WorkspaceOnly refuses workspace destroy when any replica is present
	// (does not cascade).
	WorkspaceOnly bool
	// Confirm is called when hang-around state requires approval.
	// If nil and confirmation is needed, destroy fails closed (pass --force).
	Confirm func(message string) error
}

// DestroyReplica removes a replica checkout from any state.
func (r Resolver) DestroyReplica(ctx context.Context, p config.Project, replica string, opts DestroyOptions) error {
	replica = strings.TrimSpace(replica)
	if replica == "" {
		return fmt.Errorf("replica distinguisher required")
	}
	path, err := r.ReplicaPath(p, replica)
	if err != nil {
		return err
	}
	if presence.Classify(path) == presence.Missing {
		_ = r.writeLifecycle(p)
		return nil
	}

	mainName := strings.TrimSpace(p.DefaultReplica)
	if mainName == "" {
		mainName = FallbackReplica
	}
	if replica == mainName {
		layout, _, err := r.layoutFor(p)
		if err != nil {
			return err
		}
		live, err := layout.ListLiveReplicas(p)
		if err != nil {
			return err
		}
		for _, n := range live {
			if n != replica {
				return fmt.Errorf("refuse destroy of main replica %q while %q is still present; destroy other replicas first", replica, n)
			}
		}
	}

	if err := r.confirmReplicaDestroy(ctx, p, replica, path, opts); err != nil {
		return err
	}

	from, err := r.classifyReplica(ctx, p, replica)
	if err != nil {
		return err
	}
	if err := r.runLifecycleHooks(ctx, "replica.destroy.pre", p, replica, path, from, state.ReplicaAbsent); err != nil {
		return err
	}

	mainPath, err := r.ReplicaPath(p, mainName)
	if err != nil {
		return err
	}
	if isLinkedWorktree(path) && presence.Classify(mainPath) == presence.Present && r.Git != nil && path != mainPath {
		if err := r.Git.WorktreeRemove(ctx, mainPath, path); err != nil {
			return err
		}
	} else {
		if err := os.RemoveAll(path); err != nil {
			return fmt.Errorf("destroy replica %s: %w", path, err)
		}
	}
	if err := r.writeLifecycle(p); err != nil {
		return err
	}
	return r.runLifecycleHooks(ctx, "replica.destroy.post", p, replica, path, from, state.ReplicaAbsent)
}

func (r Resolver) confirmReplicaDestroy(ctx context.Context, p config.Project, replica, path string, opts DestroyOptions) error {
	if opts.Force {
		return nil
	}
	reason := r.replicaHangAround(ctx, p, path)
	if reason == "" {
		return nil
	}
	msg := fmt.Sprintf("destroy replica %s %s: %s", p.ID(), replica, reason)
	if opts.Confirm != nil {
		return opts.Confirm(msg)
	}
	return fmt.Errorf("%s; pass --force to skip confirmation", msg)
}

func (r Resolver) replicaHangAround(ctx context.Context, p config.Project, path string) string {
	switch presence.Classify(path) {
	case presence.Missing:
		return ""
	case presence.Invalid:
		return "path is not a usable git checkout"
	}
	if r.Git == nil {
		return "cannot probe git status"
	}
	pr, err := r.Git.Probe(ctx, path)
	if err != nil {
		return fmt.Sprintf("cannot probe git status: %v", err)
	}
	if pr.Error != "" {
		return fmt.Sprintf("cannot probe git status: %s", pr.Error)
	}
	linked := isLinkedWorktree(path)
	var reasons []string
	if pr.Dirty {
		reasons = append(reasons, "dirty")
	}
	if extraUntracked(pr, r.managedReplicaRels(p)) {
		reasons = append(reasons, "untracked")
	}
	if !linked {
		if pr.Ahead > 0 {
			reasons = append(reasons, fmt.Sprintf("ahead:%d", pr.Ahead))
		}
		if pr.NoUpstream {
			reasons = append(reasons, "no-upstream")
		}
		if pr.SyncUnknown {
			reasons = append(reasons, "sync-unknown")
		}
	}
	if len(reasons) == 0 {
		return ""
	}
	return strings.Join(reasons, " ")
}

func (r Resolver) managedReplicaRels(p config.Project) map[string]struct{} {
	files, err := locals.Collect(r.Cfg, p.Domain, p.Name, "replica")
	if err != nil {
		return nil
	}
	out := make(map[string]struct{}, len(files))
	for _, f := range files {
		out[filepath.ToSlash(f.Rel)] = struct{}{}
	}
	return out
}

func extraUntracked(pr gitcmd.ProbeResult, managed map[string]struct{}) bool {
	if !pr.Untracked {
		return false
	}
	if len(pr.UntrackedPaths) == 0 {
		return true
	}
	for _, rel := range pr.UntrackedPaths {
		rel = filepath.ToSlash(strings.TrimSpace(rel))
		if rel == "" {
			continue
		}
		if _, ok := managed[rel]; ok {
			continue
		}
		return true
	}
	return false
}

func (r Resolver) replicaNamesForDestroy(ctx context.Context, p config.Project) (names []string, mainName string, err error) {
	mainName = strings.TrimSpace(p.DefaultReplica)
	if mainName == "" {
		mainName = FallbackReplica
	}
	layout, _, err := r.layoutFor(p)
	if err != nil {
		return nil, "", err
	}
	live, err := layout.ListLiveReplicas(p)
	if err != nil {
		return nil, "", err
	}
	seen := map[string]struct{}{}
	add := func(n string) {
		n = strings.TrimSpace(n)
		if n == "" {
			return
		}
		if _, ok := seen[n]; ok {
			return
		}
		seen[n] = struct{}{}
		names = append(names, n)
	}
	for _, n := range live {
		add(n)
	}
	def, err := r.DefaultReplicaName(ctx, p, false)
	if err != nil {
		return nil, "", err
	}
	add(def)
	if strings.TrimSpace(mainName) == "" {
		mainName = def
	}
	return names, mainName, nil
}

// DestroyWorkspace removes the project workspace (any → declared).
// Default: destroy each live replica (same VCS guards), then the workspace dir.
// WorkspaceOnly: refuse unless every replica is absent.
func (r Resolver) DestroyWorkspace(ctx context.Context, p config.Project, opts DestroyOptions) error {
	names, mainName, err := r.replicaNamesForDestroy(ctx, p)
	if err != nil {
		return err
	}

	present := make([]string, 0, len(names))
	for _, n := range names {
		path, err := r.ReplicaPath(p, n)
		if err != nil {
			return err
		}
		if presence.Classify(path) != presence.Missing {
			present = append(present, n)
		}
	}

	if opts.WorkspaceOnly {
		if len(present) > 0 {
			return fmt.Errorf("refuse workspace destroy: replicas still present (%s); destroy them first or omit --workspace-only", strings.Join(present, ", "))
		}
	} else {
		var others, mains []string
		for _, n := range present {
			if n == mainName {
				mains = append(mains, n)
			} else {
				others = append(others, n)
			}
		}
		for _, n := range others {
			if err := r.DestroyReplica(ctx, p, n, opts); err != nil {
				return err
			}
		}
		for _, n := range mains {
			if err := r.DestroyReplica(ctx, p, n, opts); err != nil {
				return err
			}
		}
	}

	ws, err := r.WorkspacePath(p)
	if err != nil {
		return err
	}
	if _, err := os.Lstat(ws); err != nil {
		if os.IsNotExist(err) {
			_ = r.writeLifecycle(p)
			return nil
		}
		return err
	}
	from, err := r.classifyProject(ws, p)
	if err != nil {
		return err
	}
	if err := r.runLifecycleHooks(ctx, "project.destroy.pre", p, "", ws, from, state.ProjectDeclared); err != nil {
		return err
	}
	if err := os.RemoveAll(ws); err != nil {
		return fmt.Errorf("destroy workspace %s: %w", ws, err)
	}
	if err := r.writeLifecycle(p); err != nil {
		return err
	}
	return r.runLifecycleHooks(ctx, "project.destroy.post", p, "", ws, from, state.ProjectDeclared)
}

func isLinkedWorktree(path string) bool {
	fi, err := os.Lstat(filepath.Join(path, ".git"))
	if err != nil {
		return false
	}
	return fi.Mode().IsRegular()
}

// ReadyProject walks ensure → project prepare → create default replica → replica prepare.
func (r Resolver) ReadyProject(ctx context.Context, p config.Project, force bool) (string, error) {
	if _, err := r.EnsureWorkspace(ctx, p); err != nil {
		return "", err
	}
	if err := r.PrepareWorkspace(ctx, p, force); err != nil {
		return "", err
	}
	cr, err := r.CreateReplica(ctx, p, "", CreateReplicaOptions{Network: true})
	if err != nil {
		return "", err
	}
	if err := r.PrepareReplica(ctx, p, cr.Replica, force); err != nil {
		return "", err
	}
	return cr.Path, nil
}

// ReadyReplica walks create (idempotent) → replica prepare.
func (r Resolver) ReadyReplica(ctx context.Context, p config.Project, replica string, force bool) (string, error) {
	replica = strings.TrimSpace(replica)
	if replica == "" {
		return "", fmt.Errorf("replica distinguisher required")
	}
	cr, err := r.CreateReplica(ctx, p, replica, CreateReplicaOptions{Network: true})
	if err != nil {
		return "", err
	}
	if err := r.PrepareReplica(ctx, p, cr.Replica, force); err != nil {
		return "", err
	}
	return cr.Path, nil
}
