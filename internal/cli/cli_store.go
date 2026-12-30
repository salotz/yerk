package cli

import (
	"fmt"
	"io"
	"strings"
	"text/tabwriter"

	"github.com/salotz/yerk/internal/api"
	"github.com/salotz/yerk/internal/config"
	"github.com/salotz/yerk/internal/id"
	"github.com/spf13/cobra"
)

func newStoreCmd(streams IO) *cobra.Command {
	root := &cobra.Command{
		Use:   "store",
		Short: "List and get catalog stores",
		Long: withEnv(`Catalog of owned stores after host overlay (ADR 029).

  yerk store list
  yerk store get domain:<domain> <store-name>
  yerk store get tag:<tag> <store-name>
  yerk store get <project-id> <store-name>

Resolve is project-scoped: yerk project store resolve.
Read-only: no push, pull, or sync.`, "store"),
		RunE: requireSubcommand,
	}
	root.AddCommand(newStoreListCmd(streams))
	root.AddCommand(newStoreGetCmd(streams))
	return root
}

func newStoreListCmd(streams IO) *cobra.Command {
	var output string
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List every named store",
		Long:  withEnv("Print every owned catalog store after config overlay (StoreList).", "store list"),
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if err := validateOutputFlag(output); err != nil {
				return err
			}
			cfg, cat, _, err := loadResolver(streams)
			if err != nil {
				return err
			}
			stores, err := cfg.OverlayStores(cat)
			if err != nil {
				return err
			}
			doc := api.StoreListFromEffective(stores)
			if isStructuredOutput(output) {
				return writeStructured(streams.Out, output, doc)
			}
			return printStoreList(streams.Out, doc)
		},
	}
	cmd.Flags().StringVar(&output, "output", "", "Output format: json|yaml|table (default: human table)")
	return cmd
}

func newStoreGetCmd(streams IO) *cobra.Command {
	var output string
	cmd := &cobra.Command{
		Use:   "get <owner> <store-name>",
		Short: "Show one store and its repositories",
		Long: withEnv(`Print one owned catalog store after config overlay (Store).

Owner is domain:<name>, tag:<name>, or a project id.`, "store get"),
		Args: cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := validateOutputFlag(output); err != nil {
				return err
			}
			cfg, cat, _, err := loadResolver(streams)
			if err != nil {
				return err
			}
			ownerKind, ownerID, err := resolveStoreOwner(cat, args[0])
			if err != nil {
				return err
			}
			name := strings.TrimSpace(args[1])
			st, ok := cat.FindStore(ownerKind, ownerID, name)
			if !ok {
				return fmt.Errorf("store %q not in catalog for %s %s", name, ownerKind, ownerID)
			}
			es, err := cfg.OverlayStore(ownerKind, ownerID, name, st)
			if err != nil {
				return err
			}
			doc := api.StoreFromEffective(es)
			if isStructuredOutput(output) {
				return writeStructured(streams.Out, output, doc)
			}
			return printStore(streams.Out, doc)
		},
	}
	cmd.Flags().StringVar(&output, "output", "", "Output format: json|yaml|table (default: human text)")
	return cmd
}

func newProjectStoreCmd(streams IO) *cobra.Command {
	root := &cobra.Command{
		Use:   "store",
		Short: "List and resolve stores bound to a project",
		Long: withEnv(`Project store attachment (ADR 029).

  yerk project store list <project-id>
  yerk project store resolve <project-id> [<store-name>]
  yerk project store resolve 'yerk://personal/wepy?store=data'

Project id is required. An optional store name filters resolve.
Quote selector URIs in shells.`, "project store"),
		RunE: requireSubcommand,
	}
	root.AddCommand(newProjectStoreListCmd(streams))
	root.AddCommand(newProjectStoreResolveCmd(streams))
	return root
}

func newProjectStoreListCmd(streams IO) *cobra.Command {
	var output string
	cmd := &cobra.Command{
		Use:   "list <project-id>",
		Short: "List store names bound to a project",
		Long:  withEnv("Print store names a project sees (domain, tags, then project).", "project store list"),
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := validateOutputFlag(output); err != nil {
				return err
			}
			if strings.ContainsAny(args[0], "?#") {
				return fmt.Errorf("project store list: pass a project id, not a store selector; use yerk project store resolve")
			}
			cfg, cat, p, err := loadProjectForStores(streams, args[0])
			if err != nil {
				return err
			}
			doc, err := projectStoreResolve(cfg, cat, p, "", "")
			if err != nil {
				return err
			}
			if isStructuredOutput(output) {
				return writeStructured(streams.Out, output, doc)
			}
			return printProjectStoreNames(streams.Out, doc)
		},
	}
	cmd.Flags().StringVar(&output, "output", "", "Output format: json|yaml|table (default: names)")
	return cmd
}

