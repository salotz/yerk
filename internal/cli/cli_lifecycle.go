package cli

import (
	"errors"
	"fmt"

	"github.com/salotz/yerk/internal/config"
	"github.com/salotz/yerk/internal/project"
	"github.com/spf13/cobra"
)

func newMaterializeAliasCmd() *cobra.Command {
	return &cobra.Command{
		Use:    "materialize",
		Short:  "Moved to yerk replica create",
		Hidden: true,
		Args:   cobra.ArbitraryArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return errors.New("yerk materialize moved; use yerk replica create")
		},
	}
}

func newProjectReadyCmd(streams IO) *cobra.Command {
	var force bool
	cmd := &cobra.Command{
		Use:   "ready <project-id>",
		Short: "Ensure, prepare, create default replica, prepare replica",
		Long: withEnv(`Fully set up a cataloged project on this host (story 1).

Walks: project ensure → project prepare → replica create (default)
→ replica prepare. Idempotent. Stops on invalid paths.

Prints the default replica path on stdout.`, "project ready"),
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			_, cat, res, err := loadResolver(streams)
			if err != nil {
				return err
			}
			p, ref, err := resolveProjectArgs(cat, args)
			if err != nil {
				return err
			}
			if ref.IsReplica() {
				return errors.New("project ready: pass a project id (no replica segment); use yerk replica ready for a named replica")
			}
			path, err := res.ReadyProject(cmd.Context(), p, force)
			if err != nil {
				return err
			}
			fmt.Fprintf(streams.Err, "ready %s -> %s\n", p.ID(), path)
			fmt.Fprintln(streams.Out, path)
			return nil
		},
	}
	cmd.Flags().BoolVar(&force, "force", false, "Overwrite differing untracked host-local dest files")
	return cmd
}

func newReplicaReadyCmd(streams IO) *cobra.Command {
	var force bool
	cmd := &cobra.Command{
		Use:   "ready <project-id> [replica]",
		Short: "Create (if needed) and prepare a replica",
		Long: withEnv(`Fully set up a new replica on an existing project (story 2).

Walks replica create (idempotent; worktree auto-bootstraps the default replica)
then replica prepare. Replica distinguisher required.

Prints the replica path on stdout.`, "replica ready"),
		Args: cobra.RangeArgs(1, 2),
		RunE: func(cmd *cobra.Command, args []string) error {
			_, cat, res, err := loadResolver(streams)
			if err != nil {
				return err
			}
			p, replica, err := requireReplica(cat, args)
			if err != nil {
				return err
			}
			path, err := res.ReadyReplica(cmd.Context(), p, replica, force)
			if err != nil {
				return err
			}
			fmt.Fprintf(streams.Err, "ready %s replica %s -> %s\n", p.ID(), replica, path)
			fmt.Fprintln(streams.Out, path)
			return nil
		},
	}
	cmd.Flags().BoolVar(&force, "force", false, "Overwrite differing untracked host-local dest files")
	return cmd
}

func newProjectPrepareCmd(streams IO) *cobra.Command {
	var force bool
	cmd := &cobra.Command{
		Use:   "prepare <project-id>",
		Short: "Install workspace host-locals",
		Long: withEnv(`Prepare the project workspace from the locals library (ADR 027).

Does not mkdir; run project ensure first. Missing library is success.`, "project prepare"),
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			_, cat, res, err := loadResolver(streams)
			if err != nil {
				return err
			}
			p, ref, err := resolveProjectArgs(cat, args)
			if err != nil {
				return err
			}
			if ref.IsReplica() {
				return errors.New("project prepare: pass a project id (no replica segment)")
			}
			if err := res.PrepareWorkspace(cmd.Context(), p, force); err != nil {
				return err
			}
			path, err := res.WorkspacePath(p)
			if err != nil {
				return err
			}
			fmt.Fprintf(streams.Out, "prepared project %s -> %s\n", p.ID(), path)
			return nil
		},
	}
	cmd.Flags().BoolVar(&force, "force", false, "Overwrite differing untracked dest files")
	return cmd
}

func newProjectUnprepareCmd(streams IO) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "unprepare <project-id>",
		Short: "Remove workspace host-locals",
		Long:  withEnv(`Roll back project prepare (remove library dest files).`, "project unprepare"),
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			_, cat, res, err := loadResolver(streams)
			if err != nil {
				return err
			}
			p, ref, err := resolveProjectArgs(cat, args)
			if err != nil {
				return err
			}
			if ref.IsReplica() {
				return errors.New("project unprepare: pass a project id (no replica segment)")
			}
			if err := res.UnprepareWorkspace(cmd.Context(), p); err != nil {
				return err
			}
			fmt.Fprintf(streams.Out, "unprepared project %s\n", p.ID())
			return nil
		},
	}
	return cmd
}

