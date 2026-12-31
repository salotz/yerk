// Package project joins catalog, layout, presence, and git for common ops.
package project

import (
	"context"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"

	"github.com/salotz/yerk/internal/api"
	"github.com/salotz/yerk/internal/config"
	"github.com/salotz/yerk/internal/gitcmd"
	"github.com/salotz/yerk/internal/placement"
	"github.com/salotz/yerk/internal/presence"
	"github.com/salotz/yerk/internal/state"
	"github.com/salotz/yerk/internal/workspace"
)

// FallbackReplica is used when catalog and remote default branch are unavailable.
const FallbackReplica = "main"

// Resolver resolves paths and default replica names using effective placement.
type Resolver struct {
	Cfg    config.Config
	Cat    config.Catalog   // catalog-wide sentinels; zero value → hardcoded default
	Layout workspace.Layout // host-default layout; per-project layout via layoutFor
	Git    gitcmd.Runner
	// Warn is where placement / deprecation warnings go (default stderr).
	Warn io.Writer
	// CLIStyle is optional explicit --workspace-style for mutate commands.
	CLIStyle string
}

// NewResolver builds a resolver from tool config.
func NewResolver(cfg config.Config, git gitcmd.Runner) (Resolver, error) {
	layout, err := workspace.NewLayout(cfg)
	if err != nil {
		return Resolver{}, err
	}
	if git == nil {
		git = gitcmd.New()
	}
	return Resolver{Cfg: cfg, Layout: layout, Git: git, Warn: os.Stderr}, nil
}

func (r Resolver) warnf(format string, args ...any) {
	w := r.Warn
	if w == nil {
		w = os.Stderr
	}
	fmt.Fprintf(w, format, args...)
}

// layoutFor returns a Layout using effective placement for project p.
func (r Resolver) layoutFor(p config.Project) (workspace.Layout, placement.Effective, error) {
	in := placement.Input{
		Host:     r.Cfg,
		Project:  p,
		CLIStyle: r.CLIStyle,
	}
	// Anchor dir-local walk at the project workspace when path math allows
	// (host style does not affect workspace root for shipped styles).
	boot, err := workspace.NewLayoutStyle(r.Layout.Style, r.Cfg, r.warnf)
	if err != nil {
		return workspace.Layout{}, placement.Effective{}, err
	}
	if ws, err := boot.ProjectDir(p); err == nil {
		in.Anchor = ws
	}
	eff, err := placement.Resolve(in)
	if err != nil {
		return workspace.Layout{}, placement.Effective{}, err
	}
	for _, w := range eff.Warnings {
		r.warnf("warning: %s\n", w)
	}
	def := strings.TrimSpace(p.DefaultReplica)
	if def == "" {
		def = FallbackReplica
	}
	layout, err := workspace.NewLayoutFull(eff.Style, r.Cfg, eff.Params, def, r.warnf)
	if err != nil {
		return workspace.Layout{}, placement.Effective{}, err
	}
	return layout, eff, nil
}

// DefaultReplicaName chooses the replica distinguisher for a project.
// network=true allows ls-remote; otherwise uses override or FallbackReplica.
func (r Resolver) DefaultReplicaName(ctx context.Context, p config.Project, network bool) (string, error) {
	if v := strings.TrimSpace(p.DefaultReplica); v != "" {
		return v, nil
	}
	if network && strings.TrimSpace(p.Remote) != "" && r.Git != nil {
		branch, err := r.Git.DefaultBranch(ctx, p.Remote)
		if err == nil && branch != "" {
			return branch, nil
		}
		// fall through on error
	}
	return FallbackReplica, nil
}

// WorkspacePath returns the absolute project workspace directory (owns replicas).
func (r Resolver) WorkspacePath(p config.Project) (string, error) {
	layout, _, err := r.layoutFor(p)
	if err != nil {
		return "", err
	}
	return layout.ProjectDir(p)
}