func newProjectStoreResolveCmd(streams IO) *cobra.Command {
	var output string
	cmd := &cobra.Command{
		Use:   "resolve <project-id> [<store-name>]",
		Short: "Resolve stores bound to a project",
		Long: withEnv(`Print stores a project sees with effective repositories (StoreResolve).

  yerk project store resolve personal/wepy
  yerk project store resolve personal/wepy data
  yerk project store resolve 'yerk://personal/wepy?store=data'

Do not pass a positional store name together with a selector URI.`, "project store resolve"),
		Args: cobra.RangeArgs(1, 2),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := validateOutputFlag(output); err != nil {
				return err
			}
			cfg, cat, p, storeName, repoName, err := loadProjectStoreResolveArgs(streams, args)
			if err != nil {
				return err
			}
			doc, err := projectStoreResolve(cfg, cat, p, storeName, repoName)
			if err != nil {
				return err
			}
			if isStructuredOutput(output) {
				return writeStructured(streams.Out, output, doc)
			}
			return printStoreResolve(streams.Out, doc)
		},
	}
	cmd.Flags().StringVar(&output, "output", "", "Output format: json|yaml|table (default: human text)")
	return cmd
}

func loadProjectForStores(streams IO, projectID string) (config.Config, config.Catalog, config.Project, error) {
	cfg, cat, _, err := loadResolver(streams)
	if err != nil {
		return config.Config{}, config.Catalog{}, config.Project{}, err
	}
	p, ref, err := cat.Resolve(projectID)
	if err != nil {
		return config.Config{}, config.Catalog{}, config.Project{}, err
	}
	if ref.IsReplica() || ref.IsSubproject() {
		return config.Config{}, config.Catalog{}, config.Project{}, fmt.Errorf("project store: %q is not a project id", projectID)
	}
	return cfg, cat, p, nil
}

func loadProjectStoreResolveArgs(streams IO, args []string) (config.Config, config.Catalog, config.Project, string, string, error) {
	if strings.ContainsAny(args[0], "?#") {
		if len(args) > 1 {
			return config.Config{}, config.Catalog{}, config.Project{}, "", "", fmt.Errorf("project store resolve: do not pass a positional store name with a selector URI")
		}
		sel, err := id.ParseStoreSelector(args[0])
		if err != nil {
			return config.Config{}, config.Catalog{}, config.Project{}, "", "", err
		}
		cfg, cat, p, err := loadProjectForStores(streams, sel.ProjectID())
		if err != nil {
			return config.Config{}, config.Catalog{}, config.Project{}, "", "", err
		}
		return cfg, cat, p, sel.Store, sel.Repository, nil
	}
	cfg, cat, p, err := loadProjectForStores(streams, args[0])
	if err != nil {
		return config.Config{}, config.Catalog{}, config.Project{}, "", "", err
	}
	var storeName string
	if len(args) == 2 {
		storeName = strings.TrimSpace(args[1])
		if storeName == "" {
			return config.Config{}, config.Catalog{}, config.Project{}, "", "", fmt.Errorf("empty store name")
		}
	}
	return cfg, cat, p, storeName, "", nil
}

func projectStoreResolve(cfg config.Config, cat config.Catalog, p config.Project, storeName, repoName string) (api.StoreResolve, error) {
	all, err := cfg.OverlayStoresFor(cat, p)
	if err != nil {
		return api.StoreResolve{}, err
	}
	if storeName == "" {
		return api.StoreResolveFromEffective(p.Domain, p.Name, all, ""), nil
	}
	var hit *config.EffectiveStore
	for i := range all {
		if all[i].Name == storeName {
			hit = &all[i]
			break
		}
	}
	if hit == nil {
		return api.StoreResolve{}, fmt.Errorf("store %q is not attached to %s", storeName, p.ID())
	}
	if repoName != "" {
		found := false
		for _, r := range hit.Repositories {
			if r.Name == repoName {
				found = true
				break
			}
		}
		if !found {
			return api.StoreResolve{}, fmt.Errorf("store %q: unknown repository %q", storeName, repoName)
		}
	}
	sel := id.StoreSelector{
		Domain:     strings.TrimSpace(p.Domain),
		Project:    strings.TrimSpace(p.Name),
		Store:      storeName,
		Repository: repoName,
	}
	return api.StoreResolveFromEffective(p.Domain, p.Name, []config.EffectiveStore{*hit}, sel.URI()), nil
}

