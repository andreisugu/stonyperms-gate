package stonyperms

import (
	"fmt"
	"math"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/pelletier/go-toml/v2"

	"github.com/andreisugu/stonyperms-gate/manager"
	"github.com/andreisugu/stonyperms-gate/storage"
)

const defaultConfigTemplate = `# =============================================================================
#                              StonyPerms
#         High-Performance Permissions Engine for Gate Minecraft Proxy
# =============================================================================

# Schema version. StonyPerms backs up and upgrades older configs on startup.
config_version = 5

# =============================================================================
# Proxy Integration
# =============================================================================
[proxy]
# Automatically inject StonyPerms into Gate's internal permission system
# (/server, /send, /glist, etc. and player checks).
apply_proxy_permissions = true

# Track the player's connected backend server as context (server=<name>).
apply_server_contexts = true

# =============================================================================
# Standalone Engine & Storage
# =============================================================================
[standalone]
# Storage backend: "json" (default flat-file), "sqlite", "mysql", "mariadb", or "postgresql".
storage_type = "json"

# Directory where flat-file JSON permissions, default SQLite DB, and exports are stored.
storage_dir = "config/stonyperms"

# Default group assigned to newly joined players if no group is assigned.
default_group = "default"

# Primary group calculation: "stored", "parents-by-weight", or "all-parents-by-weight".
primary_group_calculation = "stored"

# Enable automatic audit logging for all administrative commands.
audit_log = true

# Zero-knowledge E2E-encrypted ephemeral paste relay for /spg editor, /spg tree,
# /spg verbose paste, and short /spg applyedits p1_ codes when http_api is disabled.
# Encryption keys stay strictly inside the URL #fragment / command code (never sent to the relay).
# Set to "" / "disabled" / "none" / "off" to disable external paste requests completely
# and always use inline #data=sp1_... URLs. Must be https:// (or loopback http:// for testing).
web_paste_url = "https://stonyperms-paste.192015145.xyz"

# Relational SQL database settings (used when storage_type is sqlite/mysql/mariadb/postgresql).
# Passwords may also be provided via STONYPERMS_DB_PASSWORD or standalone.database.password_file.
[standalone.database]
file = ""                  # Optional override for sqlite; defaults to <storage_dir>/stonyperms.db
host = "127.0.0.1"
port = 0                   # 0 uses engine default (3306 for mysql/mariadb, 5432 for postgresql)
database = "stonyperms"
username = "stonyperms"
password = ""
password_file = ""
table_prefix = "stonyperms_"
ssl_mode = "prefer"        # disable | prefer | require | verify-ca | verify-full | skip-verify
max_pool_size = 10
min_idle = 5
max_lifetime_seconds = 1800
connect_timeout_seconds = 5

# Prefix / Suffix stacking spacers & deduplication
[standalone.stack]
prefix_enabled = false
prefix_start_spacer = ""
prefix_mid_spacer = " "
prefix_end_spacer = ""
suffix_enabled = false
suffix_start_spacer = ""
suffix_mid_spacer = " "
suffix_end_spacer = ""
deduplicate = true

# =============================================================================
# Scoped HTTP API & Live SSE (for Paper/Folia, Fabric/Quilt, NeoForge, Pumpkin)
# =============================================================================
# Disabled by default. Exposes read-only snapshots/checks, embedded StonyPermsWeb UI,
# and (when write_enabled = true with a distinct write token) scoped audited writes.
[http_api]
enabled = false
listen = "127.0.0.1:8737"

# Read-tier bearer token(s), newline-separated for zero-downtime rotation.
# Prefer token_file or STONYPERMS_API_TOKEN so secrets are not stored here.
token = ""
token_file = "config/stonyperms-api.token"

# Allow binding to a non-loopback address. Authentication is still required;
# use a private network (tailnet/WireGuard) and enable TLS.
allow_remote = false

# Optional TLS certificate and key. Both must be set to enable HTTPS.
tls_cert = ""
tls_key = ""

# Advisory snapshot cache lifetime returned to clients, in seconds.
snapshot_ttl_seconds = 30

# Write-tier endpoints (fail-closed by default). Requires distinct write token(s)
# via STONYPERMS_API_WRITE_TOKEN, http_api.write_token_file, or http_api.write_token.
write_enabled = false
write_token = ""
write_token_file = ""

# Per-IP token-bucket rate limits (requests/sec and burst).
rate_limit_per_sec = 60
rate_limit_burst = 120
write_rate_limit_per_sec = 15
write_rate_limit_burst = 30

# Server-Sent Events (/v1/events) for instant permission invalidation.
sse_enabled = true
sse_max_clients = 32

# Public origin used in /spg editor, /spg verbose paste, and /spg tree links.
# Leave empty to derive it from listen. Set this behind a reverse proxy or HTTPS termination.
# Example: editor_public_url = "https://perms.example.com"
editor_public_url = ""
`

