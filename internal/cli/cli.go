// Package cli is the yerk command-line interface.
package cli

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"
	"text/tabwriter"

	"github.com/salotz/yerk/internal/api"
	"github.com/salotz/yerk/internal/config"
	"github.com/salotz/yerk/internal/envvars"
	"github.com/salotz/yerk/internal/gitcmd"
	"github.com/salotz/yerk/internal/id"
	"github.com/salotz/yerk/internal/presence"
	"github.com/salotz/yerk/internal/project"
	"github.com/salotz/yerk/internal/state"
	"github.com/salotz/yerk/internal/version"
	"github.com/salotz/yerk/internal/workspace"
	"github.com/spf13/cobra"
	"gopkg.in/yaml.v3"
)

// IO bundles process streams so tests can capture output.
type IO struct {
	In  io.Reader
	Out io.Writer
	Err io.Writer
}

// DefaultIO uses the process stdio streams.
func DefaultIO() IO {
	return IO{In: os.Stdin, Out: os.Stdout, Err: os.Stderr}
}

// NewRoot builds the root cobra command.
func NewRoot(streams IO) *cobra.Command {
	root := &cobra.Command{
		Use:           "yerk",
		Short:         "Host multi-project manager (replicas, locals, status); speaks PRJX",
		Long:          longHelp + "\n" + envvars.FormatRootHelp(),
		SilenceUsage:  true,
		SilenceErrors: true,
	}

	root.SetIn(streams.In)
	root.SetOut(streams.Out)
	root.SetErr(streams.Err)

	root.AddCommand(newVersionCmd(streams))
	root.AddCommand(newStatusCmd(streams))
	root.AddCommand(newPathCmd(streams))
	root.AddCommand(newGetCmd(streams))
	root.AddCommand(newLookupCmd(streams))
	root.AddCommand(newProjectCmd(streams))
	root.AddCommand(newReplicaCmd(streams))
	root.AddCommand(newWorkspaceCmd(streams))
	root.AddCommand(newMaterializeCmd(streams))
	root.AddCommand(newStateCmd(streams))
	root.AddCommand(newConfigCmd(streams))
	root.AddCommand(newContextCmd(streams))
	root.AddCommand(newCatalogCmd(streams))
	root.AddCommand(newEnvvarsCmd(streams))

	return root
}

// Execute runs the root command with process args.
func Execute(ctx context.Context, streams IO, args []string) error {
	root := NewRoot(streams)
	root.SetArgs(args)
	return root.ExecuteContext(ctx)
}

const longHelp = `yerk is a host-level multi-project manager.

It keeps a project catalog, materializes replicas into a workspace layout,
resolves paths by identifier, reports presence and change status, and
exposes get/lookup for agents and tools.
Vocabulary aligns with PRJX (project, replica, workspace).

Project identity (ADR 012): bare domain/name[/replica] or yerk://… URI.
Short unique names expand; ambiguous short names error.

Read one resource: yerk get <id>, yerk lookup <path> (--output json|yaml).
Path index: yerk path --all (--output json|yaml).
Agent dumps: yerk context; yerk context dir [path].

Default files:
  Tool config:  $XDG_CONFIG_HOME/yerk/config.toml
  Catalog:      $XDG_CONFIG_HOME/yerk/catalog.toml

Environment help: primary YERK__ knobs are summarized below.
Full documentation: yerk help envvars. Live values: yerk envvars.
`

// withEnv appends the primary env section for a command path to Long.
func withEnv(long, commandPath string) string {
	long = strings.TrimRight(long, "\n")
	return long + "\n\n" + envvars.FormatCommandHelp(commandPath)
}

func newEnvvarsCmd(streams IO) *cobra.Command {
	var output string
	// Long = documentation (yerk help envvars / yerk envvars --help).
	// Run = live process values (app-scoped env table). ADR 005.
	cmd := &cobra.Command{
		Use:   "envvars",
		Short: "Print yerk-relevant environment variable values for this process",
		Long:  envvars.FormatFullReference(),
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if err := validateOutputFlag(output); err != nil {
				return err
			}
			if isStructuredOutput(output) {
				return writeStructured(streams.Out, output, envVarsResource(envvars.CollectLiveValues(nil, os.Environ())))
			}
			text := envvars.FormatLiveValues(nil, os.Environ())
			if !strings.HasSuffix(text, "\n") {
				text += "\n"
			}
			_, err := fmt.Fprint(streams.Out, text)
			return err
		},
	}
	cmd.Flags().StringVar(&output, "output", "", "Output format: json|yaml|table (default: human table)")
	return cmd
}

func envVarsResource(rows []envvars.LiveValue) api.EnvVars {
	out := api.NewEnvVars()
	if len(rows) == 0 {
		out.Vars = []api.EnvVarValue{}
		return out
	}
	out.Vars = make([]api.EnvVarValue, 0, len(rows))
	for _, r := range rows {
		out.Vars = append(out.Vars, api.EnvVarValue{
			Name:  r.Name,
			Value: r.Value,
			Set:   r.Set,
			Extra: r.Extra,
		})
	}
	return out
}

func newVersionCmd(streams IO) *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Print version identity",
		Long:  withEnv("Print the yerk version identity string. Does not load config or catalog.", "version"),
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			_, err := fmt.Fprintln(streams.Out, "yerk", version.String())
			return err
		},
	}
}

func newStatusCmd(streams IO) *cobra.Command {
	var (
		tagFilter    string
		domainFilter string
		presenceOnly bool
		network      bool
		gitCompat    bool // deprecated alias; ignored when presence-only is set
		output       string
	)
	cmd := &cobra.Command{
		Use:   "status [project [replica]]",
		Short: "Show project or replica presence and change status",
		Long: withEnv(`Show status for catalog projects (default) or a single project/replica.

  yerk status                         → all projects (or --tag / --domain)
  yerk status <project>               → one project
  yerk status <project> <replica>     → one replica checkout
  yerk status --tag <name>            → projects with declared tag
  yerk status --domain <name>         → projects in catalog domain

Project rows emphasize the project workspace path and summarize the default
replica (presence/change). There is no REPLICA column on the project view;
use status <project> <replica> for replica-scoped detail.

Change probes run by default when a replica is present (dirty, untracked,
ahead/behind, …). Pass --presence-only to skip git change probes (fast).

With --network (or without --presence-only): may use git ls-remote for the
default branch when default_replica is unset (otherwise catalog override or
fallback "main"). With --presence-only and no --network, default branch is
catalog override or "main" only (no ls-remote).

--tag must appear in the catalog's top-level tags list. --domain matches
catalog project.domain (not a closed vocabulary). Same selection model as
workspace ensure and materialize (names | --all | --tag | --domain).

Default output is a human table (or single-project detail). Pass --output
json|yaml for api resources; --output table forces the human table layout.`, "status"),
		Args: cobra.MaximumNArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := validateOutputFlag(output); err != nil {
				return err
			}
			tagFilter = strings.TrimSpace(tagFilter)
			domainFilter = strings.TrimSpace(domainFilter)
			nFilter := 0
			if tagFilter != "" {
				nFilter++
			}
			if domainFilter != "" {
				nFilter++
			}
			if len(args) > 0 {
				nFilter++
			}
			if nFilter > 1 {
				return errors.New("status: pass --tag, --domain, or project args, not a combination")
			}
			// Change on by default; --presence-only opts out. Legacy --git is
			// accepted as a no-op so old scripts keep working.
			withGit := !presenceOnly
			_ = gitCompat

			cfg, err := config.Load()
			if err != nil {
				return err
			}
			cat, err := config.LoadCatalog()
			if err != nil {
				return err
			}
			if len(cat.Projects) == 0 {
				fmt.Fprintln(streams.Out, "No projects in catalog.")
				catPath, _ := config.CatalogPath()
				fmt.Fprintf(streams.Out, "Catalog: %s\n", catPath)
				fmt.Fprintln(streams.Out, "Add [[projects]] entries, then re-run: yerk status")
				return nil
			}

			res, err := project.NewResolver(cfg, gitcmd.New())
			if err != nil {
				return err
			}
			// Network for default-branch discovery when probing change, or
			// when the operator asked for --network explicitly.
			useNet := network || withGit
			opts := project.StatusOptions{Git: withGit, Network: useNet}

			structured := isStructuredOutput(output)
			if !structured {
				fmt.Fprintf(streams.Out, "workspace.style=%s\n", res.Layout.Style)
			}

			if len(args) >= 1 {
				p, ref, err := resolveProjectArgs(cat, args)
				if err != nil {
					return err
				}
				if ref.IsReplica() {
					row, err := res.ReplicaStatus(cmd.Context(), p, ref.Replica, opts)
					if err != nil {
						return err
					}
					return printReplicaStatusOutput(streams.Out, []api.ReplicaStatus{row}, withGit, output)
				}
				rows, err := res.ProjectStatuses(cmd.Context(), []config.Project{p}, opts)
				if err != nil {
					return err
				}
				if len(rows) == 0 {
					return fmt.Errorf("status: no project status rows")
				}
				// Single-project: summary + per-replica table (or structured resource).
				return printProjectStatusDetailOutput(streams.Out, rows[0], withGit, output)
			}

			// Project list (all, --tag, or --domain)
			var projects []config.Project
			switch {
			case tagFilter != "":
				projects, err = cat.SelectByTag(tagFilter)
				if err != nil {
					return err
				}
				if !structured {
					fmt.Fprintf(streams.Out, "filter.tag=%s\n", tagFilter)
				}
			case domainFilter != "":
				projects, err = cat.SelectByDomain(domainFilter)
				if err != nil {
					return err
				}
				if !structured {
					fmt.Fprintf(streams.Out, "filter.domain=%s\n", domainFilter)
				}
			default:
				projects = append([]config.Project(nil), cat.Projects...)
			}
			if len(projects) == 0 {
				if tagFilter != "" {
					fmt.Fprintf(streams.Out, "No projects matched tag %q.\n", tagFilter)
					return nil
				}
				if domainFilter != "" {
					fmt.Fprintf(streams.Out, "No projects matched domain %q.\n", domainFilter)
					return nil
				}
				fmt.Fprintln(streams.Out, "No projects in catalog.")
				return nil
			}

			rows, err := res.ProjectStatuses(cmd.Context(), projects, opts)
			if err != nil {
				return err
			}
			return printProjectStatusListOutput(streams.Out, rows, withGit, output)
		},
	}
	cmd.Flags().StringVar(&tagFilter, "tag", "", "Only projects with this declared catalog tag")
	cmd.Flags().StringVar(&domainFilter, "domain", "", "Only projects in this catalog domain")
	cmd.Flags().BoolVar(&presenceOnly, "presence-only", false, "Skip git change probes (presence only)")
	cmd.Flags().BoolVar(&network, "network", false, "Resolve default branch via git ls-remote")
	cmd.Flags().StringVar(&output, "output", "", "Output format: json|yaml|table (default: human table/detail)")
	// Deprecated: change is on by default; kept so old invocations do not error.
	cmd.Flags().BoolVar(&gitCompat, "git", false, "Deprecated: change probes are on by default (no-op)")
	_ = cmd.Flags().MarkHidden("git")
	return cmd
}

