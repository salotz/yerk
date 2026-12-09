package project

import (
	"fmt"
	"path/filepath"
	"sort"
	"strings"

	"github.com/salotz/yerk/internal/api"
	"github.com/salotz/yerk/internal/config"
	"github.com/salotz/yerk/internal/id"
	"github.com/salotz/yerk/internal/placement"
	"github.com/salotz/yerk/internal/presence"
	"github.com/salotz/yerk/internal/subproject"
	"github.com/salotz/yerk/internal/workspace"
)

// Index is a one-process URI↔path table (ADR 025).
// Resource is the dump envelope; Lookup uses the same layout rows.
type Index struct {
	Resource api.LocationIndex
	entries  []indexEntry
}

type indexEntry struct {
	p       config.Project
	layout  workspace.Layout
	ws      string
	eff     placement.Effective
	project api.ProjectInfo
	live    []api.ReplicaInfo
	subs    []api.SubprojectInfo
}

// BuildIndex resolves placement once per project and records workspace + live
// replica roots (cheap presence, no git). Missing catalog defaults are omitted.
func (r Resolver) BuildIndex(projects []config.Project) (Index, error) {
	idx := Index{Resource: api.NewLocationIndex()}
	if len(projects) == 0 {
		return idx, nil
	}

	projectsOut := make([]api.ProjectInfo, 0, len(projects))
	replicasOut := make([]api.ReplicaInfo, 0)
	subprojectsOut := make([]api.SubprojectInfo, 0)
	entries := make([]indexEntry, 0, len(projects))

	for _, p := range projects {
		layout, eff, err := r.layoutFor(p)
		if err != nil {
			r.warnf("warning: %s: skip path index: %v\n", p.ID(), err)
			continue
		}
		ws, err := layout.ProjectDir(p)
		if err != nil {
			r.warnf("warning: %s: skip path index: %v\n", p.ID(), err)
			continue
		}
		ws = filepath.Clean(ws)

		pi := api.NewProjectInfo()
		pi.CatalogProject = api.CatalogProjectFromConfig(p)
		pi.Workspace = api.Workspace{
			Path:      ws,
			Presence:  classifyWorkspaceDir(ws),
			Placement: placementInfo(eff),
		}

		liveNames, err := layout.ListLiveReplicas(p)
		if err != nil {
			r.warnf("warning: %s: list live replicas: %v\n", p.ID(), err)
			liveNames = nil
		}
		sort.Strings(liveNames)

		live := make([]api.ReplicaInfo, 0, len(liveNames))
		subs := make([]api.SubprojectInfo, 0)
		sentinels := r.Cat.EffectiveSentinels()
		for _, name := range liveNames {
			ri, err := replicaInfoFrom(p, name, layout, ws, eff)
			if err != nil {
				r.warnf("warning: %s: skip replica %q: %v\n", p.ID(), name, err)
				continue
			}
			live = append(live, ri)
			replicasOut = append(replicasOut, ri)
			if ri.Presence != api.PresencePresent {
				continue
			}
			hits, err := subproject.Scan(ri.Path, sentinels)
			if err != nil {
				r.warnf("warning: %s: subproject scan %s: %v\n", p.ID(), name, err)
				continue
			}
			for _, h := range hits {
				si := api.NewSubprojectInfo()
				si.SubprojectRef = api.SubprojectRefFrom(p.Domain, p.Name, name, h.Name)
				si.Checkout = api.Checkout{
					Path:     h.Path,
					Presence: api.PresenceFrom(presence.Classify(h.Path)),
				}
				si.Workspace = ri.Workspace
				subs = append(subs, si)
				subprojectsOut = append(subprojectsOut, si)
			}
		}

		projectsOut = append(projectsOut, pi)
		entries = append(entries, indexEntry{
			p:       p,
			layout:  layout,
			ws:      ws,
			eff:     eff,
			project: pi,
			live:    live,
			subs:    subs,
		})
	}

	idx.Resource.Projects = projectsOut
	idx.Resource.Replicas = replicasOut
	idx.Resource.Subprojects = subprojectsOut
	idx.entries = entries
	return idx, nil
}

func replicaInfoFrom(p config.Project, replica string, layout workspace.Layout, ws string, eff placement.Effective) (api.ReplicaInfo, error) {
	path, err := layout.ReplicaDir(p, replica)
	if err != nil {
		return api.ReplicaInfo{}, err
	}
	path = filepath.Clean(path)
	out := api.NewReplicaInfo()
	out.ReplicaRef = api.ReplicaRefFrom(p.Domain, p.Name, replica)
	out.Checkout = api.Checkout{
		Path:     path,
		Presence: api.PresenceFrom(presence.Classify(path)),
	}
	out.Remote = p.Remote
	out.Tags = append([]string(nil), p.Tags...)
	out.Workspace = &api.Workspace{
		Path:      ws,
		Placement: placementInfo(eff),
	}
	return out, nil
}