// DatabaseConfig configures relational SQL backends (sqlite, mysql, mariadb, postgresql).
type DatabaseConfig struct {
	File                   string `toml:"file"`
	Host                   string `toml:"host"`
	Port                   int    `toml:"port"`
	Database               string `toml:"database"`
	Username               string `toml:"username"`
	Password               string `toml:"password"`
	PasswordFile           string `toml:"password_file"`
	TablePrefix            string `toml:"table_prefix"`
	SSLMode                string `toml:"ssl_mode"`
	MaxOpenConns           int    `toml:"max_open_conns"`
	MaxIdleConns           int    `toml:"max_idle_conns"`
	ConnMaxLifetimeSeconds int    `toml:"conn_max_lifetime_seconds"`
	ConnectTimeoutSeconds  int    `toml:"connect_timeout_seconds"`
}

// CurrentConfigVersion is bumped whenever new keys/sections need migration.
const CurrentConfigVersion = 5

type nestedProxySection struct {
	ApplyProxyPermissions *bool `toml:"apply_proxy_permissions"`
	ApplyGatePermissions  *bool `toml:"apply_gate_permissions"`
	ApplyServerContexts   *bool `toml:"apply_server_contexts"`
}

type nestedDatabaseSection struct {
	File                   *string `toml:"file"`
	Host                   *string `toml:"host"`
	Port                   *int    `toml:"port"`
	Database               *string `toml:"database"`
	Username               *string `toml:"username"`
	Password               *string `toml:"password"`
	PasswordFile           *string `toml:"password_file"`
	TablePrefix            *string `toml:"table_prefix"`
	SSLMode                *string `toml:"ssl_mode"`
	MaxPoolSize            *int    `toml:"max_pool_size"`
	MinIdle                *int    `toml:"min_idle"`
	MaxLifetimeSeconds     *int    `toml:"max_lifetime_seconds"`
	MaxOpenConns           *int    `toml:"max_open_conns"`
	MaxIdleConns           *int    `toml:"max_idle_conns"`
	ConnMaxLifetimeSeconds *int    `toml:"conn_max_lifetime_seconds"`
	ConnectTimeoutSeconds  *int    `toml:"connect_timeout_seconds"`
}

type nestedStackSection struct {
	PrefixEnabled      *bool   `toml:"prefix_enabled"`
	PrefixStartSpacer  *string `toml:"prefix_start_spacer"`
	PrefixMidSpacer    *string `toml:"prefix_mid_spacer"`
	PrefixMiddleSpacer *string `toml:"prefix_middle_spacer"`
	PrefixEndSpacer    *string `toml:"prefix_end_spacer"`
	SuffixEnabled      *bool   `toml:"suffix_enabled"`
	SuffixStartSpacer  *string `toml:"suffix_start_spacer"`
	SuffixMidSpacer    *string `toml:"suffix_mid_spacer"`
	SuffixMiddleSpacer *string `toml:"suffix_middle_spacer"`
	SuffixEndSpacer    *string `toml:"suffix_end_spacer"`
	Deduplicate        *bool   `toml:"deduplicate"`
}