// ReplicaPath returns the on-disk path for project + replica distinguisher.
func (r Resolver) ReplicaPath(p config.Project, replica string) (string, error) {
	layout, _, err := r.layoutFor(p)
	if err != nil {
		return "", err
	}
	return layout.ReplicaDir(p, replica)
}

// EffectivePlacement returns the merged placement for reporting/tests.
func (r Resolver) EffectivePlacement(p config.Project) (placement.Effective, error) {
	_, eff, err := r.layoutFor(p)
	return eff, err
}

// Replica method names (ADR 016).
const (
	MethodWorktree = "worktree"
	MethodClone    = "clone"
)

// DefaultReplicaMethod is used when catalog and CLI leave method unset.
const DefaultReplicaMethod = MethodWorktree

// CreateReplicaOptions controls yerk replica create.
type CreateReplicaOptions struct {
	// Method is worktree|clone. Empty → catalog replica_method → DefaultReplicaMethod.
	Method string
	// CLIStyle is explicit --workspace-style (also set on Resolver.CLIStyle).
	CLIStyle string
	// Network allows DefaultReplicaName to use ls-remote when replica is omitted.
	Network bool
}

// CreateReplicaResult is the outcome of a successful create.
type CreateReplicaResult struct {
	Path           string
	Replica        string
	Method         string
	Main           string // main replica path when method is worktree; empty for clone
	AlreadyPresent bool
}

// ResolveReplicaMethod picks worktree|clone (CLI → catalog → default).
func ResolveReplicaMethod(cliMethod, catalogMethod string) (string, error) {
	m := strings.TrimSpace(cliMethod)
	if m == "" {
		m = strings.TrimSpace(catalogMethod)
	}
	if m == "" {
		m = DefaultReplicaMethod
	}
	switch m {
	case MethodWorktree, MethodClone:
		return m, nil
	default:
		return "", fmt.Errorf("unknown replica method %q (want %s or %s)", m, MethodWorktree, MethodClone)
	}
}

// CreateReplica is absent→present (already-present success).
// Default method is worktree. Creating the default replica always clones.
// Worktree of another replica clones the default replica first if it is missing.
func (r Resolver) CreateReplica(ctx context.Context, p config.Project, replica string, opts CreateReplicaOptions) (CreateReplicaResult, error) {
	if opts.CLIStyle != "" {
		r.CLIStyle = opts.CLIStyle
	}
	replica = strings.TrimSpace(replica)
	var err error
	if replica == "" {
		replica, err = r.DefaultReplicaName(ctx, p, opts.Network)
		if err != nil {
			return CreateReplicaResult{}, err
		}
	}

	method, err := ResolveReplicaMethod(opts.Method, p.ReplicaMethod)
	if err != nil {
		return CreateReplicaResult{}, err
	}

	dest, err := r.ReplicaPath(p, replica)
	if err != nil {
		return CreateReplicaResult{}, err
	}

	if presence.Classify(dest) == presence.Invalid {
		return CreateReplicaResult{}, fmt.Errorf("replica path exists but is not a usable git checkout: %s", dest)
	}
	from, err := r.classifyReplica(ctx, p, replica)
	if err != nil {
		return CreateReplicaResult{}, err
	}
	if err := r.runLifecycleHooks(ctx, "replica.create.pre", p, replica, dest, from, state.ReplicaPresent); err != nil {
		return CreateReplicaResult{}, err
	}

	result, err := r.createReplicaAtom(ctx, p, replica, dest, method, opts)
	if err != nil {
		return CreateReplicaResult{}, err
	}
	if err := r.runLifecycleHooks(ctx, "replica.create.post", p, replica, dest, from, state.ReplicaPresent); err != nil {
		return result, err
	}
	return result, nil
}

