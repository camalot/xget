package cli

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"

	"github.com/camalot/xget/internal/config"
	"github.com/camalot/xget/internal/engine"
	"github.com/camalot/xget/internal/lib/constants"
	"github.com/spf13/cobra"
)

// validateSource is a seam so tests can avoid the network.
var validateSource = engine.ValidateSource

type sourceFlags struct {
	config   string
	name     string
	typ      string
	host     string
	apiURL   string
	token    string
	tokenEnv []string
	force    bool
}

func newSourcesCommand() *cobra.Command {
	f := &sourceFlags{}
	cmd := &cobra.Command{
		Use:   "sources",
		Short: "Manage release source profiles (GitHub, GitLab, Gitea/Forgejo)",
		Long: "Manage the named source profiles stored in the xget config file.\n\n" +
			"A source profile points xget at a release host. Once defined, install from it with\n" +
			"\"xget install NAME:owner/repo\" or \"--provider NAME\".",
		Example: "  xget sources add --name bit13 --type gitea --host git.bit13.com --token '@~/.config/xget/.bit13'\n" +
			"  xget sources list\n" +
			"  xget sources validate bit13\n" +
			"  xget install bit13:camalot/workflow-test",
		SilenceUsage: true,
		RunE:         func(cmd *cobra.Command, _ []string) error { return cmd.Help() },
	}
	cmd.PersistentFlags().StringVarP(&f.config, "config", "c", "", "path to the config file to use")
	cmd.AddCommand(newSourcesListCommand(f), newSourcesAddCommand(f), newSourcesUpdateCommand(f), newSourcesRemoveCommand(f), newSourcesValidateCommand(f))
	return cmd
}

func addSourceValueFlags(cmd *cobra.Command, f *sourceFlags) {
	cmd.Flags().StringVar(&f.name, "name", "", "source profile name")
	cmd.Flags().StringVar(&f.typ, "type", "", "provider type: github, gitlab, or gitea (also used for Forgejo)")
	cmd.Flags().StringVar(&f.host, "host", "", "repository host, e.g. git.example.com")
	cmd.Flags().StringVar(&f.apiURL, "api-url", "", "API base URL (default derived from --host, e.g. https://HOST/api/v1 for gitea)")
	cmd.Flags().StringVar(&f.token, "token", "", "token, or @/path/to/file to read it from a file (preferred over a plaintext token)")
	cmd.Flags().StringSliceVar(&f.tokenEnv, "token-env", nil, "environment variable(s) checked for the token, in order")
}

func newSourcesListCommand(f *sourceFlags) *cobra.Command {
	return &cobra.Command{
		Use:   cmdList,
		Short: "List available source profiles",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			cfg, err := loadSourceConfig(f)
			if err != nil {
				return err
			}
			names := make([]string, 0, len(cfg.Sources))
			for name := range cfg.Sources {
				names = append(names, name)
			}
			sort.Strings(names)
			rows := make([][]string, 0, len(names))
			for _, name := range names {
				s := cfg.Sources[name]
				rows = append(rows, []string{name, s.Type, s.Host, s.APIURL, tokenStatus(s)})
			}
			printTable(cmd.OutOrStdout(), []string{"NAME", "TYPE", "HOST", "API URL", "TOKEN"}, rows)
			return nil
		},
	}
}