type nestedStandaloneSection struct {
	StorageType             *string                `toml:"storage_type"`
	StorageDir              *string                `toml:"storage_dir"`
	DefaultGroup            *string                `toml:"default_group"`
	PrimaryGroupCalculation *string                `toml:"primary_group_calculation"`
	AuditLog                *bool                  `toml:"audit_log"`
	WebPasteURL             *string                `toml:"web_paste_url"`
	Database                *nestedDatabaseSection `toml:"database"`
	Stack                   *nestedStackSection    `toml:"stack"`
}

type nestedHTTPAPISection struct {
	Enabled              *bool    `toml:"enabled"`
	Listen               *string  `toml:"listen"`
	Token                *string  `toml:"token"`
	TokenFile            *string  `toml:"token_file"`
	AllowRemote          *bool    `toml:"allow_remote"`
	TLSCert              *string  `toml:"tls_cert"`
	TLSKey               *string  `toml:"tls_key"`
	SnapshotTTLSeconds   *int     `toml:"snapshot_ttl_seconds"`
	WriteEnabled         *bool    `toml:"write_enabled"`
	WriteToken           *string  `toml:"write_token"`
	WriteTokenFile       *string  `toml:"write_token_file"`
	RateLimitPerSec      *float64 `toml:"rate_limit_per_sec"`
	RateLimitBurst       *int     `toml:"rate_limit_burst"`
	WriteRateLimitPerSec *float64 `toml:"write_rate_limit_per_sec"`
	WriteRateLimitBurst  *int     `toml:"write_rate_limit_burst"`
	SSEEnabled           *bool    `toml:"sse_enabled"`
	SSEMaxClients        *int     `toml:"sse_max_clients"`
	EditorPublicURL      *string  `toml:"editor_public_url"`
}

type nestedConfigOverlay struct {
	Proxy      *nestedProxySection      `toml:"proxy"`
	Standalone *nestedStandaloneSection `toml:"standalone"`
	HTTPAPI    *nestedHTTPAPISection    `toml:"http_api"`
}

// Config represents the top-level StonyPerms configuration.
type Config struct {
	ConfigVersion           int            `toml:"config_version"`
	MigratedFrom            int            `toml:"-"`
	MigrationBackup         string         `toml:"-"`
	DefaultGroup            string         `toml:"default_group"`
	PrimaryGroupCalculation string         `toml:"primary_group_calculation"`
	StorageType             string         `toml:"storage_type"`
	StorageDir              string         `toml:"storage_dir"`
	Database                DatabaseConfig `toml:"database"`
	ApplyGatePermissions    bool           `toml:"apply_gate_permissions"`
	ApplyServerContexts     bool           `toml:"apply_server_contexts"`
	EnableAuditLog          bool           `toml:"enable_audit_log"`
	WebPasteURL             string         `toml:"web_paste_url"`

	APIEnabled              bool    `toml:"api_enabled"`
	APIListen               string  `toml:"api_listen"`
	APIToken                string  `toml:"api_token"`
	APITokenFile            string  `toml:"api_token_file"`
	APIAllowRemote          bool    `toml:"api_allow_remote"`
	APITLSCert              string  `toml:"api_tls_cert"`
	APITLSKey               string  `toml:"api_tls_key"`
	APISnapshotTTLSeconds   int     `toml:"api_snapshot_ttl_seconds"`
	APIWriteEnabled         bool    `toml:"api_write_enabled"`
	APIWriteToken           string  `toml:"api_write_token"`
	APIWriteTokenFile       string  `toml:"api_write_token_file"`
	APIRateLimitPerSec      float64 `toml:"api_rate_limit_per_sec"`
	APIRateLimitBurst       int     `toml:"api_rate_limit_burst"`
	APIWriteRateLimitPerSec float64 `toml:"api_write_rate_limit_per_sec"`
	APIWriteRateLimitBurst  int     `toml:"api_write_rate_limit_burst"`
	APISSEEnabled           bool    `toml:"api_sse_enabled"`
	APISSEMaxClients        int     `toml:"api_sse_max_clients"`
	APIEditorPublicURL      string  `toml:"api_editor_public_url"`

	PrefixStacking     bool   `toml:"prefix_stacking"`
	PrefixStartSpacer  string `toml:"prefix_start_spacer"`
	PrefixMiddleSpacer string `toml:"prefix_middle_spacer"`
	PrefixEndSpacer    string `toml:"prefix_end_spacer"`
	SuffixStacking     bool   `toml:"suffix_stacking"`
	SuffixStartSpacer  string `toml:"suffix_start_spacer"`
	SuffixMiddleSpacer string `toml:"suffix_middle_spacer"`
	SuffixEndSpacer    string `toml:"suffix_end_spacer"`
	StackDeduplicate   bool   `toml:"stack_deduplicate"`
}