func newPathCmd(streams IO) *cobra.Command {
	var (
		all    bool
		output string
	)
	cmd := &cobra.Command{
		Use:     "path [project [replica]]",
		Aliases: []string{"resolve"},
		Short:   "Print the project workspace path, a replica path, or dump all live locations",
		Long: withEnv(`Resolve on-disk paths for a catalog project (no side effects).

  yerk path <project-id>                  → project workspace directory
  yerk path <project-id> <replica>        → that replica's checkout path
  yerk path <project-id>/<replica>        → replica path (id form)
  yerk path yerk://domain/name[/replica]  → same via canonical URI
  yerk path --all                         → every workspace + live replica

Project id: short unique name, domain/name, or yerk://… (ADR 012).
Workspace comes from host config (ADR 014): optional [domains] root + name,
or a config [[projects]] path (absolute/~/ override or relative under the root).
Effective workspace style (host / dir-local / catalog / state / env) places the
replica (workspace-dir: <workspace>/<replica>).

Default replica is not implied for identity: pass the distinguisher explicitly.

--all dumps the full catalog path index in one process (ADR 025): each
project workspace and each live replica checkout (missing defaults omitted),
plus in-replica subproject sentinel roots (prototype .prjx-subproject.str).
Human output is a URI/path/presence table (nested subproject URI after replica).
Pass --output json|yaml for a LocationIndex
resource. --output is only valid with --all.
Single-id path stays one path line (no structured output).`, "path"),
		Args: cobra.MaximumNArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := validateOutputFlag(output); err != nil {
				return err
			}
			if all && len(args) > 0 {
				return errors.New("path: pass --all or a project, not both")
			}
			if !all && len(args) == 0 {
				return errors.New("path: name a project, or pass --all")
			}
			if !all && isStructuredOutput(output) {
				return errors.New("path: --output json|yaml is only valid with --all")
			}

			cfg, err := config.Load()
			if err != nil {
				return err
			}
			cat, err := config.LoadCatalog()
			if err != nil {
				return err
			}
			res, err := project.NewResolver(cfg, gitcmd.New())
			if err != nil {
				return err
			}
			res.Cat = cat
			res.Warn = streams.Err

			if all {
				idx, err := res.BuildIndex(cat.Projects)
				if err != nil {
					return err
				}
				if isStructuredOutput(output) {
					return writeStructured(streams.Out, output, idx.Resource)
				}
				return printLocationIndex(streams.Out, idx.Resource)
			}

			p, ref, err := resolveProjectArgs(cat, args)
			if err != nil {
				return err
			}
			var path string
			switch {
			case ref.IsSubproject():
				info, err2 := res.SubprojectInfo(p, ref.Replica, ref.Subproject)
				err = err2
				path = info.Path
			case ref.IsReplica():
				path, err = res.ReplicaPath(p, ref.Replica)
			default:
				path, err = res.WorkspacePath(p)
			}
			if err != nil {
				return err
			}
			_, err = fmt.Fprintln(streams.Out, path)
			return err
		},
	}
	cmd.Flags().BoolVar(&all, "all", false, "Dump every catalog workspace and live replica path")
	cmd.Flags().StringVar(&output, "output", "", "Output format with --all: json|yaml|table (default: human table)")
	return cmd
}

func newGetCmd(streams IO) *cobra.Command {
	var output string
	cmd := &cobra.Command{
		Use:   "get <id>",
		Short: "Show project, replica, or subproject info by identifier",
		Long: withEnv(`Read one project, replica, or subproject resource by identifier (ADR 015/026).

  yerk get <project-id>                 → project info (not default replica)
  yerk get <project-id>/<replica>       → replica info
  yerk get <project-id>/<replica>/<sub> → subproject info (nested path ok)
  yerk get yerk://domain/name[/replica[/sub…]]

Id forms: short unique name, domain/name, or yerk://… (ADR 012). A project id
never auto-expands to the main replica.

Default output is human key/value text. Pass --output json|yaml for a single
api resource (apiVersion yerk/v1alpha1); --output table keeps human layout.

See also: yerk project get, yerk replica get, yerk lookup.`, "get"),
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := validateOutputFlag(output); err != nil {
				return err
			}
			cfg, cat, res, err := loadResolver(streams)
			if err != nil {
				return err
			}
			_ = cfg
			p, ref, err := resolveProjectArgs(cat, args)
			if err != nil {
				return err
			}
			if ref.IsSubproject() {
				info, err := res.SubprojectInfo(p, ref.Replica, ref.Subproject)
				if err != nil {
					return err
				}
				return printSubprojectInfo(streams.Out, info, output)
			}
			if ref.IsReplica() {
				info, err := res.ReplicaInfo(p, ref.Replica)
				if err != nil {
					return err
				}
				return printReplicaInfo(streams.Out, info, output)
			}
			info, err := res.ProjectInfo(p)
			if err != nil {
				return err
			}
			return printProjectInfo(streams.Out, info, output)
		},
	}
	cmd.Flags().StringVar(&output, "output", "", "Output format: json|yaml|table (default: human text)")
	return cmd
}

func newLookupCmd(streams IO) *cobra.Command {
	var output string
	cmd := &cobra.Command{
		Use:   "lookup <path> [path...]",
		Short: "Show project or replica info for an on-disk path",
		Long: withEnv(`Map a filesystem path to a catalog project or replica (ADR 015/025).

  yerk lookup <path>          → replica info if under a checkout root, else project
  yerk lookup .               → resolve cwd
  yerk lookup <path> <path>…  → many paths, one process (all or error)
  yerk lookup -               → paths from stdin, one per line

Walk-up: any subdirectory under a known workspace or replica root matches.
Longest matching root wins when multiple projects could apply.
Replica roots need not sit under the workspace directory.

Default output is one canonical URI per line. Pass --output json|yaml for
structured api resources; --output table keeps URI lines.
One path: a single ProjectInfo or ReplicaInfo document.
Two or more paths: a JSON/YAML array of those resources.

See also: yerk project lookup, yerk replica lookup, yerk get, yerk path --all.`, "lookup"),
		Args: cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := validateOutputFlag(output); err != nil {
				return err
			}
			paths, err := collectLookupPaths(args, streams.In)
			if err != nil {
				return err
			}
			_, cat, res, err := loadResolver(streams)
			if err != nil {
				return err
			}
			results, err := res.LookupPaths(cat.Projects, paths, project.LookupAny)
			if err != nil {
				return err
			}
			return printLookupResults(streams.Out, results, output)
		},
	}
	cmd.Flags().StringVar(&output, "output", "", "Output format: json|yaml|table (default: URI lines)")
	return cmd
}

func newProjectCmd(streams IO) *cobra.Command {
	root := &cobra.Command{
		Use:   "project",
		Short: "Project-scoped get and lookup",
		Long: withEnv(`Project-scoped reads (ADR 015).

  yerk project get <project-id>       → project info
  yerk project lookup <path>          → project info for a path under its workspace

Universal forms: yerk get, yerk lookup.`, "project"),
		RunE: requireSubcommand,
	}
	root.AddCommand(newProjectGetCmd(streams))
	root.AddCommand(newProjectLookupCmd(streams))
	root.AddCommand(newProjectSubprojectsCmd(streams))
	return root
}

func newProjectGetCmd(streams IO) *cobra.Command {
	var output string
	cmd := &cobra.Command{
		Use:   "get <project-id>",
		Short: "Show project info by identifier",
		Long: withEnv(`Read project info by id (no replica segment).

  yerk project get personal/yerk
  yerk project get yerk://personal/yerk

Rejects replica ids; use yerk replica get or yerk get <id>/<replica>.`, "project get"),
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := validateOutputFlag(output); err != nil {
				return err
			}
			_, cat, res, err := loadResolver(streams)
			if err != nil {
				return err
			}
			p, ref, err := resolveProjectArgs(cat, args)
			if err != nil {
				return err
			}
			if ref.IsSubproject() || ref.IsReplica() {
				return fmt.Errorf("project get: %q is not a project id; use yerk get", args[0])
			}
			info, err := res.ProjectInfo(p)
			if err != nil {
				return err
			}
			return printProjectInfo(streams.Out, info, output)
		},
	}
	cmd.Flags().StringVar(&output, "output", "", "Output format: json|yaml|table (default: human text)")
	return cmd
}

func newProjectLookupCmd(streams IO) *cobra.Command {
	var output string
	cmd := &cobra.Command{
		Use:   "lookup <path>",
		Short: "Show project info for an on-disk path",
		Long: withEnv(`Map a path under a project workspace to project info (ADR 015).

Paths under a replica still resolve to the owning project.`, "project lookup"),
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := validateOutputFlag(output); err != nil {
				return err
			}
			_, cat, res, err := loadResolver(streams)
			if err != nil {
				return err
			}
			result, err := res.LookupPath(cat.Projects, args[0], project.LookupProject)
			if err != nil {
				return err
			}
			return printLookupResult(streams.Out, result, output)
		},
	}
	cmd.Flags().StringVar(&output, "output", "", "Output format: json|yaml|table (default: human text)")
	return cmd
}

