package config

import (
	"fmt"
	"strings"
	"time"

	"github.com/nanoteck137/validate"
)

type ConfigOidcProvider struct {
	Id           string `mapstructure:"id"`
	Name         string `mapstructure:"name"`
	ClientId     string `mapstructure:"client_id"`
	ClientSecret string `mapstructure:"client_secret"`
	IssuerUrl    string `mapstructure:"issuer_url"`
	RedirectUrl  string `mapstructure:"redirect_url"`
}

func (c ConfigOidcProvider) Validate() error {
	return validate.ValidateStruct(&c,
		validate.Field(&c.Id, validate.Required),
		validate.Field(&c.Name, validate.Required),
		validate.Field(&c.ClientId, validate.Required),
		validate.Field(&c.ClientSecret, validate.Required),
		validate.Field(&c.IssuerUrl, validate.Required),
		validate.Field(&c.RedirectUrl, validate.Required),
	)
}

// ForgejoConfig points refinery at the Forgejo instance that hosts the
// repositories it builds.
type ForgejoConfig struct {
	BaseUrl string `mapstructure:"base_url"`
	Token   string `mapstructure:"token"`

	// Username allows listing a user's public repositories when no token is
	// configured.
	Username string `mapstructure:"username"`

	// WebhookSecret is optional. When set, inbound webhooks must carry a
	// matching X-Forgejo-Signature HMAC.
	WebhookSecret string `mapstructure:"webhook_secret"`

	// TagPollInterval is the fallback interval used when webhooks are not
	// configured or are missed.
	TagPollInterval string `mapstructure:"tag_poll_interval"`
}

func (c ForgejoConfig) Validate() error {
	if strings.TrimSpace(c.BaseUrl) == "" {
		return nil
	}

	if c.TagPollInterval != "" {
		interval, err := time.ParseDuration(c.TagPollInterval)
		if err != nil || interval <= 0 {
			return fmt.Errorf(
				"forgejo: invalid tag_poll_interval %q",
				c.TagPollInterval,
			)
		}
	}

	return nil
}

// BuildConfig holds the host-level defaults for build execution.
type BuildConfig struct {
	// WorkDir is where clone/build workspaces are created. Empty uses the
	// operating system temp directory.
	WorkDir string `mapstructure:"work_dir"`

	// NixTarget is the flake attribute that produces a docker archive.
	NixTarget string `mapstructure:"nix_target"`

	// MaxConcurrent bounds the number of builds that may run at once.
	MaxConcurrent int `mapstructure:"max_concurrent"`
}

func (c BuildConfig) Validate() error {
	if c.MaxConcurrent < 0 {
		return fmt.Errorf("build: max_concurrent must not be negative")
	}

	return nil
}

type Config struct {
	RunMigrations bool `mapstructure:"run_migrations"`

	ListenAddr string `mapstructure:"listen_addr"`

	BaseUrl string `mapstructure:"base_url"`

	DataDir string `mapstructure:"data_dir"`
	WebDir  string `mapstructure:"web"`

	JwtSecret string `mapstructure:"jwt_secret"`

	OidcProviders []ConfigOidcProvider `mapstructure:"oidc_providers"`

	NtfyBaseUrl string `mapstructure:"ntfy_base_url"`
	NtfyTopic   string `mapstructure:"ntfy_topic"`

	Forgejo ForgejoConfig `mapstructure:"forgejo"`
	Build   BuildConfig   `mapstructure:"build"`
}

func (c Config) Validate() error {
	err := validate.ValidateStruct(&c,
		validate.Field(&c.ListenAddr, validate.Required),
		validate.Field(&c.DataDir, validate.Required),
		validate.Field(&c.JwtSecret, validate.Required),

		validate.Field(&c.OidcProviders,
			validate.Required, validate.Length(1, 0)),
	)
	if err != nil {
		return err
	}

	for _, provider := range c.OidcProviders {
		err := provider.Validate()
		if err != nil {
			return err
		}
	}

	err = c.Forgejo.Validate()
	if err != nil {
		return err
	}

	err = c.Build.Validate()
	if err != nil {
		return err
	}

	return nil
}

func configDefaults() map[string]any {
	return map[string]any{
		"run_migrations": true,
		"listen_addr":    ":3000",
		"base_url":       "",
		"forgejo": map[string]any{
			"base_url":          "",
			"username":          "",
			"tag_poll_interval": "15m",
		},
		"build": map[string]any{
			"work_dir":       "",
			"nix_target":     ".#docker",
			"max_concurrent": 1,
		},
	}
}