func newProjectDestroyCmd(streams IO) *cobra.Command {
	var force, workspaceOnly bool
	cmd := &cobra.Command{
		Use:   "destroy <project-id>",
		Short: "Remove the project workspace directory",
		Long: withEnv(`Destroy the project workspace (any lifecycle state → declared).

Default: destroy each live replica (same VCS confirmation as replica destroy),
then remove the workspace directory. --workspace-only refuses unless every
replica is already absent. Catalog row and style binding stay.

TTY confirmation when a replica is dirty (clones also if ahead / no upstream).
No TTY: fail closed unless --force.`, "project destroy"),
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			_, cat, res, err := loadResolver(streams)
			if err != nil {
				return err
			}
			p, ref, err := resolveProjectArgs(cat, args)
			if err != nil {
				return err
			}
			if ref.IsReplica() {
				return errors.New("project destroy: pass a project id (no replica segment)")
			}
			opts := project.DestroyOptions{
				Force:         force,
				WorkspaceOnly: workspaceOnly,
				Confirm:       confirmDestroy(streams, force),
			}
			if err := res.DestroyWorkspace(cmd.Context(), p, opts); err != nil {
				return err
			}
			fmt.Fprintf(streams.Out, "destroyed project %s\n", p.ID())
			return nil
		},
	}
	cmd.Flags().BoolVar(&force, "force", false, "Skip VCS hang-around confirmation")
	cmd.Flags().BoolVar(&workspaceOnly, "workspace-only", false, "Refuse if any replica is still present")
	return cmd
}

func newReplicaPrepareCmd(streams IO) *cobra.Command {
	var force bool
	cmd := &cobra.Command{
		Use:   "prepare <project-id> [replica]",
		Short: "Install replica host-locals (and LFS skip-smudge if flagged)",
		Long: withEnv(`Prepare a present replica from the locals library (ADR 027).

Omitted replica uses catalog default_replica or main.`, "replica prepare"),
		Args: cobra.RangeArgs(1, 2),
		RunE: func(cmd *cobra.Command, args []string) error {
			_, cat, res, err := loadResolver(streams)
			if err != nil {
				return err
			}
			p, replica, err := optionalReplica(cat, args)
			if err != nil {
				return err
			}
			if err := res.PrepareReplica(cmd.Context(), p, replica, force); err != nil {
				return err
			}
			fmt.Fprintf(streams.Out, "prepared replica %s %s\n", p.ID(), dash(replica))
			return nil
		},
	}
	cmd.Flags().BoolVar(&force, "force", false, "Overwrite differing untracked dest files")
	return cmd
}

func newReplicaUnprepareCmd(streams IO) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "unprepare <project-id> [replica]",
		Short: "Remove replica host-locals",
		Long: withEnv(`Roll back replica prepare. Checkout stays.

Errors if the replica path is missing (wrong replica name is not a no-op).`, "replica unprepare"),
		Args: cobra.RangeArgs(1, 2),
		RunE: func(cmd *cobra.Command, args []string) error {
			_, cat, res, err := loadResolver(streams)
			if err != nil {
				return err
			}
			p, replica, err := optionalReplica(cat, args)
			if err != nil {
				return err
			}
			if err := res.UnprepareReplica(cmd.Context(), p, replica); err != nil {
				return err
			}
			fmt.Fprintf(streams.Out, "unprepared replica %s %s\n", p.ID(), dash(replica))
			return nil
		},
	}
	return cmd
}

func newReplicaDestroyCmd(streams IO) *cobra.Command {
	var force bool
	cmd := &cobra.Command{
		Use:   "destroy <project-id> [replica]",
		Short: "Remove a replica checkout",
		Long: withEnv(`Destroy a replica from any state (→ absent). Catalog row stays.

Linked worktrees are removed via git worktree remove when main is present.

TTY confirmation when the working tree is dirty or untracked. Independent
clones also confirm if ahead of upstream or have no upstream. No TTY: fail
closed unless --force.`, "replica destroy"),
		Args: cobra.RangeArgs(1, 2),
		RunE: func(cmd *cobra.Command, args []string) error {
			_, cat, res, err := loadResolver(streams)
			if err != nil {
				return err
			}
			p, replica, err := requireReplica(cat, args)
			if err != nil {
				return err
			}
			opts := project.DestroyOptions{
				Force:   force,
				Confirm: confirmDestroy(streams, force),
			}
			if err := res.DestroyReplica(cmd.Context(), p, replica, opts); err != nil {
				return err
			}
			fmt.Fprintf(streams.Out, "destroyed replica %s %s\n", p.ID(), replica)
			return nil
		},
	}
	cmd.Flags().BoolVar(&force, "force", false, "Skip VCS hang-around confirmation")
	return cmd
}

func requireReplica(cat config.Catalog, args []string) (config.Project, string, error) {
	p, replica, err := optionalReplica(cat, args)
	if err != nil {
		return config.Project{}, "", err
	}
	if replica == "" {
		return config.Project{}, "", errors.New("replica distinguisher required")
	}
	return p, replica, nil
}

func optionalReplica(cat config.Catalog, args []string) (config.Project, string, error) {
	p, ref, err := resolveProjectArgs(cat, args)
	if err != nil {
		return config.Project{}, "", err
	}
	return p, ref.Replica, nil
}