func defaultConfig() *Config {
	return &Config{
		ConfigVersion:           CurrentConfigVersion,
		DefaultGroup:            "default",
		PrimaryGroupCalculation: "stored",
		StorageType:             "json",
		StorageDir:              "config/stonyperms",
		Database: DatabaseConfig{
			Host:                   "127.0.0.1",
			Database:               "stonyperms",
			Username:               "stonyperms",
			TablePrefix:            "stonyperms_",
			SSLMode:                "prefer",
			MaxOpenConns:           10,
			MaxIdleConns:           5,
			ConnMaxLifetimeSeconds: 1800,
			ConnectTimeoutSeconds:  5,
		},
		ApplyGatePermissions:    true,
		ApplyServerContexts:     true,
		EnableAuditLog:          true,
		WebPasteURL:             manager.DefaultPublicPasteURL,
		APIListen:               "127.0.0.1:8737",
		APITokenFile:            "config/stonyperms-api.token",
		APISnapshotTTLSeconds:   30,
		APIWriteEnabled:         false,
		APIRateLimitPerSec:      60,
		APIRateLimitBurst:       120,
		APIWriteRateLimitPerSec: 15,
		APIWriteRateLimitBurst:  30,
		APISSEEnabled:           true,
		APISSEMaxClients:        32,
		StackDeduplicate:        true,
		PrefixMiddleSpacer:      " ",
		SuffixMiddleSpacer:      " ",
	}
}

// LoadConfig loads the config from filePath or writes default configuration if missing.
func LoadConfig(filePath string) (*Config, error) {
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		_ = os.MkdirAll(filepath.Dir(filePath), 0o755)
		_ = os.WriteFile(filePath, []byte(defaultConfigTemplate), 0o644)
	}

	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, err
	}

	cfg, err := decodeConfig(data)
	if err != nil {
		return nil, err
	}
	if cfg.ConfigVersion < CurrentConfigVersion {
		oldVersion := cfg.ConfigVersion
		backup, migrateErr := migrateConfigFile(filePath, oldVersion)
		if migrateErr != nil {
			return nil, migrateErr
		}
		data, err = os.ReadFile(filePath)
		if err != nil {
			return nil, err
		}
		cfg, err = decodeConfig(data)
		if err != nil {
			return nil, err
		}
		cfg.MigratedFrom = oldVersion
		cfg.MigrationBackup = backup
	}
	return cfg, nil
}

