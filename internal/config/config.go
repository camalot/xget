// Package config loads and resolves xget configuration files.
package config

import (
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/camalot/xget/internal/lib/constants"
	"github.com/spf13/viper"
)

// Global holds settings applied to every target unless overridden.
type Global struct {
	AssetFilters        []string        `mapstructure:"asset_filters" toml:"asset_filters" yaml:"asset_filters"`
	ClobberGlobal       map[string]bool `mapstructure:"clobber_global" toml:"clobber_global" yaml:"clobber_global"`
	All                 bool            `mapstructure:"all" toml:"all" yaml:"all"`
	ConfigMerge         bool            `mapstructure:"config_merge" toml:"config_merge" yaml:"config_merge"`
	Ignore              []string        `mapstructure:"ignore" toml:"ignore" yaml:"ignore"`
	DownloadOnly        bool            `mapstructure:"download_only" toml:"download_only" yaml:"download_only"`
	File                string          `mapstructure:"file" toml:"file" yaml:"file"`
	GithubToken         string          `mapstructure:"github_token" toml:"github_token" yaml:"github_token"`
	Quiet               bool            `mapstructure:"quiet" toml:"quiet" yaml:"quiet"`
	ShowHash            bool            `mapstructure:"show_hash" toml:"show_hash" yaml:"show_hash"`
	Source              bool            `mapstructure:"download_source" toml:"download_source" yaml:"download_source"`
	System              string          `mapstructure:"system" toml:"system" yaml:"system"`
	Target              string          `mapstructure:"target" toml:"target" yaml:"target"`
	UpgradeOnly         bool            `mapstructure:"upgrade_only" toml:"upgrade_only" yaml:"upgrade_only"`
	DisableSSL          bool            `mapstructure:"disable_ssl" toml:"disable_ssl" yaml:"disable_ssl"`
	SourceType          string          `mapstructure:"source" toml:"source" yaml:"source"`
	DisableTokenWarning bool            `mapstructure:"disable_token_warning" toml:"disable_token_warning" yaml:"disable_token_warning"`
	XgetUpdateCheck     bool            `mapstructure:"xget_update_check" toml:"xget_update_check" yaml:"xget_update_check"`
	// Parallel is how many packages are checked or upgraded at once.
	Parallel int `mapstructure:"parallel" toml:"parallel" yaml:"parallel"`
}

// Repository holds per-repository overrides.
type Repository struct {
	ClobberGlobal map[string]bool `mapstructure:"clobber_global" toml:"clobber_global" yaml:"clobber_global"`
	All           bool            `mapstructure:"all" toml:"all" yaml:"all"`
	AssetFilters  []string        `mapstructure:"asset_filters" toml:"asset_filters" yaml:"asset_filters"`
	Binary        string          `mapstructure:"binary" toml:"binary" yaml:"binary"`
	Ignore        []string        `mapstructure:"ignore" toml:"ignore" yaml:"ignore"`
	DownloadOnly  bool            `mapstructure:"download_only" toml:"download_only" yaml:"download_only"`
	File          string          `mapstructure:"file" toml:"file" yaml:"file"`
	Name          string          `mapstructure:"name" toml:"name" yaml:"name"`
	Prerelease    bool            `mapstructure:"pre_release" toml:"pre_release" yaml:"pre_release"`
	Quiet         bool            `mapstructure:"quiet" toml:"quiet" yaml:"quiet"`
	ShowHash      bool            `mapstructure:"show_hash" toml:"show_hash" yaml:"show_hash"`
	Source        bool            `mapstructure:"download_source" toml:"download_source" yaml:"download_source"`
	System        string          `mapstructure:"system" toml:"system" yaml:"system"`
	Tag           string          `mapstructure:"tag" toml:"tag" yaml:"tag"`
	Target        string          `mapstructure:"target" toml:"target" yaml:"target"`
	UpgradeOnly   bool            `mapstructure:"upgrade_only" toml:"upgrade_only" yaml:"upgrade_only"`
	Verify        string          `mapstructure:"verify_sha256" toml:"verify_sha256" yaml:"verify_sha256"`
	DisableSSL    bool            `mapstructure:"disable_ssl" toml:"disable_ssl" yaml:"disable_ssl"`
	SourceType    string          `mapstructure:"source" toml:"source" yaml:"source"`
}