func newProjectSubprojectsCmd(streams IO) *cobra.Command {
	var output string
	cmd := &cobra.Command{
		Use:   "subprojects <project-id>",
		Short: "List subproject roots on live replicas",
		Long: withEnv(`List in-replica subproject sentinels for a project (ADR 026).

  yerk project subprojects scratch/yerk-test-project

Every live replica is scanned. For one replica: yerk replica subprojects.`, "project subprojects"),
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := validateOutputFlag(output); err != nil {
				return err
			}
			_, cat, res, err := loadResolver(streams)
			if err != nil {
				return err
			}
			p, ref, err := resolveProjectArgs(cat, args)
			if err != nil {
				return err
			}
			if ref.IsReplica() || ref.IsSubproject() {
				return fmt.Errorf("project subprojects: %q is not a project id", args[0])
			}
			items, err := res.ListSubprojects(p, "")
			if err != nil {
				return err
			}
			return printSubprojectList(streams.Out, items, output)
		},
	}
	cmd.Flags().StringVar(&output, "output", "", "Output format: json|yaml|table (default: human table)")
	return cmd
}

func newReplicaCmd(streams IO) *cobra.Command {
	root := &cobra.Command{
		Use:   "replica",
		Short: "Replica get, lookup, and create",
		Long: withEnv(`Replica-scoped commands (ADR 015, ADR 016).

  yerk replica get <project-id> <replica>
  yerk replica get <project-id>/<replica>
  yerk replica lookup <path>
  yerk replica create <project-id> <replica>
  yerk replica create <project-id>/<replica>

Universal reads: yerk get, yerk lookup.
Bootstrap from remote: yerk materialize (not create).`, "replica"),
		RunE: requireSubcommand,
	}
	root.AddCommand(newReplicaGetCmd(streams))
	root.AddCommand(newReplicaLookupCmd(streams))
	root.AddCommand(newReplicaSubprojectsCmd(streams))
	root.AddCommand(newReplicaCreateCmd(streams))
	return root
}

func newReplicaCreateCmd(streams IO) *cobra.Command {
	var (
		methodFlag string
		styleFlag  string
	)
	cmd := &cobra.Command{
		Use:   "create <project-id> [replica]",
		Short: "Create a replica checkout (worktree or clone method)",
		Long: withEnv(`Spin out a new replica under the project workspace layout (ADR 016).

  yerk replica create <project-id> <replica>
  yerk replica create <project-id>/<replica>
  yerk replica create yerk://domain/name/replica

Methods:
  worktree (default) — git worktree add from the main replica hub
  clone              — git clone of the catalog remote at the style path

Method sources (CLI wins): --method → catalog replica_method → worktree.

worktree requires the main replica (default_replica or "main") to already be
present. Materialize main first if missing — create does not auto-bootstrap.

Replica distinguisher is required (no default expansion). Destination must not
already be a usable checkout (refuse; unlike materialize's already-present ok).

--workspace-style is explicit placement for this invoke (errors if contradicts
bound state). On success, binds host project state on first init.

Prints the absolute replica path on stdout.

See also: yerk materialize, yerk replica get, yerk path.`, "replica create"),
		Args: cobra.RangeArgs(1, 2),
		RunE: func(cmd *cobra.Command, args []string) error {
			_, cat, res, err := loadResolver(streams)
			if err != nil {
				return err
			}
			res.CLIStyle = styleFlag
			p, ref, err := resolveProjectArgs(cat, args)
			if err != nil {
				return err
			}
			if !ref.IsReplica() {
				return errors.New("replica create: replica distinguisher required (id third segment or second argument)")
			}
			ctx := cmd.Context()
			result, err := res.CreateReplica(ctx, p, ref.Replica, project.CreateReplicaOptions{
				Method:   methodFlag,
				CLIStyle: styleFlag,
			})
			if err != nil {
				return err
			}
			fmt.Fprintf(streams.Err, "created %s replica %s via %s -> %s\n", p.ID(), ref.Replica, result.Method, result.Path)
			fmt.Fprintln(streams.Out, result.Path)
			return nil
		},
	}
	cmd.Flags().StringVar(&methodFlag, "method", "", "Replica method: worktree|clone (default: catalog or worktree)")
	cmd.Flags().StringVar(&styleFlag, "workspace-style", "", "Explicit workspace style (errors if contradicts bound state)")
	return cmd
}

func newReplicaGetCmd(streams IO) *cobra.Command {
	var output string
	cmd := &cobra.Command{
		Use:   "get <project-id> [replica]",
		Short: "Show replica info by identifier",
		Long: withEnv(`Read replica info by id.

  yerk replica get personal/yerk main
  yerk replica get personal/yerk/main
  yerk replica get yerk://personal/yerk/main

Replica distinguisher is required (no default-replica expansion).`, "replica get"),
		Args: cobra.RangeArgs(1, 2),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := validateOutputFlag(output); err != nil {
				return err
			}
			_, cat, res, err := loadResolver(streams)
			if err != nil {
				return err
			}
			p, ref, err := resolveProjectArgs(cat, args)
			if err != nil {
				return err
			}
			if ref.IsSubproject() {
				return fmt.Errorf("replica get: %q includes a subproject; use yerk get", args[0])
			}
			if !ref.IsReplica() {
				return errors.New("replica get: replica distinguisher required (id third segment or second argument)")
			}
			info, err := res.ReplicaInfo(p, ref.Replica)
			if err != nil {
				return err
			}
			return printReplicaInfo(streams.Out, info, output)
		},
	}
	cmd.Flags().StringVar(&output, "output", "", "Output format: json|yaml|table (default: human text)")
	return cmd
}

func newReplicaLookupCmd(streams IO) *cobra.Command {
	var output string
	cmd := &cobra.Command{
		Use:   "lookup <path>",
		Short: "Show replica info for an on-disk path",
		Long: withEnv(`Map a path under a replica checkout to replica info (ADR 015).

Errors if the path is only under a project workspace and not under a replica root.`, "replica lookup"),
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := validateOutputFlag(output); err != nil {
				return err
			}
			_, cat, res, err := loadResolver(streams)
			if err != nil {
				return err
			}
			result, err := res.LookupPath(cat.Projects, args[0], project.LookupReplica)
			if err != nil {
				return err
			}
			return printLookupResult(streams.Out, result, output)
		},
	}
	cmd.Flags().StringVar(&output, "output", "", "Output format: json|yaml|table (default: human text)")
	return cmd
}

func newReplicaSubprojectsCmd(streams IO) *cobra.Command {
	var output string
	cmd := &cobra.Command{
		Use:   "subprojects <project-id> [replica]",
		Short: "List subproject roots in one replica",
		Long: withEnv(`List in-replica subproject sentinels for one replica (ADR 026).

  yerk replica subprojects scratch/yerk-test-project/main
  yerk replica subprojects scratch/yerk-test-project main

All live replicas: yerk project subprojects.`, "replica subprojects"),
		Args: cobra.RangeArgs(1, 2),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := validateOutputFlag(output); err != nil {
				return err
			}
			_, cat, res, err := loadResolver(streams)
			if err != nil {
				return err
			}
			p, ref, err := resolveProjectArgs(cat, args)
			if err != nil {
				return err
			}
			if ref.IsSubproject() {
				return fmt.Errorf("replica subprojects: %q includes a subproject; use yerk get", args[0])
			}
			if !ref.IsReplica() {
				return errors.New("replica subprojects: replica distinguisher required")
			}
			items, err := res.ListSubprojects(p, ref.Replica)
			if err != nil {
				return err
			}
			return printSubprojectList(streams.Out, items, output)
		},
	}
	cmd.Flags().StringVar(&output, "output", "", "Output format: json|yaml|table (default: human table)")
	return cmd
}

// loadResolver loads host config + catalog and builds a Resolver (stderr warnings).
func loadResolver(streams IO) (config.Config, config.Catalog, project.Resolver, error) {
	cfg, err := config.Load()
	if err != nil {
		return config.Config{}, config.Catalog{}, project.Resolver{}, err
	}
	cat, err := config.LoadCatalog()
	if err != nil {
		return config.Config{}, config.Catalog{}, project.Resolver{}, err
	}
	res, err := project.NewResolver(cfg, gitcmd.New())
	if err != nil {
		return config.Config{}, config.Catalog{}, project.Resolver{}, err
	}
	res.Cat = cat
	res.Warn = streams.Err
	return cfg, cat, res, nil
}

// validateOutputFlag accepts the shared --output surface:
// omit / "" / "table" → human layout; "json" | "yaml" → structured.
func validateOutputFlag(output string) error {
	switch strings.TrimSpace(output) {
	case "", "json", "yaml", "table":
		return nil
	default:
		return fmt.Errorf("unsupported --output %q (want json, yaml, table, or omit for human default)", output)
	}
}

func isStructuredOutput(output string) bool {
	switch strings.TrimSpace(output) {
	case "json", "yaml":
		return true
	default:
		return false
	}
}

// writeStructured encodes v as indented JSON or YAML per --output.
// Call only when isStructuredOutput(output) is true.
// YAML reuses json field names (ADR 011/019): encode via JSON map intermediate
// so structs need only `json` tags.
func writeStructured(w io.Writer, output string, v any) error {
	switch strings.TrimSpace(output) {
	case "json":
		enc := json.NewEncoder(w)
		enc.SetIndent("", "  ")
		return enc.Encode(v)
	case "yaml":
		b, err := json.Marshal(v)
		if err != nil {
			return err
		}
		var raw any
		if err := json.Unmarshal(b, &raw); err != nil {
			return err
		}
		enc := yaml.NewEncoder(w)
		enc.SetIndent(2)
		if err := enc.Encode(raw); err != nil {
			return err
		}
		return enc.Close()
	default:
		return fmt.Errorf("writeStructured: not a structured format %q", output)
	}
}

func collectLookupPaths(args []string, in io.Reader) ([]string, error) {
	var paths []string
	sawStdin := false
	for _, a := range args {
		a = strings.TrimSpace(a)
		if a == "" {
			continue
		}
		if a == "-" {
			if sawStdin {
				continue
			}
			sawStdin = true
			extra, err := readPathLines(in)
			if err != nil {
				return nil, err
			}
			paths = append(paths, extra...)
			continue
		}
		paths = append(paths, a)
	}
	if len(paths) == 0 {
		return nil, errors.New("lookup: no paths")
	}
	return paths, nil
}

func readPathLines(r io.Reader) ([]string, error) {
	if r == nil {
		return nil, errors.New("lookup: stdin is not available")
	}
	sc := bufio.NewScanner(r)
	var out []string
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		out = append(out, line)
	}
	if err := sc.Err(); err != nil {
		return nil, fmt.Errorf("lookup: read stdin: %w", err)
	}
	return out, nil
}