func decodeConfig(data []byte) (*Config, error) {
	cfg := defaultConfig()
	// Missing config_version must read as 0 so old files trigger migration.
	cfg.ConfigVersion = 0
	if err := toml.Unmarshal(data, cfg); err != nil {
		return nil, err
	}
	var overlay nestedConfigOverlay
	if err := toml.Unmarshal(data, &overlay); err != nil {
		return nil, err
	}
	applyNestedOverlay(cfg, &overlay)
	editorURL, err := normalizeEditorPublicURL(cfg.APIEditorPublicURL)
	if err != nil {
		return nil, err
	}
	cfg.APIEditorPublicURL = editorURL
	pasteURL, err := manager.NormalizePasteURL(cfg.WebPasteURL)
	if err != nil {
		return nil, err
	}
	cfg.WebPasteURL = pasteURL
	primaryCalc, err := normalizePrimaryGroupCalculation(cfg.PrimaryGroupCalculation)
	if err != nil {
		return nil, err
	}
	cfg.PrimaryGroupCalculation = primaryCalc
	storageType, err := storage.NormalizeStorageType(cfg.StorageType)
	if err != nil {
		return nil, err
	}
	cfg.StorageType = storageType
	if cfg.Database.TablePrefix == "" {
		cfg.Database.TablePrefix = "stonyperms_"
	}
	if err := storage.ValidateTablePrefix(cfg.Database.TablePrefix); err != nil {
		return nil, err
	}
	if cfg.Database.Port < 0 || cfg.Database.Port > 65535 {
		return nil, fmt.Errorf("database.port must be between 0 and 65535, got %d", cfg.Database.Port)
	}
	if strings.TrimSpace(cfg.DefaultGroup) == "" {
		cfg.DefaultGroup = "default"
	} else {
		cfg.DefaultGroup = strings.ToLower(strings.TrimSpace(cfg.DefaultGroup))
	}
	if strings.TrimSpace(cfg.StorageDir) == "" {
		cfg.StorageDir = "config/stonyperms"
	}
	if math.IsNaN(cfg.APIRateLimitPerSec) || math.IsInf(cfg.APIRateLimitPerSec, 0) {
		return nil, fmt.Errorf("api_rate_limit_per_sec must be a finite number")
	}
	if math.IsNaN(cfg.APIWriteRateLimitPerSec) || math.IsInf(cfg.APIWriteRateLimitPerSec, 0) {
		return nil, fmt.Errorf("api_write_rate_limit_per_sec must be a finite number")
	}
	const maxSnapshotTTLSeconds = int64(math.MaxInt64 / int64(time.Second))
	if cfg.APISnapshotTTLSeconds < 0 || int64(cfg.APISnapshotTTLSeconds) > maxSnapshotTTLSeconds {
		return nil, fmt.Errorf("api_snapshot_ttl_seconds must be between 0 and %d", maxSnapshotTTLSeconds)
	}
	return cfg, nil
}