// Source describes a release provider (GitHub or GitLab) profile.
type Source struct {
	Name                string   `mapstructure:"-" toml:"-" yaml:"-"`
	Type                string   `mapstructure:"type" toml:"type" yaml:"type"`
	Host                string   `mapstructure:"host" toml:"host" yaml:"host"`
	APIURL              string   `mapstructure:"api_url" toml:"api_url" yaml:"api_url"`
	TokenEnv            []string `mapstructure:"token_env" toml:"token_env" yaml:"token_env"`
	Token               string   `mapstructure:"token" toml:"token" yaml:"token"`
	DisableTokenWarning bool     `mapstructure:"disable_token_warning" toml:"disable_token_warning" yaml:"disable_token_warning"`
}

// Config is the fully loaded xget configuration.
type Config struct {
	Path         string
	Global       Global
	Repositories map[string]Repository
	Sources      map[string]Source
}

// Default returns a Config populated with built-in defaults.
func Default() *Config {
	return &Config{
		Global: Global{
			All:             false,
			ConfigMerge:     true,
			Ignore:          []string{},
			DownloadOnly:    false,
			GithubToken:     "",
			Quiet:           false,
			ShowHash:        false,
			Source:          false,
			UpgradeOnly:     false,
			DisableSSL:      false,
			XgetUpdateCheck: true,
			Parallel:        1,
		},
		Repositories: map[string]Repository{},
		Sources: map[string]Source{
			constants.ProviderGithub: defaultSource(constants.ProviderGithub, constants.ProviderGithub),
			constants.ProviderGitlab: defaultSource(constants.ProviderGitlab, constants.ProviderGitlab),
		},
	}
}

func defaultSource(name, sourceType string) Source {
	source := Source{Name: name, Type: strings.ToLower(sourceType)}
	switch source.Type {
	case constants.ProviderGithub:
		source.Host = "github.com"
		source.APIURL = "https://api.github.com"
		source.TokenEnv = []string{"XGET_GITHUB_TOKEN", "GITHUB_TOKEN", "EGET_GITHUB_TOKEN"}
	case constants.ProviderGitlab:
		source.Host = "gitlab.com"
		source.APIURL = "https://gitlab.com/api/v4"
		source.TokenEnv = []string{"XGET_GITLAB_TOKEN", "GITLAB_TOKEN"}
	case constants.ProviderGitea:
		// No default host or token variables: Gitea/Forgejo instances are always
		// self-hosted, and a token for one instance is not valid for another.
		// Tokens must be configured per profile (token or token_env).
	}
	return source
}

// IsValidSourceType reports whether t names a supported provider type.
func IsValidSourceType(t string) bool {
	switch strings.ToLower(t) {
	case constants.ProviderGithub, constants.ProviderGitlab, constants.ProviderGitea:
		return true
	}
	return false
}

// DefaultAPIURL returns the conventional API base URL for a provider type on host.
func DefaultAPIURL(sourceType, host string) string {
	switch sourceType {
	case constants.ProviderGithub:
		return "https://" + host + "/api/v3"
	case constants.ProviderGitea:
		return "https://" + host + "/api/v1"
	default:
		return "https://" + host + "/api/v4"
	}
}

func normalizeSource(name string, configured Source) (Source, error) {
	sourceType := strings.ToLower(configured.Type)
	if sourceType == "" && (strings.EqualFold(name, "github") || strings.EqualFold(name, "gitlab")) {
		sourceType = strings.ToLower(name)
	}
	if sourceType == "forgejo" {
		sourceType = constants.ProviderGitea
	}
	if !IsValidSourceType(sourceType) {
		return Source{}, fmt.Errorf("source %q has unsupported type %q (expected github, gitlab, or gitea)", name, configured.Type)
	}
	if sourceType == constants.ProviderGitea && configured.Host == "" && configured.APIURL == "" {
		return Source{}, fmt.Errorf("source %q of type gitea requires host or api_url", name)
	}

	resolved := defaultSource(name, sourceType)
	if configured.Host != "" {
		resolved.Host = configured.Host
		if configured.APIURL == "" {
			resolved.APIURL = DefaultAPIURL(sourceType, configured.Host)
		}
	}
	if configured.APIURL != "" {
		resolved.APIURL = strings.TrimRight(configured.APIURL, "/")
	}
	if configured.TokenEnv != nil {
		resolved.TokenEnv = configured.TokenEnv
	}
	if sourceType == constants.ProviderGitea && configured.Host == "" && resolved.Host == "" {
		if parsed, err := url.Parse(resolved.APIURL); err == nil {
			resolved.Host = parsed.Host
		}
	}
	resolved.Token = configured.Token
	resolved.DisableTokenWarning = configured.DisableTokenWarning
	return resolved, nil
}