func printLocationIndex(w io.Writer, idx api.LocationIndex) error {
	if len(idx.Projects) == 0 && len(idx.Replicas) == 0 {
		fmt.Fprintln(w, "No projects in catalog.")
		return nil
	}
	tw := tabwriter.NewWriter(w, 0, 4, 2, ' ', 0)
	fmt.Fprintf(tw, "URI\tPATH\tPRESENCE\n")
	replicasByProject := make(map[string][]api.ReplicaInfo, len(idx.Projects))
	for _, ri := range idx.Replicas {
		key := ri.Domain + "/" + ri.Name
		replicasByProject[key] = append(replicasByProject[key], ri)
	}
	subsByReplica := make(map[string][]api.SubprojectInfo, len(idx.Subprojects))
	for _, s := range idx.Subprojects {
		key := id.ReplicaURI(s.Domain, s.Name, s.Replica)
		subsByReplica[key] = append(subsByReplica[key], s)
	}
	for _, pi := range idx.Projects {
		fmt.Fprintf(tw, "%s\t%s\t%s\n", pi.URI, pi.Workspace.Path, dash(string(pi.Workspace.Presence)))
		key := pi.Domain + "/" + pi.Name
		for _, ri := range replicasByProject[key] {
			fmt.Fprintf(tw, "%s\t%s\t%s\n", ri.URI, ri.Path, dash(string(ri.Presence)))
			for _, s := range subsByReplica[ri.URI] {
				fmt.Fprintf(tw, "%s\t%s\t%s\n", s.URI, s.Path, dash(string(s.Presence)))
			}
		}
	}
	return tw.Flush()
}

func printLookupResults(w io.Writer, results []project.LookupResult, output string) error {
	if len(results) == 0 {
		return errors.New("lookup: empty result")
	}
	if len(results) == 1 {
		return printLookupResult(w, results[0], output)
	}
	if isStructuredOutput(output) {
		docs := make([]any, 0, len(results))
		for _, r := range results {
			if r.Subproject != nil {
				docs = append(docs, *r.Subproject)
				continue
			}
			if r.Replica != nil {
				docs = append(docs, *r.Replica)
				continue
			}
			if r.Project != nil {
				docs = append(docs, *r.Project)
				continue
			}
			return errors.New("lookup: empty result")
		}
		return writeStructured(w, output, docs)
	}
	for _, r := range results {
		uri, err := lookupResultURI(r)
		if err != nil {
			return err
		}
		fmt.Fprintln(w, uri)
	}
	return nil
}

func printLookupResult(w io.Writer, result project.LookupResult, output string) error {
	// Default / table: URI only. Structured formats keep the full resource.
	// Human key/value detail is yerk get <uri>, not lookup.
	if !isStructuredOutput(output) {
		uri, err := lookupResultURI(result)
		if err != nil {
			return err
		}
		fmt.Fprintln(w, uri)
		return nil
	}
	if result.Subproject != nil {
		return printSubprojectInfo(w, *result.Subproject, output)
	}
	if result.Replica != nil {
		return printReplicaInfo(w, *result.Replica, output)
	}
	if result.Project != nil {
		return printProjectInfo(w, *result.Project, output)
	}
	return errors.New("lookup: empty result")
}

func lookupResultURI(result project.LookupResult) (string, error) {
	if result.Subproject != nil {
		uri := strings.TrimSpace(result.Subproject.URI)
		if uri == "" {
			return "", errors.New("lookup: subproject resource missing uri")
		}
		return uri, nil
	}
	if result.Replica != nil {
		uri := strings.TrimSpace(result.Replica.URI)
		if uri == "" {
			return "", errors.New("lookup: replica resource missing uri")
		}
		return uri, nil
	}
	if result.Project != nil {
		uri := strings.TrimSpace(result.Project.URI)
		if uri == "" {
			return "", errors.New("lookup: project resource missing uri")
		}
		return uri, nil
	}
	return "", errors.New("lookup: empty result")
}

func printProjectInfo(w io.Writer, info api.ProjectInfo, output string) error {
	if isStructuredOutput(output) {
		return writeStructured(w, output, info)
	}
	fmt.Fprintf(w, "kind:\t%s\n", info.Kind)
	fmt.Fprintf(w, "uri:\t%s\n", dash(info.URI))
	fmt.Fprintf(w, "name:\t%s\n", info.Name)
	fmt.Fprintf(w, "domain:\t%s\n", dash(info.Domain))
	fmt.Fprintf(w, "remote:\t%s\n", dash(info.Remote))
	fmt.Fprintf(w, "defaultReplica:\t%s\n", dash(info.DefaultReplica))
	fmt.Fprintf(w, "tags:\t%s\n", dash(strings.Join(info.Tags, ",")))
	printWorkspaceKV(w, "workspace", info.Workspace)
	if info.MatchedPath != "" {
		fmt.Fprintf(w, "matchedPath:\t%s\n", info.MatchedPath)
	}
	return nil
}

func printReplicaInfo(w io.Writer, info api.ReplicaInfo, output string) error {
	if isStructuredOutput(output) {
		return writeStructured(w, output, info)
	}
	fmt.Fprintf(w, "kind:\t%s\n", info.Kind)
	fmt.Fprintf(w, "uri:\t%s\n", dash(info.URI))
	fmt.Fprintf(w, "name:\t%s\n", info.Name)
	fmt.Fprintf(w, "replica:\t%s\n", info.Replica)
	fmt.Fprintf(w, "domain:\t%s\n", dash(info.Domain))
	fmt.Fprintf(w, "remote:\t%s\n", dash(info.Remote))
	fmt.Fprintf(w, "tags:\t%s\n", dash(strings.Join(info.Tags, ",")))
	fmt.Fprintf(w, "path:\t%s\n", info.Path)
	fmt.Fprintf(w, "presence:\t%s\n", dash(string(info.Presence)))
	if info.Workspace != nil {
		printWorkspaceKV(w, "workspace", *info.Workspace)
	}
	if info.MatchedPath != "" {
		fmt.Fprintf(w, "matchedPath:\t%s\n", info.MatchedPath)
	}
	return nil
}

func printSubprojectInfo(w io.Writer, info api.SubprojectInfo, output string) error {
	if isStructuredOutput(output) {
		return writeStructured(w, output, info)
	}
	fmt.Fprintf(w, "kind:\t%s\n", info.Kind)
	fmt.Fprintf(w, "uri:\t%s\n", dash(info.URI))
	fmt.Fprintf(w, "name:\t%s\n", info.Name)
	fmt.Fprintf(w, "replica:\t%s\n", info.Replica)
	fmt.Fprintf(w, "subproject:\t%s\n", info.Subproject)
	fmt.Fprintf(w, "domain:\t%s\n", dash(info.Domain))
	fmt.Fprintf(w, "path:\t%s\n", info.Path)
	fmt.Fprintf(w, "presence:\t%s\n", dash(string(info.Presence)))
	if info.Workspace != nil {
		printWorkspaceKV(w, "workspace", *info.Workspace)
	}
	if info.MatchedPath != "" {
		fmt.Fprintf(w, "matchedPath:\t%s\n", info.MatchedPath)
	}
	return nil
}

func printSubprojectList(w io.Writer, items []api.SubprojectInfo, output string) error {
	if isStructuredOutput(output) {
		if items == nil {
			items = []api.SubprojectInfo{}
		}
		return writeStructured(w, output, items)
	}
	if len(items) == 0 {
		fmt.Fprintln(w, "No subprojects.")
		return nil
	}
	tw := tabwriter.NewWriter(w, 0, 4, 2, ' ', 0)
	fmt.Fprintf(tw, "URI\tPATH\tPRESENCE\n")
	for _, s := range items {
		fmt.Fprintf(tw, "%s\t%s\t%s\n", s.URI, s.Path, dash(string(s.Presence)))
	}
	return tw.Flush()
}

func newWorkspaceCmd(streams IO) *cobra.Command {
	root := &cobra.Command{
		Use:   "workspace",
		Short: "Project workspace operations (layout dirs; not git checkouts)",
		Long: withEnv(`Operate on project workspace directories (the folders that own replicas).

Subcommands create or inspect layout only. They do not create replica
checkouts — use yerk materialize for that.

  yerk workspace ensure <project-id>...   mkdir named project workspace dirs
  yerk workspace ensure --all             mkdir every catalog project workspace
  yerk workspace ensure --tag <name>      mkdir workspaces for projects with tag
  yerk workspace ensure --domain <name>   mkdir workspaces for projects in domain`, "workspace"),
		RunE: requireSubcommand,
	}
	root.AddCommand(newWorkspaceEnsureCmd(streams))
	return root
}

func newWorkspaceEnsureCmd(streams IO) *cobra.Command {
	var (
		all          bool
		tagFilter    string
		domainFilter string
		styleFlag    string
	)
	cmd := &cobra.Command{
		Use:   "ensure [project...]",
		Short: "Create project workspace directories (mkdir; no replica checkout)",
		Long: withEnv(`Materialize project workspace directories (mkdir -p only).

Creates the catalog project workspace path for each named project.
That is the directory that owns replicas (e.g. …/devel/yerk), not a replica
leaf (…/yerk/main).

On first successful ensure for a project, writes host project state (bound
workspace style) under $XDG_STATE_HOME/yerk (or YERK__STATE_DIR). Already
initialized projects are a state no-op.

Bulk (opt-in; mutually exclusive selectors):
  yerk workspace ensure --all
  yerk workspace ensure --tag <name>
  yerk workspace ensure --domain <name>

Bare ensure with no names and no --all/--tag/--domain is an error (bulk mkdir
is opt-in). --tag must be a declared catalog tag. Unknown tags error.
--domain matches catalog project.domain (not closed vocabulary). Empty match
is an error for ensure (empty mutate selection).

--workspace-style sets an explicit style for this invocation; if it contradicts
bound state, ensure errors (no silent rebind).

Never deletes. Does not create replica directories and does not run git.
Does not need git or --network.

See also: yerk path <project>, yerk materialize <project>.`, "workspace ensure"),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load()
			if err != nil {
				return err
			}
			cat, err := config.LoadCatalog()
			if err != nil {
				return err
			}
			projects, err := resolveBulkProjectSelection(cat, args, all, tagFilter, domainFilter, "workspace ensure")
			if err != nil {
				return err
			}
			res, err := project.NewResolver(cfg, gitcmd.New())
			if err != nil {
				return err
			}
			res.CLIStyle = styleFlag
			res.Warn = streams.Err
			for _, p := range projects {
				path, err := res.WorkspacePath(p)
				if err != nil {
					return fmt.Errorf("%s: %w", p.ID(), err)
				}
				if err := workspace.EnsureDir(path); err != nil {
					return err
				}
				if err := res.BindOnInit(p); err != nil {
					return fmt.Errorf("%s: bind state: %w", p.ID(), err)
				}
				fmt.Fprintf(streams.Out, "ensured %s -> %s\n", p.ID(), path)
			}
			return nil
		},
	}
	cmd.Flags().BoolVar(&all, "all", false, "Ensure every project workspace in the catalog")
	cmd.Flags().StringVar(&tagFilter, "tag", "", "Ensure every project with this declared catalog tag")
	cmd.Flags().StringVar(&domainFilter, "domain", "", "Ensure every project in this catalog domain")
	cmd.Flags().StringVar(&styleFlag, "workspace-style", "", "Explicit workspace style (errors if contradicts bound state)")
	return cmd
}