func newSourcesAddCommand(f *sourceFlags) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "add [NAME]",
		Short: "Add a source profile",
		Long: "Add a source profile. Missing values are prompted for when running interactively.\n" +
			"Gitea and Forgejo instances are self-hosted, so --host (or --api-url) is required for them.\n" +
			"--api-url is otherwise optional and defaults to https://HOST/api/v1 for Gitea/Forgejo.\n" +
			"Tokens are never read from shared environment variables for Gitea/Forgejo: give the\n" +
			"profile its own --token (or @file) or --token-env, since a token is only valid for one instance.",
		Example: "  xget sources add --name bit13 --type gitea --host git.bit13.com --token '@~/.config/xget/.bit13'\n" +
			"  xget sources add --name work --type github --host github.example.com --token-env WORK_GITHUB_TOKEN",
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) == 1 {
				if f.name != "" && f.name != args[0] {
					return fmt.Errorf("conflicting source names %q and %q", f.name, args[0])
				}
				f.name = args[0]
			}
			doc, err := openSourceDocument(f)
			if err != nil {
				return err
			}
			in := bufio.NewReader(cmd.InOrStdin())
			errOut := cmd.ErrOrStderr()
			if err := promptMissing(in, errOut, f, true); err != nil {
				return err
			}
			name := strings.ToLower(strings.TrimSpace(f.name))
			if err := validateSourceName(name); err != nil {
				return err
			}
			if doc.HasSource(name) && !f.force {
				return fmt.Errorf("source %q already exists in %s (use \"xget sources update\" or --force)", name, doc.Path)
			}
			if f.force {
				doc.RemoveSource(name)
			}
			if err := applySource(doc, name, f, true); err != nil {
				return err
			}
			if err := doc.Save(); err != nil {
				return err
			}
			cmd.Printf("Added source %q to %s\n", name, doc.Path)
			_, _ = fmt.Fprintf(errOut, "Verify it with: xget sources validate %s\n", name)
			return nil
		},
	}
	addSourceValueFlags(cmd, f)
	cmd.Flags().BoolVar(&f.force, "force", false, "replace the profile if it already exists")
	return cmd
}

func newSourcesUpdateCommand(f *sourceFlags) *cobra.Command {
	cmd := &cobra.Command{
		Use:     "update NAME",
		Short:   "Update fields of an existing source profile",
		Long:    "Update an existing source profile. Only the flags you pass are changed; --token-env replaces the existing list.",
		Example: "  xget sources update bit13 --token '@~/.config/xget/.bit13-new'",
		Args:    cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) == 1 {
				if f.name != "" && f.name != args[0] {
					return fmt.Errorf("conflicting source names %q and %q", f.name, args[0])
				}
				f.name = args[0]
			}
			doc, err := openSourceDocument(f)
			if err != nil {
				return err
			}
			in := bufio.NewReader(cmd.InOrStdin())
			if f.name == "" {
				if engine.NonInteractive() {
					return engine.ErrNonInteractive
				}
				if f.name, err = ask(in, cmd.ErrOrStderr(), fmt.Sprintf("Source name (%s)", strings.Join(doc.SourceNames(), ", ")), ""); err != nil {
					return err
				}
			}
			name := strings.ToLower(strings.TrimSpace(f.name))
			if !doc.HasSource(name) {
				return fmt.Errorf("source %q is not defined in %s (use \"xget sources add\")", name, doc.Path)
			}
			if !anyValueFlagChanged(cmd) {
				return errors.New("nothing to update: pass at least one of --type, --host, --api-url, --token, --token-env")
			}
			if err := applySource(doc, name, f, false); err != nil {
				return err
			}
			if err := doc.Save(); err != nil {
				return err
			}
			cmd.Printf("Updated source %q in %s\n", name, doc.Path)
			return nil
		},
	}
	addSourceValueFlags(cmd, f)
	return cmd
}

func newSourcesRemoveCommand(f *sourceFlags) *cobra.Command {
	return &cobra.Command{
		Use:     "remove NAME",
		Aliases: []string{"rm"},
		Short:   "Remove a source profile from the config file",
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			doc, err := openSourceDocument(f)
			if err != nil {
				return err
			}
			name := strings.ToLower(args[0])
			if !doc.RemoveSource(name) {
				return fmt.Errorf("source %q is not defined in %s", name, doc.Path)
			}
			if err := doc.Save(); err != nil {
				return err
			}
			cmd.Printf("Removed source %q from %s\n", name, doc.Path)
			return nil
		},
	}
}