func (r Resolver) createReplicaAtom(ctx context.Context, p config.Project, replica, dest, method string, opts CreateReplicaOptions) (CreateReplicaResult, error) {
	if presence.Classify(dest) == presence.Present {
		if err := r.BindOnInit(p); err != nil {
			return CreateReplicaResult{}, fmt.Errorf("bind state: %w", err)
		}
		_ = r.writeLifecycle(p)
		return CreateReplicaResult{Path: dest, Replica: replica, AlreadyPresent: true}, nil
	}

	mainName := strings.TrimSpace(p.DefaultReplica)
	if mainName == "" {
		mainName = FallbackReplica
	}
	explicit := strings.TrimSpace(opts.Method)

	if replica == mainName {
		if explicit == MethodWorktree {
			return CreateReplicaResult{}, fmt.Errorf("cannot worktree the default replica %q onto itself; omit --method or use clone", replica)
		}
		return r.cloneReplica(ctx, p, replica, dest, true)
	}

	if method == MethodClone {
		return r.cloneReplica(ctx, p, replica, dest, false)
	}

	mainPath, err := r.ReplicaPath(p, mainName)
	if err != nil {
		return CreateReplicaResult{}, err
	}
	switch presence.Classify(mainPath) {
	case presence.Missing:
		if _, err := r.CreateReplica(ctx, p, mainName, CreateReplicaOptions{
			Method:   MethodClone,
			CLIStyle: opts.CLIStyle,
			Network:  opts.Network,
		}); err != nil {
			return CreateReplicaResult{}, err
		}
	case presence.Invalid:
		return CreateReplicaResult{}, fmt.Errorf(
			"default replica %q is not a usable git checkout at %s", mainName, mainPath)
	}
	if err := workspace.EnsureParents(dest); err != nil {
		return CreateReplicaResult{}, err
	}
	if r.Git == nil {
		return CreateReplicaResult{}, fmt.Errorf("git runner required")
	}
	if err := r.Git.WorktreeAdd(ctx, mainPath, dest, replica); err != nil {
		return CreateReplicaResult{}, err
	}
	if err := r.BindOnInit(p); err != nil {
		return CreateReplicaResult{}, fmt.Errorf("bind state: %w", err)
	}
	_ = r.writeLifecycle(p)
	return CreateReplicaResult{Path: dest, Replica: replica, Method: MethodWorktree, Main: mainPath}, nil
}

func (r Resolver) cloneReplica(ctx context.Context, p config.Project, replica, dest string, hub bool) (CreateReplicaResult, error) {
	if strings.TrimSpace(p.Remote) == "" {
		return CreateReplicaResult{}, fmt.Errorf("project %q has empty remote", p.ID())
	}
	if r.Git == nil {
		return CreateReplicaResult{}, fmt.Errorf("git runner required")
	}
	if err := workspace.EnsureParents(dest); err != nil {
		return CreateReplicaResult{}, err
	}
	branch := ""
	if hub {
		branch = replica
	}
	if err := r.Git.Clone(ctx, p.Remote, dest, branch); err != nil {
		return CreateReplicaResult{}, err
	}
	if !hub {
		if err := r.Git.EnsureBranch(ctx, dest, replica); err != nil {
			return CreateReplicaResult{}, err
		}
	}
	if err := r.BindOnInit(p); err != nil {
		return CreateReplicaResult{}, fmt.Errorf("bind state: %w", err)
	}
	_ = r.writeLifecycle(p)
	return CreateReplicaResult{Path: dest, Replica: replica, Method: MethodClone}, nil
}

// BindOnInit writes host project state on first ensure/materialize (ADR 013).
// No-op if already bound. Uses ambient init style (state skipped while computing).
func (r Resolver) BindOnInit(p config.Project) error {
	in := placement.Input{
		Host:     r.Cfg,
		Project:  p,
		CLIStyle: r.CLIStyle,
	}
	if ws, err := r.WorkspacePath(p); err == nil {
		in.Anchor = ws
	}
	style, err := placement.InitStyle(in)
	if err != nil {
		return err
	}
	written, err := state.BindStyle(p.Domain, p.Name, style)
	if err != nil {
		return err
	}
	if written {
		r.warnf("bound %s workspace style %q -> state\n", p.ID(), style)
	}
	return nil
}