func newMaterializeCmd(streams IO) *cobra.Command {
	var (
		replicaFlag  string
		tagFilter    string
		domainFilter string
		all          bool
		network      bool
		styleFlag    string
	)
	cmd := &cobra.Command{
		Use:   "materialize [project [replica]]",
		Short: "Materialize replica(s) from project remote(s) via git clone",
		Long: withEnv(`Materialize replica checkouts from catalog project remotes (git clone under the hood).

Product command is materialize (no top-level clone alias). Session spin-out
(worktree vs clone method) is yerk replica create (ADR 016).

Single project (id forms: short unique name, domain/name, yerk://…):
  yerk materialize <project-id> [replica]
  yerk materialize <project-id> --replica <name>
  yerk materialize <project-id>/<replica>

Bulk (opt-in; mutually exclusive selectors):
  yerk materialize --all
  yerk materialize --tag <name>
  yerk materialize --domain <name>

Bulk materializes each selected project's default replica unless --replica is set
(same distinguisher applied to every selected project). Bare materialize with no
names and no --all/--tag/--domain is an error.

If the destination is already a usable git checkout (presence=present), materialize
skips git and reports that the replica is already present (still prints the
path). A path that exists but is not a usable checkout (invalid) remains an
error. Missing destinations are cloned as usual.

Ensures parent directories, refuses non-empty non-checkout destinations, then
runs git clone (optionally --branch). When replica is omitted per project,
resolves the remote default branch via git ls-remote --symref (then catalog
default_replica / "main").

--tag must be a declared catalog tag. Unknown tags error. --domain matches
catalog project.domain (not closed vocabulary). Empty match is an error for
materialize (empty mutate selection). --all with an empty catalog is an error.

Requires git on PATH.`, "materialize"),
		Args: cobra.MaximumNArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load()
			if err != nil {
				return err
			}
			cat, err := config.LoadCatalog()
			if err != nil {
				return err
			}
			projects, sharedReplica, err := resolveMaterializeSelection(cat, args, all, tagFilter, domainFilter, replicaFlag)
			if err != nil {
				return err
			}
			git := gitcmd.New()
			res, err := project.NewResolver(cfg, git)
			if err != nil {
				return err
			}
			res.CLIStyle = styleFlag
			res.Warn = streams.Err
			ctx := cmd.Context()
			var firstErr error
			okCount := 0
			for _, p := range projects {
				if err := materializeOne(ctx, streams, res, git, p, sharedReplica, network); err != nil {
					fmt.Fprintf(streams.Err, "error: %v\n", err)
					if firstErr == nil {
						firstErr = err
					}
					continue
				}
				okCount++
			}
			if firstErr != nil {
				if okCount > 0 {
					return fmt.Errorf("materialize: %d ok, with errors: %w", okCount, firstErr)
				}
				return firstErr
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&replicaFlag, "replica", "", "Replica distinguisher / branch (default: per-project remote HEAD)")
	cmd.Flags().StringVar(&tagFilter, "tag", "", "Materialize every project with this declared catalog tag")
	cmd.Flags().StringVar(&domainFilter, "domain", "", "Materialize every project in this catalog domain")
	cmd.Flags().BoolVar(&all, "all", false, "Materialize every project in the catalog")
	cmd.Flags().BoolVar(&network, "network", true, "Resolve default branch via git ls-remote when replica omitted")
	cmd.Flags().StringVar(&styleFlag, "workspace-style", "", "Explicit workspace style (errors if contradicts bound state)")
	return cmd
}

// cloneOne materializes one project's replica. If the path is already a
// usable checkout, it reports already-present and succeeds without git clone.
func materializeOne(ctx context.Context, streams IO, res project.Resolver, git gitcmd.Runner, p config.Project, sharedReplica string, network bool) error {
	label := p.ID()
	if strings.TrimSpace(p.Remote) == "" {
		return fmt.Errorf("project %q has empty remote", label)
	}
	replica := sharedReplica
	var err error
	if replica == "" {
		replica, err = res.DefaultReplicaName(ctx, p, network)
		if err != nil {
			return fmt.Errorf("%s: %w", label, err)
		}
	}
	path, err := res.ReplicaPath(p, replica)
	if err != nil {
		return fmt.Errorf("%s: %w", label, err)
	}

	switch presence.Classify(path) {
	case presence.Present:
		if err := res.BindOnInit(p); err != nil {
			return fmt.Errorf("%s: bind state: %w", label, err)
		}
		fmt.Fprintf(streams.Err, "already present %s replica %s -> %s\n", label, replica, path)
		fmt.Fprintln(streams.Out, path)
		return nil
	case presence.Invalid:
		return fmt.Errorf("%s: replica path exists but is not a usable git checkout: %s", label, path)
	}

	if err := workspace.EnsureParents(path); err != nil {
		return fmt.Errorf("%s: %w", label, err)
	}
	fmt.Fprintf(streams.Err, "materializing %s branch %s from %s -> %s\n", label, replica, p.Remote, path)
	if err := git.Clone(ctx, p.Remote, path, replica); err != nil {
		return fmt.Errorf("%s: %w", label, err)
	}
	if err := res.BindOnInit(p); err != nil {
		return fmt.Errorf("%s: bind state: %w", label, err)
	}
	fmt.Fprintln(streams.Out, path)
	return nil
}

// resolveMaterializeSelection picks projects and an optional shared replica name.
// Modes (XOR): single project + optional replica args, --all, --tag, or --domain.
// Mutate empty selection is an error.
func resolveMaterializeSelection(cat config.Catalog, args []string, all bool, tag, domain, replicaFlag string) ([]config.Project, string, error) {
	replicaFlag = strings.TrimSpace(replicaFlag)
	tag = strings.TrimSpace(tag)
	domain = strings.TrimSpace(domain)

	// Named args may include an optional replica distinguisher (max 2).
	if !all && tag == "" && domain == "" {
		if len(args) == 0 {
			return nil, "", errors.New("materialize: name a project, or pass --all, --tag, or --domain")
		}
		if len(args) > 2 {
			return nil, "", errors.New("materialize: too many arguments (use --all, --tag, or --domain for bulk)")
		}
		p, ref, err := resolveProjectArgs(cat, args)
		if err != nil {
			return nil, "", err
		}
		replica := replicaFlag
		if ref.IsReplica() {
			if replicaFlag != "" && replicaFlag != ref.Replica {
				return nil, "", errors.New("materialize: pass replica as argument or --replica, not both with different values")
			}
			replica = ref.Replica
		}
		return []config.Project{p}, replica, nil
	}

	projects, err := resolveBulkProjectSelection(cat, args, all, tag, domain, "materialize")
	if err != nil {
		return nil, "", err
	}
	return projects, replicaFlag, nil
}

// resolveProjectArgs expands CLI project args into a catalog row + id.Ref.
// Accepts one arg (id may include replica) or two args (project id + replica).
func resolveProjectArgs(cat config.Catalog, args []string) (config.Project, id.Ref, error) {
	if len(args) == 0 {
		return config.Project{}, id.Ref{}, errors.New("project identifier required")
	}
	if len(args) > 2 {
		return config.Project{}, id.Ref{}, errors.New("too many arguments")
	}
	p, ref, err := cat.Resolve(args[0])
	if err != nil {
		return config.Project{}, id.Ref{}, err
	}
	if len(args) == 2 {
		rep := strings.TrimSpace(args[1])
		if rep == "" {
			return config.Project{}, id.Ref{}, errors.New("empty replica distinguisher")
		}
		if ref.IsReplica() && ref.Replica != rep {
			return config.Project{}, id.Ref{}, fmt.Errorf("replica specified twice with different values (%q vs %q)", ref.Replica, rep)
		}
		if err := validateReplicaSegment(rep); err != nil {
			return config.Project{}, id.Ref{}, err
		}
		ref.Replica = rep
	}
	return p, ref, nil
}

func validateReplicaSegment(s string) error {
	r, err := id.Parse(s)
	if err != nil || r.Domain != "" || r.Replica != "" {
		return fmt.Errorf("invalid replica distinguisher %q", s)
	}
	return nil
}

func newStateCmd(streams IO) *cobra.Command {
	root := &cobra.Command{
		Use:   "state",
		Short: "Host project state (bindings under XDG state)",
		Long: withEnv(`Inspect or refresh tool-written project bindings (ADR 013).

State lives under $XDG_STATE_HOME/yerk/projects/<domain>/<name>/state.json
(or YERK__STATE_DIR). First ensure/materialize binds style once; ambient drift
warns but keeps the binding. Use state update to rebind from current ambient
configuration (or an explicit --workspace-style).

Subcommands: update.

See also: yerk config resolve <project-id>.`, "state"),
		RunE: requireSubcommand,
	}
	root.AddCommand(newStateUpdateCmd(streams))
	return root
}

func newStateUpdateCmd(streams IO) *cobra.Command {
	var (
		all       bool
		styleFlag string
	)
	cmd := &cobra.Command{
		Use:   "update [project...]",
		Short: "Rebind host project state from current ambient placement",
		Long: withEnv(`Write or overwrite bound workspace style for named projects.

Computes ambient placement (built-in → host config → dir-local → catalog →
env → host project row), optionally with --workspace-style, and writes
state.json. Unlike first-time bind on ensure/materialize, this always
refreshes an existing binding.

  yerk state update personal/yerk
  yerk state update --all
  yerk state update yerk --workspace-style project-dir

Does not create workspace directories or replicas. Project ids only (no replica
segment). Names and --all are mutually exclusive; bare update with neither is
an error.

Prefer this over hand-editing state when ambient config changed and you want
the binding to match. "lock" is avoided as a verb (overloaded with VCS/package
locks); update names the refresh explicitly.`, "state update"),
		RunE: func(cmd *cobra.Command, args []string) error {
			if all && len(args) > 0 {
				return errors.New("state update: pass project names or --all, not both")
			}
			if !all && len(args) == 0 {
				return errors.New("state update: name one or more projects, or pass --all")
			}
			cfg, err := config.Load()
			if err != nil {
				return err
			}
			cat, err := config.LoadCatalog()
			if err != nil {
				return err
			}
			projects, err := selectProjects(cat, args, all)
			if err != nil {
				return err
			}
			res, err := project.NewResolver(cfg, gitcmd.New())
			if err != nil {
				return err
			}
			res.CLIStyle = styleFlag
			res.Warn = streams.Err
			for _, p := range projects {
				ur, err := res.UpdateState(p)
				if err != nil {
					return fmt.Errorf("%s: %w", p.ID(), err)
				}
				path, _ := state.ProjectFile(p.Domain, p.Name)
				switch {
				case ur.Created:
					fmt.Fprintf(streams.Out, "created %s workspaceStyle=%s -> %s\n", ur.Project, ur.Style, path)
				case ur.Changed:
					fmt.Fprintf(streams.Out, "updated %s workspaceStyle=%s (was %s) -> %s\n", ur.Project, ur.Style, dash(ur.Previous), path)
				default:
					fmt.Fprintf(streams.Out, "unchanged %s workspaceStyle=%s -> %s\n", ur.Project, ur.Style, path)
				}
			}
			return nil
		},
	}
	cmd.Flags().BoolVar(&all, "all", false, "Update every project in the catalog")
	cmd.Flags().StringVar(&styleFlag, "workspace-style", "", "Explicit style to bind (skips ambient for this key)")
	return cmd
}

func newConfigCmd(streams IO) *cobra.Command {
	root := &cobra.Command{
		Use:   "config",
		Short: "Show tool config path, summary, and placement resolve",
		Long: withEnv(`Inspect tool/host configuration (config.toml), not the project catalog.

Subcommands: path, show, resolve.

  yerk config path                 → config.toml path
  yerk config show                 → host-global summary
  yerk config resolve <project-id> → placement contribution stack for a target

Portable sample documents live in the repository under examples/ (not a CLI
subcommand).`, "config"),
		RunE: requireSubcommand,
	}
	root.AddCommand(&cobra.Command{
		Use:   "path",
		Short: "Print the resolved tool config file path",
		Long:  withEnv("Print the absolute path yerk will use for config.toml.", "config path"),
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			path, err := config.FilePath()
			if err != nil {
				return err
			}
			_, err = fmt.Fprintln(streams.Out, path)
			return err
		},
	})
	root.AddCommand(newConfigShowCmd(streams))
	root.AddCommand(newConfigResolveCmd(streams))
	return root
}