func applyNestedOverlay(cfg *Config, ov *nestedConfigOverlay) {
	if ov == nil {
		return
	}
	if p := ov.Proxy; p != nil {
		if p.ApplyGatePermissions != nil {
			cfg.ApplyGatePermissions = *p.ApplyGatePermissions
		}
		if p.ApplyProxyPermissions != nil {
			cfg.ApplyGatePermissions = *p.ApplyProxyPermissions
		}
		if p.ApplyServerContexts != nil {
			cfg.ApplyServerContexts = *p.ApplyServerContexts
		}
	}
	if st := ov.Standalone; st != nil {
		if st.StorageType != nil {
			cfg.StorageType = *st.StorageType
		}
		if st.StorageDir != nil {
			cfg.StorageDir = *st.StorageDir
		}
		if st.DefaultGroup != nil {
			cfg.DefaultGroup = *st.DefaultGroup
		}
		if st.PrimaryGroupCalculation != nil {
			cfg.PrimaryGroupCalculation = *st.PrimaryGroupCalculation
		}
		if st.AuditLog != nil {
			cfg.EnableAuditLog = *st.AuditLog
		}
		if st.WebPasteURL != nil {
			cfg.WebPasteURL = *st.WebPasteURL
		}
		if db := st.Database; db != nil {
			if db.File != nil {
				cfg.Database.File = *db.File
			}
			if db.Host != nil {
				cfg.Database.Host = *db.Host
			}
			if db.Port != nil {
				cfg.Database.Port = *db.Port
			}
			if db.Database != nil {
				cfg.Database.Database = *db.Database
			}
			if db.Username != nil {
				cfg.Database.Username = *db.Username
			}
			if db.Password != nil {
				cfg.Database.Password = *db.Password
			}
			if db.PasswordFile != nil {
				cfg.Database.PasswordFile = *db.PasswordFile
			}
			if db.TablePrefix != nil {
				cfg.Database.TablePrefix = *db.TablePrefix
			}
			if db.SSLMode != nil {
				cfg.Database.SSLMode = *db.SSLMode
			}
			if db.MaxOpenConns != nil {
				cfg.Database.MaxOpenConns = *db.MaxOpenConns
			}
			if db.MaxPoolSize != nil {
				cfg.Database.MaxOpenConns = *db.MaxPoolSize
			}
			if db.MaxIdleConns != nil {
				cfg.Database.MaxIdleConns = *db.MaxIdleConns
			}
			if db.MinIdle != nil {
				cfg.Database.MaxIdleConns = *db.MinIdle
			}
			if db.ConnMaxLifetimeSeconds != nil {
				cfg.Database.ConnMaxLifetimeSeconds = *db.ConnMaxLifetimeSeconds
			}
			if db.MaxLifetimeSeconds != nil {
				cfg.Database.ConnMaxLifetimeSeconds = *db.MaxLifetimeSeconds
			}
			if db.ConnectTimeoutSeconds != nil {
				cfg.Database.ConnectTimeoutSeconds = *db.ConnectTimeoutSeconds
			}
		}
		if sk := st.Stack; sk != nil {
			if sk.PrefixEnabled != nil {
				cfg.PrefixStacking = *sk.PrefixEnabled
			}
			if sk.PrefixStartSpacer != nil {
				cfg.PrefixStartSpacer = *sk.PrefixStartSpacer
			}
			if sk.PrefixMiddleSpacer != nil {
				cfg.PrefixMiddleSpacer = *sk.PrefixMiddleSpacer
			}
			if sk.PrefixMidSpacer != nil {
				cfg.PrefixMiddleSpacer = *sk.PrefixMidSpacer
			}
			if sk.PrefixEndSpacer != nil {
				cfg.PrefixEndSpacer = *sk.PrefixEndSpacer
			}
			if sk.SuffixEnabled != nil {
				cfg.SuffixStacking = *sk.SuffixEnabled
			}
			if sk.SuffixStartSpacer != nil {
				cfg.SuffixStartSpacer = *sk.SuffixStartSpacer
			}
			if sk.SuffixMiddleSpacer != nil {
				cfg.SuffixMiddleSpacer = *sk.SuffixMiddleSpacer
			}
			if sk.SuffixMidSpacer != nil {
				cfg.SuffixMiddleSpacer = *sk.SuffixMidSpacer
			}
			if sk.SuffixEndSpacer != nil {
				cfg.SuffixEndSpacer = *sk.SuffixEndSpacer
			}
			if sk.Deduplicate != nil {
				cfg.StackDeduplicate = *sk.Deduplicate
			}
		}
	}
	if api := ov.HTTPAPI; api != nil {
		if api.Enabled != nil {
			cfg.APIEnabled = *api.Enabled
		}
		if api.Listen != nil {
			cfg.APIListen = *api.Listen
		}
		if api.Token != nil {
			cfg.APIToken = *api.Token
		}
		if api.TokenFile != nil {
			cfg.APITokenFile = *api.TokenFile
		}
		if api.AllowRemote != nil {
			cfg.APIAllowRemote = *api.AllowRemote
		}
		if api.TLSCert != nil {
			cfg.APITLSCert = *api.TLSCert
		}
		if api.TLSKey != nil {
			cfg.APITLSKey = *api.TLSKey
		}
		if api.SnapshotTTLSeconds != nil {
			cfg.APISnapshotTTLSeconds = *api.SnapshotTTLSeconds
		}
		if api.WriteEnabled != nil {
			cfg.APIWriteEnabled = *api.WriteEnabled
		}
		if api.WriteToken != nil {
			cfg.APIWriteToken = *api.WriteToken
		}
		if api.WriteTokenFile != nil {
			cfg.APIWriteTokenFile = *api.WriteTokenFile
		}
		if api.RateLimitPerSec != nil {
			cfg.APIRateLimitPerSec = *api.RateLimitPerSec
		}
		if api.RateLimitBurst != nil {
			cfg.APIRateLimitBurst = *api.RateLimitBurst
		}
		if api.WriteRateLimitPerSec != nil {
			cfg.APIWriteRateLimitPerSec = *api.WriteRateLimitPerSec
		}
		if api.WriteRateLimitBurst != nil {
			cfg.APIWriteRateLimitBurst = *api.WriteRateLimitBurst
		}
		if api.SSEEnabled != nil {
			cfg.APISSEEnabled = *api.SSEEnabled
		}
		if api.SSEMaxClients != nil {
			cfg.APISSEMaxClients = *api.SSEMaxClients
		}
		if api.EditorPublicURL != nil {
			cfg.APIEditorPublicURL = *api.EditorPublicURL
		}
	}
}