// UpdateStateResult is the outcome of UpdateState for one project.
type UpdateStateResult struct {
	Project  string
	Style    string
	Previous string
	Created  bool
	Changed  bool
}

// UpdateState rebinds host project state from current ambient placement
// (and optional CLIStyle). Unlike BindOnInit, overwrites an existing binding.
// Use yerk state update for explicit refresh after ambient config changes.
func (r Resolver) UpdateState(p config.Project) (UpdateStateResult, error) {
	in := placement.Input{
		Host:     r.Cfg,
		Project:  p,
		CLIStyle: r.CLIStyle,
	}
	if ws, err := r.WorkspacePath(p); err == nil {
		in.Anchor = ws
	}
	// Skip existing state so ambient+CLI is the source of the new binding.
	style, err := placement.InitStyle(in)
	if err != nil {
		return UpdateStateResult{}, err
	}
	ur, err := state.UpdateStyle(p.Domain, p.Name, style)
	if err != nil {
		return UpdateStateResult{}, err
	}
	if err := r.writeLifecycle(p); err != nil {
		return UpdateStateResult{}, err
	}
	return UpdateStateResult{
		Project:  p.ID(),
		Style:    ur.Style,
		Previous: ur.Previous,
		Created:  ur.Created,
		Changed:  ur.Changed,
	}, nil
}

// StatusOptions controls status collection.
type StatusOptions struct {
	// Git enables change probes when a replica is present (default for CLI).
	Git bool
	// Network resolves default branch via ls-remote when default_replica is unset.
	Network bool
}

// ProjectStatuses builds ProjectStatus resources for the given projects
// (caller selects by name/tag/all). Serial collection (P7 may parallelize).
func (r Resolver) ProjectStatuses(ctx context.Context, projects []config.Project, opts StatusOptions) ([]api.ProjectStatus, error) {
	out := make([]api.ProjectStatus, 0, len(projects))
	for _, p := range projects {
		st, err := r.ProjectStatus(ctx, p, opts)
		if err != nil {
			return nil, err
		}
		out = append(out, st)
	}
	return out, nil
}

// Status builds default-replica ReplicaStatus resources for the given projects.
// Prefer ProjectStatuses for the default human project list (P6).
func (r Resolver) Status(ctx context.Context, projects []config.Project, opts StatusOptions) ([]api.ReplicaStatus, error) {
	rows := make([]api.ReplicaStatus, 0, len(projects))
	for _, p := range projects {
		row, err := r.replicaStatus(ctx, p, "", opts)
		if err != nil {
			return nil, err
		}
		rows = append(rows, row)
	}
	return rows, nil
}

// ReplicaStatus builds one ReplicaStatus for project + replica distinguisher.
// Empty replica uses DefaultReplicaName (honoring opts.Network).
func (r Resolver) ReplicaStatus(ctx context.Context, p config.Project, replica string, opts StatusOptions) (api.ReplicaStatus, error) {
	return r.replicaStatus(ctx, p, replica, opts)
}