func newConfigShowCmd(streams IO) *cobra.Command {
	var output string
	cmd := &cobra.Command{
		Use:   "show",
		Short: "Load and summarize the active tool config",
		Long: withEnv(`Load config.toml (and env overlays) and print a short summary.

Default output is human key/value text. Pass --output json|yaml for a single
api resource (ToolConfig, apiVersion yerk/v1alpha1); --output table keeps human layout.

Host-global only. Per-project placement stack: yerk config resolve <project-id>.`, "config show"),
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if err := validateOutputFlag(output); err != nil {
				return err
			}
			cfg, err := config.Load()
			if err != nil {
				return err
			}
			if isStructuredOutput(output) {
				path, _ := config.FilePath()
				stateDir, _ := stateDirOrNote()
				return writeStructured(streams.Out, output, api.ToolConfigFromConfig(cfg, path, stateDir))
			}
			return printConfigShow(streams.Out, cfg)
		},
	}
	cmd.Flags().StringVar(&output, "output", "", "Output format: json|yaml|table (default: human text)")
	return cmd
}

func printConfigShow(w io.Writer, cfg config.Config) error {
	path, _ := config.FilePath()
	fmt.Fprintf(w, "file: %s\n", path)
	fmt.Fprintf(w, "workspace.style: %s\n", cfg.Workspace.Style)
	if len(cfg.Domains) == 0 {
		fmt.Fprintln(w, "domains: (none)")
	} else {
		fmt.Fprintln(w, "domains:")
		names := make([]string, 0, len(cfg.Domains))
		for d := range cfg.Domains {
			names = append(names, d)
		}
		sort.Strings(names)
		for _, d := range names {
			raw := cfg.Domains[d]
			abs, err := config.ExpandUser(strings.TrimSpace(raw))
			if err != nil {
				fmt.Fprintf(w, "  %s: %s (expand error: %v)\n", d, raw, err)
				continue
			}
			if abs != raw {
				fmt.Fprintf(w, "  %s: %s → %s\n", d, raw, abs)
			} else {
				fmt.Fprintf(w, "  %s: %s\n", d, raw)
			}
		}
	}
	if len(cfg.Projects) == 0 {
		fmt.Fprintln(w, "projects: (none)")
	} else {
		fmt.Fprintln(w, "projects:")
		// stable order by bare id
		type row struct{ id, path, style string }
		rows := make([]row, 0, len(cfg.Projects))
		for _, hp := range cfg.Projects {
			rows = append(rows, row{id: hp.ID(), path: hp.Path, style: hp.WorkspaceStyle})
		}
		sort.Slice(rows, func(i, j int) bool { return rows[i].id < rows[j].id })
		for _, r := range rows {
			extra := ""
			if s := strings.TrimSpace(r.style); s != "" {
				extra = " style=" + s
			}
			raw := strings.TrimSpace(r.path)
			if raw == "" {
				fmt.Fprintf(w, "  %s: (default <domain-root>/<name>)%s\n", r.id, extra)
				continue
			}
			abs, err := config.ExpandUser(raw)
			if err != nil {
				fmt.Fprintf(w, "  %s: %s (expand error: %v)%s\n", r.id, r.path, err, extra)
				continue
			}
			if abs != raw {
				fmt.Fprintf(w, "  %s: %s → %s%s\n", r.id, r.path, abs, extra)
			} else {
				fmt.Fprintf(w, "  %s: %s%s\n", r.id, r.path, extra)
			}
		}
	}
	fmt.Fprintln(w, "placement: [domains] default <root>/<name> or [[projects]] path (ADR 014); style from placement layers (ADR 013)")
	stateDir, err := stateDirOrNote()
	if err != nil {
		fmt.Fprintf(w, "state.dir: (%v)\n", err)
	} else {
		fmt.Fprintf(w, "state.dir: %s\n", stateDir)
	}
	return nil
}

func newContextCmd(streams IO) *cobra.Command {
	root := &cobra.Command{
		Use:   "context",
		Short: "Agent-oriented context dumps (tool or directory)",
		Long: withEnv(`Dump structured context for agents and tools (ADR 017).

  yerk context                 → tool vocabulary, commands, XDG paths
  yerk context dir [path]      → where is this path? (cwd default)

Human text by default; --output json|yaml for a single api resource
(ToolContext or DirContext, apiVersion yerk/v1alpha1); --output table keeps human text.

Composes get/lookup + config resolve + short status — does not scrape markdown.
JSON keys are best-effort stable under yerk/v1alpha1 (avoid casual renames).

See docs/how-to/agent-context.md.`, "context"),
		RunE: func(cmd *cobra.Command, args []string) error {
			// Bare `yerk context` is the tool dump (same as historical plan).
			output, _ := cmd.Flags().GetString("output")
			if err := validateOutputFlag(output); err != nil {
				return err
			}
			tc, err := project.ToolContext()
			if err != nil {
				return err
			}
			return printToolContext(streams.Out, tc, output)
		},
	}
	root.Flags().String("output", "", "Output format: json|yaml|table (default: human text)")
	root.AddCommand(newContextDirCmd(streams))
	return root
}

func newContextDirCmd(streams IO) *cobra.Command {
	var (
		output  string
		withGit bool
	)
	cmd := &cobra.Command{
		Use:   "dir [path]",
		Short: "Directory context: project/replica under path (cwd default)",
		Long: withEnv(`Map a filesystem path to yerk project/replica context (ADR 017).

  yerk context dir
  yerk context dir .
  yerk context dir /path/to/checkout
  yerk context dir --output json

Uses lookup (prefer replica), project info, compact placement, and a short
project status overall (presence-oriented by default). Pass --git to include
change probes in the overall rollup.

Unknown path (not under any catalog workspace) → error.`, "context dir"),
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := validateOutputFlag(output); err != nil {
				return err
			}
			_, cat, res, err := loadResolver(streams)
			if err != nil {
				return err
			}
			path := ""
			if len(args) == 1 {
				path = args[0]
			}
			dc, err := res.DirContext(cmd.Context(), cat.Projects, path, project.DirContextOptions{
				Git:     withGit,
				Network: withGit,
			})
			if err != nil {
				return err
			}
			return printDirContext(streams.Out, dc, output)
		},
	}
	cmd.Flags().StringVar(&output, "output", "", "Output format: json|yaml|table (default: human text)")
	cmd.Flags().BoolVar(&withGit, "git", false, "Include git change probes in status overall")
	return cmd
}