func printGetStoreResolve(streams IO, cfg config.Config, cat config.Catalog, raw string, output string) error {
	sel, err := id.ParseStoreSelector(raw)
	if err != nil {
		return err
	}
	p, err := resolveSelectorProject(cat, sel)
	if err != nil {
		return err
	}
	doc, err := projectStoreResolve(cfg, cat, p, sel.Store, sel.Repository)
	if err != nil {
		return err
	}
	if isStructuredOutput(output) {
		return writeStructured(streams.Out, output, doc)
	}
	return printStoreResolve(streams.Out, doc)
}

func resolveSelectorProject(cat config.Catalog, sel id.StoreSelector) (config.Project, error) {
	p, ok := cat.FindID(sel.Domain, sel.Project)
	if !ok {
		return config.Project{}, fmt.Errorf("project %q not in catalog", sel.ProjectID())
	}
	return p, nil
}

func printStoreList(w io.Writer, doc api.StoreList) error {
	if len(doc.Stores) == 0 {
		fmt.Fprintln(w, "stores: 0")
		return nil
	}
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "OWNER\tNAME\tDEFAULT\tREPOS")
	for _, st := range doc.Stores {
		fmt.Fprintf(tw, "%s\t%s\t%s\t%s\n", storeOwnerLabel(st), st.Name, st.DefaultRepository, storeRepoNames(st))
	}
	return tw.Flush()
}

func printStore(w io.Writer, doc api.Store) error {
	fmt.Fprintf(w, "kind:\t%s\n", doc.Kind)
	fmt.Fprintf(w, "name:\t%s\n", doc.Name)
	if doc.Owner != nil {
		fmt.Fprintf(w, "owner.kind:\t%s\n", doc.Owner.Kind)
		fmt.Fprintf(w, "owner.id:\t%s\n", doc.Owner.ID)
	}
	fmt.Fprintf(w, "defaultRepository:\t%s\n", dash(doc.DefaultRepository))
	if doc.Description != "" {
		fmt.Fprintf(w, "description:\t%s\n", doc.Description)
	}
	printStoreReposKV(w, doc.StoreSpec)
	return nil
}

func printProjectStoreNames(w io.Writer, doc api.StoreResolve) error {
	if len(doc.Stores) == 0 {
		fmt.Fprintln(w, "stores: 0")
		return nil
	}
	for _, st := range doc.Stores {
		fmt.Fprintln(w, st.Name)
	}
	return nil
}

func printStoreResolve(w io.Writer, doc api.StoreResolve) error {
	fmt.Fprintf(w, "kind:\t%s\n", doc.Kind)
	fmt.Fprintf(w, "uri:\t%s\n", dash(doc.URI))
	fmt.Fprintf(w, "name:\t%s\n", doc.Name)
	fmt.Fprintf(w, "domain:\t%s\n", dash(doc.Domain))
	if doc.SelectorURI != "" {
		fmt.Fprintf(w, "selectorURI:\t%s\n", doc.SelectorURI)
	}
	if len(doc.Stores) == 0 {
		fmt.Fprintln(w, "stores: 0")
		return nil
	}
	for _, st := range doc.Stores {
		fmt.Fprintf(w, "store.%s.defaultRepository:\t%s\n", st.Name, dash(st.DefaultRepository))
		printStoreReposKVPrefixed(w, st, "store."+st.Name+".")
	}
	return nil
}

func printStoreReposKV(w io.Writer, st api.StoreSpec) {
	printStoreReposKVPrefixed(w, st, "")
}

func printStoreReposKVPrefixed(w io.Writer, st api.StoreSpec, prefix string) {
	for _, r := range st.Repositories {
		p := prefix + "repository." + r.Name + "."
		fmt.Fprintf(w, "%skind:\t%s\n", p, dash(r.Kind))
		fmt.Fprintf(w, "%surl:\t%s\n", p, dash(r.URL))
		if r.Method != "" {
			fmt.Fprintf(w, "%smethod:\t%s\n", p, r.Method)
		}
		if r.Endpoint != "" {
			fmt.Fprintf(w, "%sendpoint:\t%s\n", p, r.Endpoint)
		}
		if r.Remote != "" {
			fmt.Fprintf(w, "%sremote:\t%s\n", p, r.Remote)
		}
	}
}

