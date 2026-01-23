// Package config provides the global application configuration for MineWorker.
// This config is stored at ~/.mcworker/config.json and contains machine-level settings.
package config

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// Config represents the global application configuration (config.json).
// This is machine-scoped, not world-scoped.
type Config struct {
	Base    BaseConfig    `json:"base"`
	DNS     DNSConfig     `json:"dns,omitempty"`
	Storage StorageConfig `json:"storage,omitempty"`
	Session SessionConfig `json:"session,omitempty"`
}

// BaseConfig contains core application settings.
type BaseConfig struct {
	// WorldsDir is the default directory for storing worlds.
	// Defaults to ~/worlds if not specified.
	WorldsDir string `json:"worlds_dir"`

	// JavaDir is the directory for Java installations.
	// Defaults to ~/.mcworker/java if not specified.
	JavaDir string `json:"java_dir,omitempty"`

	// DefaultJavaVendor is the preferred Java vendor for new worlds.
	// Options: temurin, corretto, zulu, graalvm
	DefaultJavaVendor string `json:"default_java_vendor,omitempty"`

	// DefaultServerType is the preferred server type for new worlds.
	// Options: vanilla, paper, fabric, forge, neoforge, quilt
	DefaultServerType string `json:"default_server_type,omitempty"`

	// DefaultRAM is the default RAM allocation for new worlds.
	DefaultRAM RAMDefaults `json:"default_ram,omitempty"`
}

// RAMDefaults specifies default memory allocation.
type RAMDefaults struct {
	Min string `json:"min,omitempty"` // e.g., "2G"
	Max string `json:"max,omitempty"` // e.g., "6G"
}

// DNSConfig contains DNS/Cloudflare configuration.
type DNSConfig struct {
	// Provider is the DNS provider (currently only "cloudflare" supported).
	Provider string `json:"provider,omitempty"`

	// Cloudflare-specific settings
	Cloudflare *CloudflareConfig `json:"cloudflare,omitempty"`
}

// CloudflareConfig contains Cloudflare API configuration.
type CloudflareConfig struct {
	// APIToken is the Cloudflare API token with DNS edit permissions.
	APIToken string `json:"api_token,omitempty"`

	// ZoneID is the Cloudflare zone ID for the domain.
	ZoneID string `json:"zone_id,omitempty"`

	// BaseDomain is the base domain for DNS records (e.g., "example.com").
	BaseDomain string `json:"base_domain,omitempty"`

	// RecordType is the default DNS record type (A or AAAA).
	RecordType string `json:"record_type,omitempty"`

	// Proxied indicates whether to proxy traffic through Cloudflare.
	Proxied bool `json:"proxied,omitempty"`
}

// StorageConfig contains cloud storage provider configurations.
type StorageConfig struct {
	// PreferredProvider is the default storage provider for backups.
	// Options: local, gdrive, s3, dropbox
	PreferredProvider string `json:"preferred_provider,omitempty"`

	// PreferredLocation is the default backup location/path.
	PreferredLocation string `json:"preferred_location,omitempty"`

	// Local storage configuration
	Local *LocalStorageConfig `json:"local,omitempty"`

	// Google Drive configuration
	GDrive *GDriveConfig `json:"gdrive,omitempty"`

	// AWS S3 configuration
	S3 *S3Config `json:"s3,omitempty"`

	// Dropbox configuration
	Dropbox *DropboxConfig `json:"dropbox,omitempty"`
}

// LocalStorageConfig contains local backup settings.
type LocalStorageConfig struct {
	// BackupDir is the directory for local backups.
	BackupDir string `json:"backup_dir,omitempty"`

	// MaxBackups is the maximum number of backups to keep.
	MaxBackups int `json:"max_backups,omitempty"`
}

// GDriveConfig contains Google Drive configuration.
type GDriveConfig struct {
	// CredentialsFile is the path to the OAuth credentials JSON file.
	CredentialsFile string `json:"credentials_file,omitempty"`

	// TokenFile is the path to the OAuth token file.
	TokenFile string `json:"token_file,omitempty"`

	// FolderID is the Google Drive folder ID for backups.
	FolderID string `json:"folder_id,omitempty"`
}

// S3Config contains AWS S3 configuration.
type S3Config struct {
	// Bucket is the S3 bucket name.
	Bucket string `json:"bucket,omitempty"`

	// Region is the AWS region.
	Region string `json:"region,omitempty"`

	// AccessKeyID is the AWS access key ID.
	AccessKeyID string `json:"access_key_id,omitempty"`

	// SecretAccessKey is the AWS secret access key.
	SecretAccessKey string `json:"secret_access_key,omitempty"`

	// Endpoint is the S3-compatible endpoint (for MinIO, etc.).
	Endpoint string `json:"endpoint,omitempty"`

	// PathPrefix is the prefix path within the bucket.
	PathPrefix string `json:"path_prefix,omitempty"`
}