// ResolveSource returns the named source profile, defaulting to github.
func (c *Config) ResolveSource(name string) (Source, error) {
	if name == "" {
		name = constants.ProviderGithub
	}
	name = strings.ToLower(name)
	source, ok := c.Sources[name]
	if !ok && (name == constants.ProviderGithub || name == constants.ProviderGitlab) {
		return defaultSource(name, name), nil
	}
	if !ok {
		return Source{}, fmt.Errorf("source profile %q is not configured", name)
	}
	return source, nil
}

// GetOSConfigPath returns the OS-specific default config file path.
func GetOSConfigPath(homePath string, ext string) string {
	var configDir string

	switch runtime.GOOS {
	case constants.RuntimeWindows:
		configDir = os.Getenv("LOCALAPPDATA")
		if configDir == "" {
			configDir = filepath.Join(homePath, "AppData", "Local")
		}
	default:
		configDir = os.Getenv("XDG_CONFIG_HOME")
		if configDir == "" {
			configDir = filepath.Join(homePath, ".config")
		}
	}

	return filepath.Join(configDir, "xget", ".xget."+ext)
}

func configuredPath() string {
	if custom, ok := os.LookupEnv("XGET_CONFIG"); ok && custom != "" {
		return custom
	}
	if custom, ok := os.LookupEnv("EGET_CONFIG"); ok && custom != "" {
		return custom
	}
	return ""
}

func candidatePaths(homePath string) []string {
	candidates := []string{}
	locations := []string{".", homePath, filepath.Join(homePath, ".config", "xget")}
	if runtime.GOOS == constants.RuntimeWindows {
		localAppData := os.Getenv("LOCALAPPDATA")
		if localAppData == "" {
			localAppData = filepath.Join(homePath, "AppData", "Local")
		}
		locations = append(locations, filepath.Join(localAppData, "xget"))
	}
	for _, location := range locations {
		for _, base := range []string{".xget", ".eget"} {
			for _, ext := range []string{"toml", "yml", "yaml"} {
				candidates = append(candidates, filepath.Join(location, base+"."+ext))
			}
		}
	}

	return candidates
}

func decodeConfig(v *viper.Viper, path string, warnings io.Writer) (*Config, error) {
	cfg := Default()
	cfg.Path = path

	if v.IsSet("global") {
		if err := v.Sub("global").Unmarshal(&cfg.Global); err != nil {
			return nil, fmt.Errorf("parse global: %w", err)
		}
	}

	if sources := v.Sub("sources"); sources != nil {
		for name := range sources.AllSettings() {
			section := sources.Sub(name)
			if section == nil {
				continue
			}
			configured := Source{}
			if err := section.Unmarshal(&configured); err != nil {
				return nil, fmt.Errorf("parse source %q: %w", name, err)
			}
			resolved, err := normalizeSource(name, configured)
			if err != nil {
				return nil, err
			}
			cfg.Sources[strings.ToLower(name)] = resolved
		}
	}
	warnStoredTokens(cfg, warnings)

	for key := range v.AllSettings() {
		if key == "global" || key == "sources" {
			continue
		}
		section := v.Sub(key)
		if section == nil {
			continue
		}
		repo := Repository{}
		if err := section.Unmarshal(&repo); err != nil {
			return nil, fmt.Errorf("parse repository %q: %w", key, err)
		}
		repo.Name = key
		if !section.IsSet("all") {
			repo.All = cfg.Global.All
		}
		if !section.IsSet("asset_filters") {
			repo.AssetFilters = cfg.Global.AssetFilters
		}
		if !section.IsSet("ignore") {
			repo.Ignore = cfg.Global.Ignore
		}
		if !section.IsSet("download_only") {
			repo.DownloadOnly = cfg.Global.DownloadOnly
		}
		if !section.IsSet("pre_release") {
			repo.Prerelease = false
		}
		if !section.IsSet("quiet") {
			repo.Quiet = cfg.Global.Quiet
		}
		if !section.IsSet("show_hash") {
			repo.ShowHash = cfg.Global.ShowHash
		}
		if !section.IsSet("download_source") {
			repo.Source = cfg.Global.Source
		}
		if !section.IsSet("upgrade_only") {
			repo.UpgradeOnly = cfg.Global.UpgradeOnly
		}
		if !section.IsSet("disable_ssl") {
			repo.DisableSSL = cfg.Global.DisableSSL
		}
		if !section.IsSet("source") {
			repo.SourceType = cfg.Global.SourceType
		}
		if !section.IsSet("system") {
			repo.System = cfg.Global.System
		}
		if !section.IsSet("file") {
			repo.File = cfg.Global.File
		}
		if !section.IsSet("target") {
			repo.Target = cfg.Global.Target
		}
		cfg.Repositories[key] = repo
	}
	return cfg, nil
}