// LookupPaths maps many paths using one index. All-or-error: first miss fails.
func (r Resolver) LookupPaths(projects []config.Project, paths []string, kind LookupKind) ([]LookupResult, error) {
	if len(paths) == 0 {
		return nil, fmt.Errorf("lookup: no paths")
	}
	idx, err := r.BuildIndex(projects)
	if err != nil {
		return nil, err
	}
	out := make([]LookupResult, 0, len(paths))
	for _, p := range paths {
		got, err := idx.Lookup(p, kind)
		if err != nil {
			return nil, err
		}
		out = append(out, got)
	}
	return out, nil
}

// Lookup maps one path onto the index (ADR 015/025).
func (idx Index) Lookup(path string, kind LookupKind) (LookupResult, error) {
	abs, err := absLookupPath(path)
	if err != nil {
		return LookupResult{}, err
	}

	type hit struct {
		e       *indexEntry
		root    string
		replica string
		depth   int
	}
	var best *hit

	for i := range idx.entries {
		e := &idx.entries[i]

		for j := range e.live {
			rp := filepath.Clean(e.live[j].Path)
			if !pathUnderOrEqual(abs, rp) {
				continue
			}
			h := hit{e: e, root: rp, replica: e.live[j].Replica, depth: len(rp)}
			if best == nil || h.depth > best.depth {
				cp := h
				best = &cp
			}
		}

		repName, repPath, ok := matchReplicaUnder(e.layout, e.p, e.ws, abs)
		if ok {
			h := hit{e: e, root: repPath, replica: repName, depth: len(repPath)}
			if best == nil || h.depth > best.depth {
				cp := h
				best = &cp
			}
		}

		if kind == LookupReplica {
			continue
		}
		if !pathUnderOrEqual(abs, e.ws) {
			continue
		}
		h := hit{e: e, root: e.ws, depth: len(e.ws)}
		if best == nil || h.depth > best.depth {
			cp := h
			best = &cp
		}
	}

	if best == nil {
		if kind == LookupReplica {
			return LookupResult{}, fmt.Errorf("path %q is not under a known replica", abs)
		}
		return LookupResult{}, fmt.Errorf("path %q is not under a known project or replica", abs)
	}

	if best.replica != "" && kind != LookupProject {
		if kind != LookupReplica {
			if sub := best.e.subprojectAt(abs); sub != nil {
				out := *sub
				out.MatchedPath = abs
				return LookupResult{Subproject: &out}, nil
			}
		}
		info, err := best.e.replicaInfo(best.replica)
		if err != nil {
			return LookupResult{}, err
		}
		info.MatchedPath = abs
		return LookupResult{Replica: &info}, nil
	}

	info := best.e.project
	info.MatchedPath = abs
	return LookupResult{Project: &info}, nil
}

func (e *indexEntry) subprojectAt(abs string) *api.SubprojectInfo {
	var best *api.SubprojectInfo
	for i := range e.subs {
		s := &e.subs[i]
		if !pathUnderOrEqual(abs, s.Path) {
			continue
		}
		if best == nil || len(s.Path) > len(best.Path) {
			best = s
		}
	}
	return best
}

// SubprojectInfo returns one named subproject in a replica (ADR 026).
func (r Resolver) SubprojectInfo(p config.Project, replica, name string) (api.SubprojectInfo, error) {
	replica = strings.TrimSpace(replica)
	name = strings.TrimSpace(name)
	if replica == "" || name == "" {
		return api.SubprojectInfo{}, fmt.Errorf("%s: replica and subproject required", p.ID())
	}
	idx, err := r.BuildIndex([]config.Project{p})
	if err != nil {
		return api.SubprojectInfo{}, err
	}
	for i := range idx.Resource.Subprojects {
		s := idx.Resource.Subprojects[i]
		if s.Replica == replica && s.Subproject == name {
			return s, nil
		}
	}
	return api.SubprojectInfo{}, fmt.Errorf("subproject %q not found in %s", name, id.ReplicaURI(p.Domain, p.Name, replica))
}

// ListSubprojects returns sentinel hits. Empty replica lists every live replica.
func (r Resolver) ListSubprojects(p config.Project, replica string) ([]api.SubprojectInfo, error) {
	replica = strings.TrimSpace(replica)
	idx, err := r.BuildIndex([]config.Project{p})
	if err != nil {
		return nil, err
	}
	if replica == "" {
		return idx.Resource.Subprojects, nil
	}
	var out []api.SubprojectInfo
	for _, s := range idx.Resource.Subprojects {
		if s.Replica == replica {
			out = append(out, s)
		}
	}
	return out, nil
}

func (e *indexEntry) replicaInfo(name string) (api.ReplicaInfo, error) {
	name = strings.TrimSpace(name)
	for i := range e.live {
		if e.live[i].Replica == name {
			return e.live[i], nil
		}
	}
	return replicaInfoFrom(e.p, name, e.layout, e.ws, e.eff)
}