// ProjectStatus builds a ProjectStatus with workspace path, live replicas,
// default-replica summary, and an overall rollup (presence + change).
func (r Resolver) ProjectStatus(ctx context.Context, p config.Project, opts StatusOptions) (api.ProjectStatus, error) {
	ws, err := r.WorkspacePath(p)
	if err != nil {
		return api.ProjectStatus{}, fmt.Errorf("%s: %w", p.Name, err)
	}
	layout, _, err := r.layoutFor(p)
	if err != nil {
		return api.ProjectStatus{}, fmt.Errorf("%s: %w", p.Name, err)
	}

	defaultName, err := r.DefaultReplicaName(ctx, p, opts.Network)
	if err != nil {
		return api.ProjectStatus{}, fmt.Errorf("%s: %w", p.Name, err)
	}

	live, err := layout.ListLiveReplicas(p)
	if err != nil {
		return api.ProjectStatus{}, fmt.Errorf("%s: %w", p.Name, err)
	}

	// Collect unique replica names: all live + default (even if missing).
	seen := make(map[string]struct{}, len(live)+1)
	var names []string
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
	add(defaultName)
	sort.Strings(names)

	replicas := make([]api.ObservedReplica, 0, len(names))
	for _, name := range names {
		row, err := r.replicaStatus(ctx, p, name, opts)
		if err != nil {
			return api.ProjectStatus{}, err
		}
		replicas = append(replicas, row.ObservedReplica)
	}

	out := api.NewProjectStatus()
	out.CatalogProject = api.CatalogProjectFromConfig(p)
	out.Workspace = api.Workspace{
		Path:     ws,
		Presence: classifyWorkspaceDir(ws),
	}
	out.Replicas = replicas
	return out, nil
}

func (r Resolver) replicaStatus(ctx context.Context, p config.Project, replica string, opts StatusOptions) (api.ReplicaStatus, error) {
	var err error
	if strings.TrimSpace(replica) == "" {
		replica, err = r.DefaultReplicaName(ctx, p, opts.Network)
		if err != nil {
			return api.ReplicaStatus{}, err
		}
	}
	path, err := r.ReplicaPath(p, replica)
	if err != nil {
		return api.ReplicaStatus{}, fmt.Errorf("%s: %w", p.Name, err)
	}
	pres := presence.Classify(path)
	row := api.NewReplicaStatus()
	row.ReplicaRef = api.ReplicaRefFrom(p.Domain, p.Name, replica)
	row.Checkout = api.Checkout{
		Path:     path,
		Presence: api.PresenceFrom(pres),
	}
	row.Remote = p.Remote
	row.Tags = append([]string(nil), p.Tags...)

	if opts.Git && pres == presence.Present && r.Git != nil {
		probe, err := r.Git.Probe(ctx, path)
		applyProbe(&row.ObservedReplica, probe, err)
	}
	return row, nil
}

func applyProbe(row *api.ObservedReplica, probe gitcmd.ProbeResult, err error) {
	if err != nil {
		row.Change = &api.Change{VCS: api.VCSGit, Error: err.Error()}
		return
	}
	row.Change = changeFromProbe(probe)
	row.Head = headFromProbe(probe)
}

func changeFromProbe(p gitcmd.ProbeResult) *api.Change {
	ch := &api.Change{
		VCS:         api.VCSGit,
		Dirty:       p.Dirty,
		Untracked:   p.Untracked,
		NoUpstream:  p.NoUpstream,
		SyncUnknown: p.SyncUnknown,
		Error:       p.Error,
	}
	if p.Ahead > 0 {
		a := p.Ahead
		ch.Ahead = &a
	}
	if p.Behind > 0 {
		b := p.Behind
		ch.Behind = &b
	}
	return ch
}

func headFromProbe(p gitcmd.ProbeResult) *api.Head {
	h := &api.Head{VCS: api.VCSGit}
	if p.Branch != "" && p.Branch != "DETACHED" {
		h.Branch = p.Branch
	}
	return h
}

// classifyWorkspaceDir reports whether the project workspace directory exists.
// Unlike replica presence, this is not a git-checkout classifier.
func classifyWorkspaceDir(path string) api.Presence {
	if path == "" {
		return api.PresenceMissing
	}
	fi, err := os.Stat(path)
	if err != nil {
		if os.IsNotExist(err) {
			return api.PresenceMissing
		}
		return api.PresenceInvalid
	}
	if !fi.IsDir() {
		return api.PresenceInvalid
	}
	return api.PresencePresent
}