func newSourcesValidateCommand(f *sourceFlags) *cobra.Command {
	return &cobra.Command{
		Use:   "validate [NAME...]",
		Short: "Check that source API endpoints are reachable",
		Long:  "Request each source's API endpoint and report whether it can be reached. With no names, every configured source is checked.",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := loadSourceConfig(f)
			if err != nil {
				return err
			}
			names := args
			if len(names) == 0 {
				doc, derr := openSourceDocument(f)
				if derr != nil {
					return derr
				}
				names = doc.SourceNames()
				if len(names) == 0 {
					return errors.New("no sources are defined; pass a built-in name such as github or run \"xget sources add\"")
				}
			}
			failed := 0
			for _, name := range names {
				source, rerr := cfg.ResolveSource(name)
				if rerr != nil {
					failed++
					cmd.Printf("FAIL  %s: %v\n", name, rerr)
					continue
				}
				version, verr := validateSource(source)
				if verr != nil {
					failed++
					cmd.Printf("FAIL  %s (%s): %v\n", source.Name, source.APIURL, verr)
					continue
				}
				if version != "" {
					cmd.Printf("OK    %s (%s) version %s\n", source.Name, source.APIURL, version)
				} else {
					cmd.Printf("OK    %s (%s)\n", source.Name, source.APIURL)
				}
			}
			if failed > 0 {
				return fmt.Errorf("%d of %d sources failed validation", failed, len(names))
			}
			return nil
		},
	}
}

func openSourceDocument(f *sourceFlags) (*config.Document, error) {
	path, err := config.ResolvePath(f.config)
	if err != nil {
		return nil, err
	}
	return config.LoadDocument(path)
}

func loadSourceConfig(f *sourceFlags) (*config.Config, error) {
	if f.config != "" {
		return config.LoadQuiet(f.config)
	}
	return config.LoadQuiet()
}

func tokenStatus(s config.Source) string {
	switch {
	case strings.HasPrefix(s.Token, "@"):
		return "file"
	case s.Token != "":
		return "config"
	}
	for _, env := range s.TokenEnv {
		if os.Getenv(env) != "" {
			return "env"
		}
	}
	return "none"
}

func validateSourceName(name string) error {
	if name == "" {
		return errors.New("source name is required")
	}
	if strings.ContainsAny(name, "/.: \\") {
		return fmt.Errorf("invalid source name %q: must not contain '/', '.', ':', spaces or backslashes", name)
	}
	return nil
}

func anyValueFlagChanged(cmd *cobra.Command) bool {
	for _, n := range []string{"type", "host", "api-url", "token", "token-env"} {
		if cmd.Flags().Changed(n) {
			return true
		}
	}
	return false
}

// normalizeHost accepts either a bare host or a URL and returns the bare host.
func normalizeHost(host string) string {
	host = strings.TrimSpace(host)
	host = strings.TrimPrefix(strings.TrimPrefix(host, "https://"), "http://")
	return strings.TrimRight(host, "/")
}

func ask(in *bufio.Reader, out io.Writer, label, def string) (string, error) {
	if def != "" {
		_, _ = fmt.Fprintf(out, "%s [%s]: ", label, def)
	} else {
		_, _ = fmt.Fprintf(out, "%s: ", label)
	}
	line, err := in.ReadString('\n')
	if err != nil && (!errors.Is(err, io.EOF) || line == "") {
		return "", fmt.Errorf("reading input: %w", err)
	}
	line = strings.TrimSpace(line)
	if line == "" {
		return def, nil
	}
	return line, nil
}