func renderCanonicalConfig(cfg *Config, migratedFrom int) string {
	var b strings.Builder
	b.WriteString("# =============================================================================\n")
	b.WriteString("#                              StonyPerms\n")
	b.WriteString("#         High-Performance Permissions Engine for Gate Minecraft Proxy\n")
	b.WriteString("# =============================================================================\n")
	if migratedFrom >= 0 {
		fmt.Fprintf(&b, "# --- migrated by StonyPerms from schema v%d to v%d ---\n", migratedFrom, CurrentConfigVersion)
	}
	fmt.Fprintf(&b, "\nconfig_version = %d\n\n", CurrentConfigVersion)

	b.WriteString("[proxy]\n")
	fmt.Fprintf(&b, "apply_proxy_permissions = %t\n", cfg.ApplyGatePermissions)
	fmt.Fprintf(&b, "apply_server_contexts = %t\n\n", cfg.ApplyServerContexts)

	b.WriteString("[standalone]\n")
	fmt.Fprintf(&b, "storage_type = %q\n", cfg.StorageType)
	fmt.Fprintf(&b, "storage_dir = %q\n", cfg.StorageDir)
	fmt.Fprintf(&b, "default_group = %q\n", cfg.DefaultGroup)
	fmt.Fprintf(&b, "primary_group_calculation = %q\n", cfg.PrimaryGroupCalculation)
	fmt.Fprintf(&b, "audit_log = %t\n", cfg.EnableAuditLog)
	fmt.Fprintf(&b, "web_paste_url = %q\n\n", cfg.WebPasteURL)

	b.WriteString("[standalone.database]\n")
	fmt.Fprintf(&b, "file = %q\n", cfg.Database.File)
	fmt.Fprintf(&b, "host = %q\n", cfg.Database.Host)
	fmt.Fprintf(&b, "port = %d\n", cfg.Database.Port)
	fmt.Fprintf(&b, "database = %q\n", cfg.Database.Database)
	fmt.Fprintf(&b, "username = %q\n", cfg.Database.Username)
	fmt.Fprintf(&b, "password = %q\n", cfg.Database.Password)
	fmt.Fprintf(&b, "password_file = %q\n", cfg.Database.PasswordFile)
	fmt.Fprintf(&b, "table_prefix = %q\n", cfg.Database.TablePrefix)
	fmt.Fprintf(&b, "ssl_mode = %q\n", cfg.Database.SSLMode)
	fmt.Fprintf(&b, "max_pool_size = %d\n", cfg.Database.MaxOpenConns)
	fmt.Fprintf(&b, "min_idle = %d\n", cfg.Database.MaxIdleConns)
	fmt.Fprintf(&b, "max_lifetime_seconds = %d\n", cfg.Database.ConnMaxLifetimeSeconds)
	fmt.Fprintf(&b, "connect_timeout_seconds = %d\n\n", cfg.Database.ConnectTimeoutSeconds)

	b.WriteString("[standalone.stack]\n")
	fmt.Fprintf(&b, "prefix_enabled = %t\n", cfg.PrefixStacking)
	fmt.Fprintf(&b, "prefix_start_spacer = %q\n", cfg.PrefixStartSpacer)
	fmt.Fprintf(&b, "prefix_mid_spacer = %q\n", cfg.PrefixMiddleSpacer)
	fmt.Fprintf(&b, "prefix_end_spacer = %q\n", cfg.PrefixEndSpacer)
	fmt.Fprintf(&b, "suffix_enabled = %t\n", cfg.SuffixStacking)
	fmt.Fprintf(&b, "suffix_start_spacer = %q\n", cfg.SuffixStartSpacer)
	fmt.Fprintf(&b, "suffix_mid_spacer = %q\n", cfg.SuffixMiddleSpacer)
	fmt.Fprintf(&b, "suffix_end_spacer = %q\n", cfg.SuffixEndSpacer)
	fmt.Fprintf(&b, "deduplicate = %t\n\n", cfg.StackDeduplicate)

	b.WriteString("[http_api]\n")
	fmt.Fprintf(&b, "enabled = %t\n", cfg.APIEnabled)
	fmt.Fprintf(&b, "listen = %q\n", cfg.APIListen)
	fmt.Fprintf(&b, "token = %q\n", cfg.APIToken)
	fmt.Fprintf(&b, "token_file = %q\n", cfg.APITokenFile)
	fmt.Fprintf(&b, "allow_remote = %t\n", cfg.APIAllowRemote)
	fmt.Fprintf(&b, "tls_cert = %q\n", cfg.APITLSCert)
	fmt.Fprintf(&b, "tls_key = %q\n", cfg.APITLSKey)
	fmt.Fprintf(&b, "snapshot_ttl_seconds = %d\n", cfg.APISnapshotTTLSeconds)
	fmt.Fprintf(&b, "write_enabled = %t\n", cfg.APIWriteEnabled)
	fmt.Fprintf(&b, "write_token = %q\n", cfg.APIWriteToken)
	fmt.Fprintf(&b, "write_token_file = %q\n", cfg.APIWriteTokenFile)
	fmt.Fprintf(&b, "rate_limit_per_sec = %g\n", cfg.APIRateLimitPerSec)
	fmt.Fprintf(&b, "rate_limit_burst = %d\n", cfg.APIRateLimitBurst)
	fmt.Fprintf(&b, "write_rate_limit_per_sec = %g\n", cfg.APIWriteRateLimitPerSec)
	fmt.Fprintf(&b, "write_rate_limit_burst = %d\n", cfg.APIWriteRateLimitBurst)
	fmt.Fprintf(&b, "sse_enabled = %t\n", cfg.APISSEEnabled)
	fmt.Fprintf(&b, "sse_max_clients = %d\n", cfg.APISSEMaxClients)
	fmt.Fprintf(&b, "editor_public_url = %q\n", cfg.APIEditorPublicURL)
	return b.String()
}