func storeRepoNames(st api.StoreSpec) string {
	names := make([]string, 0, len(st.Repositories))
	for _, r := range st.Repositories {
		names = append(names, r.Name)
	}
	return strings.Join(names, ",")
}

func storeOwnerLabel(st api.StoreSpec) string {
	if st.Owner == nil {
		return ""
	}
	switch st.Owner.Kind {
	case config.StoreOwnerDomain:
		return "domain:" + st.Owner.ID
	case config.StoreOwnerTag:
		return "tag:" + st.Owner.ID
	default:
		return st.Owner.ID
	}
}

func resolveStoreOwner(cat config.Catalog, raw string) (kind, ownerID string, err error) {
	if kr, err := id.ParseKindRef(raw); err == nil {
		if kr.Store != "" {
			return "", "", fmt.Errorf("store get: pass owner and store name as two args, not a selector")
		}
		if kr.Kind == id.KindDomain {
			return config.StoreOwnerDomain, kr.Name, nil
		}
		return config.StoreOwnerTag, kr.Name, nil
	}
	p, ref, err := cat.Resolve(raw)
	if err != nil {
		return "", "", err
	}
	if ref.IsReplica() || ref.IsSubproject() {
		return "", "", fmt.Errorf("store get: %q is not a project id", raw)
	}
	return config.StoreOwnerProject, p.ID(), nil
}

func printGetKind(streams IO, cfg config.Config, cat config.Catalog, raw, output string) error {
	kr, err := id.ParseKindRef(raw)
	if err != nil {
		return err
	}
	if kr.Store != "" {
		st, ok := cat.FindStore(kr.Kind, kr.Name, kr.Store)
		if !ok {
			return fmt.Errorf("store %q not in catalog for %s %s", kr.Store, kr.Kind, kr.Name)
		}
		es, err := cfg.OverlayStore(kr.Kind, kr.Name, kr.Store, st)
		if err != nil {
			return err
		}
		if kr.Repository != "" {
			found := false
			for _, r := range es.Repositories {
				if r.Name == kr.Repository {
					found = true
					break
				}
			}
			if !found {
				return fmt.Errorf("store %q: unknown repository %q", kr.Store, kr.Repository)
			}
		}
		doc := api.StoreFromEffective(es)
		if isStructuredOutput(output) {
			return writeStructured(streams.Out, output, doc)
		}
		return printStore(streams.Out, doc)
	}
	if kr.Kind == id.KindDomain {
		doc, err := api.DomainFromCatalog(cfg, cat, kr.Name)
		if err != nil {
			return err
		}
		if isStructuredOutput(output) {
			return writeStructured(streams.Out, output, doc)
		}
		return printDomain(streams.Out, doc)
	}
	doc, err := api.TagFromCatalog(cfg, cat, kr.Name)
	if err != nil {
		return err
	}
	if isStructuredOutput(output) {
		return writeStructured(streams.Out, output, doc)
	}
	return printTag(streams.Out, doc)
}

func printDomain(w io.Writer, doc api.Domain) error {
	fmt.Fprintf(w, "kind:\t%s\n", doc.Kind)
	fmt.Fprintf(w, "uri:\t%s\n", dash(doc.URI))
	fmt.Fprintf(w, "name:\t%s\n", doc.Name)
	fmt.Fprintf(w, "projects:\t%d\n", len(doc.Projects))
	for _, st := range doc.Stores {
		fmt.Fprintf(w, "store.%s.defaultRepository:\t%s\n", st.Name, dash(st.DefaultRepository))
		printStoreReposKVPrefixed(w, st, "store."+st.Name+".")
	}
	return nil
}

func printTag(w io.Writer, doc api.Tag) error {
	fmt.Fprintf(w, "kind:\t%s\n", doc.Kind)
	fmt.Fprintf(w, "uri:\t%s\n", dash(doc.URI))
	fmt.Fprintf(w, "name:\t%s\n", doc.Name)
	fmt.Fprintf(w, "projects:\t%d\n", len(doc.Projects))
	for _, st := range doc.Stores {
		fmt.Fprintf(w, "store.%s.defaultRepository:\t%s\n", st.Name, dash(st.DefaultRepository))
		printStoreReposKVPrefixed(w, st, "store."+st.Name+".")
	}
	return nil
}

func hasStoreQuery(s string) bool {
	return strings.ContainsAny(s, "?#")
}