// DropboxConfig contains Dropbox configuration.
type DropboxConfig struct {
	// AccessToken is the Dropbox API access token.
	AccessToken string `json:"access_token,omitempty"`

	// RefreshToken is the Dropbox refresh token.
	RefreshToken string `json:"refresh_token,omitempty"`

	// AppKey is the Dropbox app key.
	AppKey string `json:"app_key,omitempty"`

	// AppSecret is the Dropbox app secret.
	AppSecret string `json:"app_secret,omitempty"`

	// BasePath is the base path within Dropbox for backups.
	BasePath string `json:"base_path,omitempty"`
}

// SessionConfig contains session manager configuration.
type SessionConfig struct {
	// PreferredManager is the preferred session manager (tmux or screen).
	PreferredManager string `json:"preferred_manager,omitempty"`

	// SessionPrefix is the prefix for session names.
	SessionPrefix string `json:"session_prefix,omitempty"`
}

// DefaultConfig returns a new Config with sensible defaults.
func DefaultConfig() *Config {
	homeDir, _ := os.UserHomeDir()

	return &Config{
		Base: BaseConfig{
			WorldsDir:         filepath.Join(homeDir, "worlds"),
			JavaDir:           filepath.Join(homeDir, ".mcworker", "java"),
			DefaultJavaVendor: "temurin",
			DefaultServerType: "paper",
			DefaultRAM: RAMDefaults{
				Min: "2G",
				Max: "4G",
			},
		},
		Storage: StorageConfig{
			PreferredProvider: "local",
		},
		Session: SessionConfig{
			PreferredManager: "tmux",
			SessionPrefix:    "mc-",
		},
	}
}

// Exists checks if the config file exists at the specified path.
func Exists(configPath string) bool {
	_, err := os.Stat(configPath)
	return err == nil
}

// Load reads the configuration from the specified path.
func Load(configPath string) (*Config, error) {
	data, err := os.ReadFile(configPath)
	if err != nil {
		if os.IsNotExist(err) {
			// Return default config if file doesn't exist
			return DefaultConfig(), nil
		}
		return nil, err
	}

	cfg := DefaultConfig()
	if err := json.Unmarshal(data, cfg); err != nil {
		return nil, err
	}

	return cfg, nil
}

// Save writes the configuration to the specified path.
func (c *Config) Save(configPath string) error {
	// Ensure parent directory exists
	dir := filepath.Dir(configPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(configPath, data, 0644)
}

// Validate checks the configuration for errors.
func (c *Config) Validate() []string {
	var errors []string

	// Validate base config
	if c.Base.WorldsDir == "" {
		errors = append(errors, "base.worlds_dir is required")
	}

	// Validate Cloudflare config if provider is set
	if c.DNS.Provider == "cloudflare" && c.DNS.Cloudflare != nil {
		if c.DNS.Cloudflare.APIToken == "" {
			errors = append(errors, "dns.cloudflare.api_token is required when using Cloudflare")
		}
		if c.DNS.Cloudflare.ZoneID == "" {
			errors = append(errors, "dns.cloudflare.zone_id is required when using Cloudflare")
		}
		if c.DNS.Cloudflare.BaseDomain == "" {
			errors = append(errors, "dns.cloudflare.base_domain is required when using Cloudflare")
		}
	}

	// Validate storage config based on preferred provider
	switch c.Storage.PreferredProvider {
	case "gdrive":
		if c.Storage.GDrive == nil || c.Storage.GDrive.CredentialsFile == "" {
			errors = append(errors, "storage.gdrive.credentials_file is required when using Google Drive")
		}
	case "s3":
		if c.Storage.S3 == nil {
			errors = append(errors, "storage.s3 configuration is required when using S3")
		} else {
			if c.Storage.S3.Bucket == "" {
				errors = append(errors, "storage.s3.bucket is required")
			}
			if c.Storage.S3.Region == "" {
				errors = append(errors, "storage.s3.region is required")
			}
		}
	case "dropbox":
		if c.Storage.Dropbox == nil || (c.Storage.Dropbox.AccessToken == "" && c.Storage.Dropbox.RefreshToken == "") {
			errors = append(errors, "storage.dropbox.access_token or refresh_token is required when using Dropbox")
		}
	}

	return errors
}

// IsConfigured returns true if the config has been set up.
func (c *Config) IsConfigured() bool {
	return c.Base.WorldsDir != ""
}

// HasDNSConfig returns true if DNS is configured.
func (c *Config) HasDNSConfig() bool {
	return c.DNS.Provider != "" && c.DNS.Cloudflare != nil && c.DNS.Cloudflare.APIToken != ""
}

// HasStorageConfig returns true if cloud storage is configured.
func (c *Config) HasStorageConfig() bool {
	switch c.Storage.PreferredProvider {
	case "gdrive":
		return c.Storage.GDrive != nil && c.Storage.GDrive.CredentialsFile != ""
	case "s3":
		return c.Storage.S3 != nil && c.Storage.S3.Bucket != ""
	case "dropbox":
		return c.Storage.Dropbox != nil && c.Storage.Dropbox.AccessToken != ""
	default:
		return c.Storage.PreferredProvider == "local"
	}
}