func warnStoredTokens(cfg *Config, output io.Writer) {
	github := cfg.Sources["github"]
	if isPlaintextToken(cfg.Global.GithubToken) && !cfg.Global.DisableTokenWarning && !github.DisableTokenWarning {
		_, _ = fmt.Fprintln(output, "Warning: global.github_token is stored in the config file as plaintext. Prefer a token environment variable or token file. To disable this warning, set global.disable_token_warning or sources.github.disable_token_warning to true.")
	}
	for name, source := range cfg.Sources {
		if isPlaintextToken(source.Token) && !cfg.Global.DisableTokenWarning && !source.DisableTokenWarning {
			_, _ = fmt.Fprintf(output, "Warning: sources.%s.token is stored in the config file as plaintext. Prefer one of sources.%s.token_env or a token file. To disable this warning, set global.disable_token_warning or sources.%s.disable_token_warning to true.\n", name, name, name)
		}
	}
}

func isPlaintextToken(token string) bool {
	return token != "" && !strings.HasPrefix(token, "@")
}

// Load reads and merges discovered config files in priority order.
func Load(explicitPath ...string) (*Config, error) {
	return load(os.Stderr, explicitPath...)
}

// LoadQuiet is Load without printing plaintext-token warnings.
func LoadQuiet(explicitPath ...string) (*Config, error) {
	return load(io.Discard, explicitPath...)
}

func load(warnings io.Writer, explicitPath ...string) (*Config, error) {
	homePath, _ := os.UserHomeDir()
	paths := candidatePaths(homePath)
	required := false
	if len(explicitPath) > 0 && explicitPath[0] != "" {
		paths = append([]string{explicitPath[0]}, paths...)
		required = true
	} else if custom := configuredPath(); custom != "" {
		paths = append([]string{custom}, paths...)
		required = true
	}

	type layer struct {
		path     string
		settings map[string]any
	}
	layers := []layer{}
	for index, p := range paths {
		v := viper.New()
		v.SetConfigFile(p)
		err := v.ReadInConfig()
		var notFound viper.ConfigFileNotFoundError
		if errors.Is(err, os.ErrNotExist) || errors.As(err, &notFound) {
			if index == 0 && required {
				return nil, fmt.Errorf("%s: %w", p, err)
			}
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("%s: %w", p, err)
		}
		layers = append(layers, layer{p, v.AllSettings()})
		if len(layers) == 1 && v.IsSet("global.config_merge") && !v.GetBool("global.config_merge") {
			break
		}
	}
	if len(layers) == 0 {
		return Default(), nil
	}
	merged := viper.New()
	for index := len(layers) - 1; index >= 0; index-- {
		if err := merged.MergeConfigMap(layers[index].settings); err != nil {
			return nil, fmt.Errorf("%s: %w", layers[index].path, err)
		}
	}
	return decodeConfig(merged, layers[0].path, warnings)
}

// SubstituteTemplateVars replaces {{.OS}} and {{.Arch}} in a string
// with the actual OS and architecture values based on the system parameter.
func SubstituteTemplateVars(filter string, system string) string {
	goos := runtime.GOOS
	goarch := runtime.GOARCH

	// If system is specified, parse it to extract OS and Arch
	if system != "" && system != "all" {
		parts := strings.Split(system, "/")
		if len(parts) >= 2 {
			goos = parts[0]
			goarch = parts[1]
		}
	}

	result := strings.ReplaceAll(filter, "{{.OS}}", goos)
	result = strings.ReplaceAll(result, "{{.Arch}}", goarch)
	return result
}

// SubstituteTemplateVarsSlice applies SubstituteTemplateVars to every entry in filters.
func SubstituteTemplateVarsSlice(filters []string, system string) []string {
	if len(filters) == 0 {
		return filters
	}
	result := make([]string, len(filters))
	for i, filter := range filters {
		result[i] = SubstituteTemplateVars(filter, system)
	}
	return result
}