func printToolContext(w io.Writer, tc api.ToolContext, output string) error {
	if isStructuredOutput(output) {
		return writeStructured(w, output, tc)
	}
	fmt.Fprintf(w, "kind:\t%s\n", tc.Kind)
	fmt.Fprintf(w, "apiVersion:\t%s\n", tc.APIVersion)
	fmt.Fprintf(w, "version:\t%s\n", dash(tc.Version))
	fmt.Fprintln(w, "paths:")
	fmt.Fprintf(w, "  configDir:\t%s\n", dash(tc.Paths.ConfigDir))
	fmt.Fprintf(w, "  configFile:\t%s\n", dash(tc.Paths.ConfigFile))
	fmt.Fprintf(w, "  catalogFile:\t%s\n", dash(tc.Paths.CatalogFile))
	fmt.Fprintf(w, "  stateDir:\t%s\n", dash(tc.Paths.StateDir))
	fmt.Fprintln(w, "vocabulary:")
	for _, t := range tc.Vocabulary {
		fmt.Fprintf(w, "  %s:\t%s\n", t.Term, t.Def)
	}
	fmt.Fprintln(w, "commands:")
	for _, c := range tc.Commands {
		fmt.Fprintf(w, "  %s:\t%s\n", c.Name, c.Role)
	}
	if len(tc.EnvPrimary) > 0 {
		fmt.Fprintf(w, "envPrimary:\t%s\n", strings.Join(tc.EnvPrimary, ", "))
	}
	if len(tc.HowTo) > 0 {
		fmt.Fprintln(w, "howTo:")
		for _, h := range tc.HowTo {
			fmt.Fprintf(w, "  - %s\n", h)
		}
	}
	if len(tc.Notes) > 0 {
		fmt.Fprintln(w, "notes:")
		for _, n := range tc.Notes {
			fmt.Fprintf(w, "  - %s\n", n)
		}
	}
	return nil
}

func printDirContext(w io.Writer, dc api.DirContext, output string) error {
	if isStructuredOutput(output) {
		return writeStructured(w, output, dc)
	}
	fmt.Fprintf(w, "kind:\t%s\n", dc.Kind)
	fmt.Fprintf(w, "apiVersion:\t%s\n", dc.APIVersion)
	fmt.Fprintf(w, "path:\t%s\n", dc.Path)
	fmt.Fprintf(w, "matched:\t%s\n", dash(dc.Matched))
	if dc.Project != nil {
		fmt.Fprintf(w, "project.uri:\t%s\n", dash(dc.Project.URI))
		fmt.Fprintf(w, "project.name:\t%s\n", dc.Project.Name)
		fmt.Fprintf(w, "project.domain:\t%s\n", dash(dc.Project.Domain))
		printWorkspaceKV(w, "project.workspace", dc.Project.Workspace)
	}
	if dc.Replica != nil {
		fmt.Fprintf(w, "replica.uri:\t%s\n", dash(dc.Replica.URI))
		fmt.Fprintf(w, "replica.name:\t%s\n", dc.Replica.Name)
		fmt.Fprintf(w, "replica.replica:\t%s\n", dc.Replica.Replica)
		fmt.Fprintf(w, "replica.path:\t%s\n", dash(dc.Replica.Path))
		fmt.Fprintf(w, "replica.presence:\t%s\n", dash(string(dc.Replica.Presence)))
	}
	if len(dc.LiveReplicas) > 0 {
		fmt.Fprintf(w, "liveReplicas:\t%s\n", strings.Join(dc.LiveReplicas, ", "))
	}
	if len(dc.Notes) > 0 {
		fmt.Fprintln(w, "notes:")
		for _, n := range dc.Notes {
			fmt.Fprintf(w, "  - %s\n", n)
		}
	}
	return nil
}

func newConfigResolveCmd(streams IO) *cobra.Command {
	var output string
	cmd := &cobra.Command{
		Use:   "resolve <project-id>",
		Short: "Explain placement layers for a project (why is my style X?)",
		Long: withEnv(`Show the ordered placement contribution stack for one catalog project.

  yerk config resolve personal/yerk
  yerk config resolve yerk --output json

v1 dumps placement-related keys (workspace style): ordered file list + each
layer (built-in → host config → dir-local → catalog → env → host project row →
bound state → CLI) and the effective snapshot.

Target is a project id (short / bare / yerk://). Replica segments are rejected
(placement is project-scoped). Host-global summary remains yerk config show.

See ADR 013 (layers) and docs/how-to/explain-placement.md.`, "config resolve"),
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := validateOutputFlag(output); err != nil {
				return err
			}
			_, cat, res, err := loadResolver(streams)
			if err != nil {
				return err
			}
			p, ref, err := resolveProjectArgs(cat, args)
			if err != nil {
				return err
			}
			if ref.IsReplica() {
				return fmt.Errorf("config resolve: %q includes a replica; placement is project-scoped (omit replica segment)", args[0])
			}
			report, err := res.ConfigResolve(p)
			if err != nil {
				return err
			}
			return printConfigResolve(streams.Out, report, output)
		},
	}
	cmd.Flags().StringVar(&output, "output", "", "Output format: json|yaml|table (default: human text)")
	return cmd
}

func printConfigResolve(w io.Writer, rep api.ConfigResolve, output string) error {
	if isStructuredOutput(output) {
		return writeStructured(w, output, rep)
	}
	fmt.Fprintf(w, "kind:\t%s\n", rep.Kind)
	fmt.Fprintf(w, "uri:\t%s\n", dash(rep.URI))
	fmt.Fprintf(w, "target:\t%s\n", dash(rep.Target))
	fmt.Fprintf(w, "anchor:\t%s\n", dash(rep.Anchor))
	printWorkspaceKV(w, "workspace", rep.Workspace)
	fmt.Fprintln(w, "files:")
	if len(rep.Files) == 0 {
		fmt.Fprintln(w, "  (none)")
	} else {
		for _, f := range rep.Files {
			fmt.Fprintf(w, "  %s\n", f)
		}
	}
	fmt.Fprintln(w, "contributions:")
	for _, c := range rep.Contributions {
		mark := "-"
		if c.Applies {
			mark = c.Value
		}
		extra := ""
		if c.Note != "" {
			extra = " (" + c.Note + ")"
		}
		path := ""
		if c.Path != "" {
			path = " " + c.Path
		}
		fmt.Fprintf(w, "  %d. %s%s  workspaceStyle=%s%s\n", c.Order, c.Layer, path, mark, extra)
	}
	return nil
}

func newCatalogCmd(streams IO) *cobra.Command {
	root := &cobra.Command{
		Use:   "catalog",
		Short: "Show catalog path and table of projects",
		Long: withEnv(`Inspect the project catalog (catalog.toml), not tool config.

Subcommands: path, show.

Portable sample documents live in the repository under examples/ (not a CLI
subcommand).`, "catalog"),
		RunE: requireSubcommand,
	}
	root.AddCommand(&cobra.Command{
		Use:   "path",
		Short: "Print the resolved catalog file path",
		Long:  withEnv("Print the absolute path yerk will use for catalog.toml.", "catalog path"),
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			path, err := config.CatalogPath()
			if err != nil {
				return err
			}
			_, err = fmt.Fprintln(streams.Out, path)
			return err
		},
	})
	root.AddCommand(newCatalogShowCmd(streams))
	return root
}

func newCatalogShowCmd(streams IO) *cobra.Command {
	var output string
	cmd := &cobra.Command{
		Use:   "show",
		Short: "Print catalog projects as a table",
		Long: withEnv(`Load catalog.toml and print registered projects as a table.

Prints the declared tag vocabulary, then columns:
NAME, DOMAIN, DEFAULT_REPLICA, TAGS, REMOTE.
Workspace paths are host-local (config.toml [domains] and/or [[projects]]; ADR 014).
Project tags must be members of the top-level catalog tags list (ADR 010).

Default output is a human table. Pass --output json|yaml for a single api
resource (Catalog, apiVersion yerk/v1alpha1); --output table keeps the human layout.`, "catalog show"),
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if err := validateOutputFlag(output); err != nil {
				return err
			}
			cat, err := config.LoadCatalog()
			if err != nil {
				return err
			}
			if isStructuredOutput(output) {
				return writeStructured(streams.Out, output, api.CatalogFromConfig(cat))
			}
			return printCatalogShow(streams.Out, cat)
		},
	}
	cmd.Flags().StringVar(&output, "output", "", "Output format: json|yaml|table (default: human table)")
	return cmd
}

func printCatalogShow(w io.Writer, cat config.Catalog) error {
	path, _ := config.CatalogPath()
	fmt.Fprintf(w, "file: %s\n", path)
	if len(cat.Tags) == 0 {
		fmt.Fprintln(w, "tags: (none declared)")
	} else {
		fmt.Fprintf(w, "tags: %s\n", strings.Join(cat.Tags, ", "))
	}
	if len(cat.Projects) == 0 {
		fmt.Fprintln(w, "projects: 0")
		return nil
	}
	fmt.Fprintf(w, "projects: %d\n", len(cat.Projects))
	tw := tabwriter.NewWriter(w, 0, 4, 2, ' ', 0)
	fmt.Fprintf(tw, "NAME\tDOMAIN\tDEFAULT_REPLICA\tTAGS\tREMOTE\n")
	for _, p := range cat.Projects {
		fmt.Fprintf(tw, "%s\t%s\t%s\t%s\t%s\n",
			p.Name,
			dash(p.Domain),
			dash(p.DefaultReplica),
			dash(strings.Join(p.Tags, ",")),
			dash(p.Remote),
		)
	}
	return tw.Flush()
}

func stateDirOrNote() (string, error) {
	return state.Dir()
}

// requireSubcommand prints the command's help when invoked with no args
// (e.g. `yerk config`), and errors on unknown trailing args.
func requireSubcommand(cmd *cobra.Command, args []string) error {
	if len(args) > 0 {
		return fmt.Errorf("unknown command %q for %q", args[0], cmd.CommandPath())
	}
	return cmd.Help()
}

// resolveBulkProjectSelection picks projects for mutate bulk ops.
// Modes (XOR): project name args, --all, --tag, or --domain. Empty selection is an error.
// verb is used in error messages (e.g. "workspace ensure", "materialize").
func resolveBulkProjectSelection(cat config.Catalog, args []string, all bool, tag, domain, verb string) ([]config.Project, error) {
	tag = strings.TrimSpace(tag)
	domain = strings.TrimSpace(domain)
	nSel := 0
	if all {
		nSel++
	}
	if tag != "" {
		nSel++
	}
	if domain != "" {
		nSel++
	}
	if len(args) > 0 {
		nSel++
	}
	if nSel > 1 {
		return nil, fmt.Errorf("%s: pass project args, --all, --tag, or --domain, not a combination", verb)
	}
	if nSel == 0 {
		return nil, fmt.Errorf("%s: name one or more projects, or pass --all, --tag, or --domain", verb)
	}
	if all {
		return selectProjects(cat, nil, true)
	}
	if tag != "" {
		projects, err := cat.SelectByTag(tag)
		if err != nil {
			return nil, err
		}
		if len(projects) == 0 {
			return nil, fmt.Errorf("%s: no projects matched tag %q", verb, tag)
		}
		return projects, nil
	}
	if domain != "" {
		projects, err := cat.SelectByDomain(domain)
		if err != nil {
			return nil, err
		}
		if len(projects) == 0 {
			return nil, fmt.Errorf("%s: no projects matched domain %q", verb, domain)
		}
		return projects, nil
	}
	return selectProjects(cat, args, false)
}