// promptMissing fills in required values interactively, or fails with
// engine.ErrNonInteractive when prompting is not allowed.
func promptMissing(in *bufio.Reader, out io.Writer, f *sourceFlags, requireHost bool) error {
	needName := f.name == ""
	needType := f.typ == ""
	needHost := requireHost && f.host == "" && f.apiURL == "" && (needType || strings.ToLower(f.typ) != constants.ProviderGithub && strings.ToLower(f.typ) != constants.ProviderGitlab)
	if !needName && !needType && !needHost {
		return nil
	}
	if engine.NonInteractive() {
		_, _ = fmt.Fprintln(out, "missing required values: --name, --type, and (for gitea) --host or --api-url")
		return engine.ErrNonInteractive
	}
	var err error
	if needName {
		if f.name, err = ask(in, out, "Source name (used as NAME:owner/repo)", ""); err != nil {
			return err
		}
	}
	if needType {
		if f.typ, err = ask(in, out, "Provider type (github, gitlab, gitea)", "gitea"); err != nil {
			return err
		}
	}
	f.typ = strings.ToLower(f.typ)
	if f.typ == "forgejo" {
		f.typ = constants.ProviderGitea
	}
	if f.host == "" && f.apiURL == "" && f.typ == constants.ProviderGitea {
		if f.host, err = ask(in, out, "Host (e.g. git.example.com)", ""); err != nil {
			return err
		}
	}
	if f.apiURL == "" && normalizeHost(f.host) != "" {
		if f.apiURL, err = ask(in, out, "API URL", config.DefaultAPIURL(f.typ, normalizeHost(f.host))); err != nil {
			return err
		}
	}
	if f.token == "" && len(f.tokenEnv) == 0 {
		if f.token, err = ask(in, out, "Token or @/path/to/token-file (optional, blank to skip)", ""); err != nil {
			return err
		}
	}
	if f.token == "" && len(f.tokenEnv) == 0 {
		env, err := ask(in, out, "Environment variable name to read the token from (optional, blank to skip)", "")
		if err != nil {
			return err
		}
		if env != "" {
			f.tokenEnv = []string{env}
		}
	}
	return nil
}

// applySource writes the flag values into the document. When creating, every
// provided value is set; when updating, only flags that were given are changed
// (empty string flag values are ignored).
func applySource(doc *config.Document, name string, f *sourceFlags, creating bool) error {
	section := config.SourceSectionPrefix + name
	typ := strings.ToLower(strings.TrimSpace(f.typ))
	if typ == "forgejo" {
		typ = constants.ProviderGitea
	}
	if typ != "" && !config.IsValidSourceType(typ) {
		return fmt.Errorf("unsupported type %q (expected github, gitlab, or gitea)", f.typ)
	}
	if creating && typ == "" {
		return errors.New("--type is required (github, gitlab, or gitea)")
	}
	host := normalizeHost(f.host)
	if creating && typ == constants.ProviderGitea && host == "" && f.apiURL == "" {
		return errors.New("--host or --api-url is required for gitea sources")
	}
	if f.apiURL != "" && !strings.HasPrefix(f.apiURL, "https://") && !strings.HasPrefix(f.apiURL, "http://") {
		return fmt.Errorf("invalid --api-url %q: must start with https:// or http://", f.apiURL)
	}

	set := func(key, value string) error {
		if value == "" {
			return nil
		}
		return doc.Set(section, key, value)
	}
	if err := set("type", typ); err != nil {
		return err
	}
	if err := set("host", host); err != nil {
		return err
	}
	if err := set("api_url", f.apiURL); err != nil {
		return err
	}
	if err := set("token", f.token); err != nil {
		return err
	}
	if f.token != "" && !strings.HasPrefix(f.token, "@") {
		_, _ = fmt.Fprintln(os.Stderr, "Warning: the token is stored in the config file as plaintext. Prefer --token '@/path/to/file' or --token-env.")
	}
	if len(f.tokenEnv) > 0 {
		_ = doc.Clear(section, "token_env")
		for _, env := range f.tokenEnv {
			if err := doc.Set(section, "token_env", env); err != nil {
				return err
			}
		}
	}
	return nil
}