// migrateConfigFile backs up an older config and rewrites it to the canonical v5
// nested TOML structure while preserving every configured value.
func migrateConfigFile(filePath string, oldVersion int) (string, error) {
	raw, err := os.ReadFile(filePath)
	if err != nil {
		return "", err
	}
	cfg, err := decodeConfig(raw)
	if err != nil {
		return "", err
	}
	backup := fmt.Sprintf("%s.bak-v%d-%s", filePath, oldVersion, time.Now().UTC().Format("20060102-150405"))
	if err := os.WriteFile(backup, raw, 0o600); err != nil {
		return "", err
	}

	text := renderCanonicalConfig(cfg, oldVersion)
	tmp := filePath + ".tmp"
	if err := os.WriteFile(tmp, []byte(text), 0o600); err != nil {
		return "", err
	}
	if err := os.Rename(tmp, filePath); err != nil {
		_ = os.Remove(tmp)
		return "", err
	}
	return backup, nil
}

func normalizeEditorPublicURL(raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", nil
	}
	parsed, err := url.Parse(trimmed)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
		return "", fmt.Errorf("api_editor_public_url must be an absolute http(s) URL")
	}
	if parsed.RawQuery != "" || parsed.Fragment != "" {
		return "", fmt.Errorf("api_editor_public_url must not contain a query or fragment")
	}
	return strings.TrimRight(trimmed, "/"), nil
}

func normalizePrimaryGroupCalculation(raw string) (string, error) {
	clean := strings.ToLower(strings.TrimSpace(raw))
	if clean == "" {
		return "stored", nil
	}
	switch clean {
	case "stored", "parents-by-weight", "all-parents-by-weight":
		return clean, nil
	default:
		return "", fmt.Errorf("primary_group_calculation must be stored, parents-by-weight, or all-parents-by-weight")
	}
}