// selectProjects returns catalog rows for the given identifiers, or the full
// catalog when all is true. Caller must already enforce names XOR all.
// Each name is expanded via Catalog.Resolve (short / bare / URI).
func selectProjects(cat config.Catalog, names []string, all bool) ([]config.Project, error) {
	if all {
		if len(cat.Projects) == 0 {
			return nil, errors.New("catalog is empty")
		}
		out := make([]config.Project, len(cat.Projects))
		copy(out, cat.Projects)
		return out, nil
	}
	if len(names) == 0 {
		return nil, errors.New("no projects selected")
	}
	var out []config.Project
	seen := make(map[string]struct{}, len(names))
	for _, name := range names {
		p, ref, err := cat.Resolve(name)
		if err != nil {
			return nil, err
		}
		if ref.IsReplica() {
			return nil, fmt.Errorf("%q: workspace selection is project-scoped (omit replica segment)", name)
		}
		pid := p.ID()
		if _, dup := seen[pid]; dup {
			continue
		}
		seen[pid] = struct{}{}
		out = append(out, p)
	}
	return out, nil
}

// printProjectStatusListOutput prints multi-project status (table or structured list).
func printProjectStatusListOutput(w io.Writer, rows []api.ProjectStatus, withGit bool, output string) error {
	if isStructuredOutput(output) {
		return writeStructured(w, output, rows)
	}
	return printProjectStatusTable(w, rows, withGit)
}

// printProjectStatusDetailOutput prints one project detail or structured ProjectStatus.
func printProjectStatusDetailOutput(w io.Writer, row api.ProjectStatus, withGit bool, output string) error {
	if isStructuredOutput(output) {
		return writeStructured(w, output, row)
	}
	return printProjectStatusDetail(w, row, withGit)
}

// printReplicaStatusOutput prints replica status rows (table or structured).
func printReplicaStatusOutput(w io.Writer, rows []api.ReplicaStatus, withGit bool, output string) error {
	if isStructuredOutput(output) {
		if len(rows) == 1 {
			return writeStructured(w, output, rows[0])
		}
		return writeStructured(w, output, rows)
	}
	return printReplicaStatusTable(w, rows, withGit)
}

// printProjectStatusTable writes the multi-project status table.
// PATH is the project workspace; PRESENCE/CHANGE are printer rollups.
func printProjectStatusTable(w io.Writer, rows []api.ProjectStatus, withGit bool) error {
	tw := tabwriter.NewWriter(w, 0, 4, 2, ' ', 0)
	if withGit {
		fmt.Fprintf(tw, "NAME\tDOMAIN\tPRESENCE\tCHANGE\tREPLICAS\tPATH\n")
		for _, row := range rows {
			pres, change, n := projectOverallCols(row, withGit)
			fmt.Fprintf(tw, "%s\t%s\t%s\t%s\t%d\t%s\n",
				row.Name, dash(row.Domain), pres, change, n, row.Workspace.Path)
		}
	} else {
		fmt.Fprintf(tw, "NAME\tDOMAIN\tPRESENCE\tREPLICAS\tPATH\n")
		for _, row := range rows {
			pres, _, n := projectOverallCols(row, withGit)
			fmt.Fprintf(tw, "%s\t%s\t%s\t%d\t%s\n",
				row.Name, dash(row.Domain), pres, n, row.Workspace.Path)
		}
	}
	return tw.Flush()
}

// printProjectStatusDetail writes one project summary plus its replica table.
func printProjectStatusDetail(w io.Writer, row api.ProjectStatus, withGit bool) error {
	pres, change, n := projectOverallCols(row, withGit)
	fmt.Fprintf(w, "project:\t%s\n", row.Name)
	if row.Domain != "" {
		fmt.Fprintf(w, "domain:\t%s\n", row.Domain)
	}
	fmt.Fprintf(w, "workspace:\t%s\n", row.Workspace.Path)
	fmt.Fprintf(w, "workspacePresence:\t%s\n", dash(string(row.Workspace.Presence)))
	fmt.Fprintf(w, "overallPresence:\t%s\n", pres)
	if withGit {
		fmt.Fprintf(w, "overallChange:\t%s\n", change)
	}
	fmt.Fprintf(w, "replicas:\t%d\n", n)
	fmt.Fprintf(w, "defaultReplica:\t%s\n", dash(row.DefaultReplica))
	fmt.Fprintln(w)
	if len(row.Replicas) == 0 {
		fmt.Fprintln(w, "(no replicas collected)")
		return nil
	}
	return printObservedReplicaTable(w, row.Replicas, withGit)
}

func projectOverallCols(row api.ProjectStatus, withGit bool) (presence, change string, replicaCount int) {
	replicas := row.Replicas
	replicaCount = len(replicas)
	if replicaCount == 0 {
		return "none", "-", 0
	}

	var present, missing, invalid int
	for _, r := range replicas {
		switch r.Presence {
		case api.PresencePresent:
			present++
		case api.PresenceInvalid:
			invalid++
		default:
			missing++
		}
	}
	switch {
	case invalid > 0:
		presence = "invalid"
	case present == replicaCount:
		presence = "all-present"
	case present == 0:
		presence = "missing"
	default:
		presence = "partial"
	}

	if !withGit || present == 0 {
		return presence, "-", replicaCount
	}

	tokenSet := make(map[string]struct{})
	var order []string
	addTok := func(t string) {
		t = strings.TrimSpace(t)
		if t == "" || t == "-" {
			return
		}
		if _, ok := tokenSet[t]; ok {
			return
		}
		tokenSet[t] = struct{}{}
		order = append(order, t)
	}
	allClean := true
	for _, r := range replicas {
		if r.Presence != api.PresencePresent {
			continue
		}
		ch := formatChange(r.Change)
		if ch == "" || ch == "-" {
			allClean = false
			continue
		}
		parts := strings.Fields(ch)
		hasClean := false
		hasProblem := false
		for _, p := range parts {
			if p == "clean" {
				hasClean = true
				continue
			}
			hasProblem = true
			addTok(p)
		}
		if hasProblem || !hasClean {
			allClean = false
		}
	}
	if len(order) == 0 {
		if allClean {
			return presence, "clean", replicaCount
		}
		return presence, "-", replicaCount
	}
	return presence, strings.Join(order, " "), replicaCount
}

// printReplicaStatusTable writes a replica-scoped status table.
func printReplicaStatusTable(w io.Writer, rows []api.ReplicaStatus, withGit bool) error {
	obs := make([]api.ObservedReplica, len(rows))
	for i, row := range rows {
		obs[i] = row.ObservedReplica
	}
	return printObservedReplicaTable(w, obs, withGit)
}

func printObservedReplicaTable(w io.Writer, rows []api.ObservedReplica, withGit bool) error {
	tw := tabwriter.NewWriter(w, 0, 4, 2, ' ', 0)
	if withGit {
		fmt.Fprintf(tw, "PROJECT\tREPLICA\tDOMAIN\tPRESENCE\tCHANGE\tBRANCH\tPATH\n")
		for _, row := range rows {
			fmt.Fprintf(tw, "%s\t%s\t%s\t%s\t%s\t%s\t%s\n",
				row.Name, row.Replica, dash(row.Domain), row.Presence,
				formatChange(row.Change), formatHead(row.Head), row.Path)
		}
	} else {
		fmt.Fprintf(tw, "PROJECT\tREPLICA\tDOMAIN\tPRESENCE\tPATH\n")
		for _, row := range rows {
			fmt.Fprintf(tw, "%s\t%s\t%s\t%s\t%s\n",
				row.Name, row.Replica, dash(row.Domain), row.Presence, row.Path)
		}
	}
	return tw.Flush()
}

func printWorkspaceKV(w io.Writer, prefix string, ws api.Workspace) {
	fmt.Fprintf(w, "%s.path:\t%s\n", prefix, dash(ws.Path))
	if ws.Presence != "" {
		fmt.Fprintf(w, "%s.presence:\t%s\n", prefix, ws.Presence)
	}
	if ws.Placement != nil {
		fmt.Fprintf(w, "%s.placement.style:\t%s\n", prefix, dash(ws.Placement.Style))
		fmt.Fprintf(w, "%s.placement.bound:\t%t\n", prefix, ws.Placement.Bound)
		if len(ws.Placement.Warnings) > 0 {
			fmt.Fprintf(w, "%s.placement.warnings:\t%s\n", prefix, strings.Join(ws.Placement.Warnings, "; "))
		}
	}
}

func formatChange(ch *api.Change) string {
	if ch == nil {
		return "-"
	}
	if ch.Error != "" && !ch.Dirty && !ch.Untracked {
		return "error"
	}
	var parts []string
	if ch.Dirty {
		parts = append(parts, "dirty")
	}
	if ch.Untracked {
		parts = append(parts, "untracked")
	}
	if !ch.Dirty && !ch.Untracked && ch.Error == "" {
		parts = append(parts, "clean")
	}
	if ch.NoUpstream {
		parts = append(parts, "no-upstream")
	} else if ch.SyncUnknown {
		parts = append(parts, "sync-unknown")
	} else {
		if ch.Ahead != nil && *ch.Ahead > 0 {
			parts = append(parts, fmt.Sprintf("ahead:%d", *ch.Ahead))
		}
		if ch.Behind != nil && *ch.Behind > 0 {
			parts = append(parts, fmt.Sprintf("behind:%d", *ch.Behind))
		}
	}
	if ch.Error != "" {
		parts = append(parts, "error")
	}
	if len(parts) == 0 {
		return "-"
	}
	return strings.Join(parts, " ")
}

func formatHead(h *api.Head) string {
	if h == nil {
		return "-"
	}
	if h.Branch != "" {
		return h.Branch
	}
	if h.Channel != "" {
		return h.Channel
	}
	return "-"
}

func dash(s string) string {
	if s == "" {
		return "-"
	}
	return s
}
