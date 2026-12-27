package stonyperms

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/go-logr/logr"

	"github.com/andreisugu/stonyperms-gate/api"
	"github.com/andreisugu/stonyperms-gate/manager"
	"github.com/andreisugu/stonyperms-gate/storage"
)

func TestLoadConfigDefaultsAndNewFields(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "stonyperms.toml")

	// Missing file writes template and parses safe fail-closed defaults.
	cfg, err := LoadConfig(cfgPath)
	if err != nil {
		t.Fatalf("load default config: %v", err)
	}
	if cfg.APIEnabled || cfg.APIWriteEnabled {
		t.Fatalf("expected api_enabled=false and api_write_enabled=false by default, got enabled=%v write=%v", cfg.APIEnabled, cfg.APIWriteEnabled)
	}
	if cfg.APIRateLimitPerSec != 60 || cfg.APIRateLimitBurst != 120 {
		t.Fatalf("unexpected read rate limit defaults: %v / %d", cfg.APIRateLimitPerSec, cfg.APIRateLimitBurst)
	}
	if cfg.APIWriteRateLimitPerSec != 15 || cfg.APIWriteRateLimitBurst != 30 {
		t.Fatalf("unexpected write rate limit defaults: %v / %d", cfg.APIWriteRateLimitPerSec, cfg.APIWriteRateLimitBurst)
	}
	if !cfg.APISSEEnabled || cfg.APISSEMaxClients != 32 {
		t.Fatalf("unexpected SSE defaults: enabled=%v max=%d", cfg.APISSEEnabled, cfg.APISSEMaxClients)
	}
	if cfg.PrefixMiddleSpacer != " " || cfg.SuffixMiddleSpacer != " " {
		t.Fatalf("unexpected mid spacer defaults: prefix=%q suffix=%q", cfg.PrefixMiddleSpacer, cfg.SuffixMiddleSpacer)
	}

	custom := `
api_enabled = true
api_write_enabled = true
api_rate_limit_per_sec = 90
api_rate_limit_burst = 180
api_write_rate_limit_per_sec = 20
api_write_rate_limit_burst = 40
api_sse_enabled = false
api_sse_max_clients = 12
`
	if err := os.WriteFile(cfgPath, []byte(custom), 0o600); err != nil {
		t.Fatalf("write custom config: %v", err)
	}
	cfg, err = LoadConfig(cfgPath)
	if err != nil {
		t.Fatalf("load custom config: %v", err)
	}
	if !cfg.APIEnabled || !cfg.APIWriteEnabled || cfg.APISSEEnabled {
		t.Fatalf("unexpected custom flags: %+v", cfg)
	}
	if cfg.APIRateLimitPerSec != 90 || cfg.APIRateLimitBurst != 180 || cfg.APIWriteRateLimitPerSec != 20 || cfg.APIWriteRateLimitBurst != 40 || cfg.APISSEMaxClients != 12 {
		t.Fatalf("unexpected custom limits: %+v", cfg)
	}
}

func TestBuildAPIOptionsFailClosedOnMissingOrOverlappingWriteToken(t *testing.T) {
	t.Setenv("STONYPERMS_API_TOKEN", "")
	t.Setenv("STONYPERMS_API_WRITE_TOKEN", "")

	cfg := defaultConfig()
	cfg.APIEnabled = true
	cfg.APIToken = "read-token-0123456789abcdef"
	cfg.APITokenFile = ""
	cfg.APIWriteEnabled = true
	cfg.APIWriteTokenFile = filepath.Join(t.TempDir(), "missing-write.token")

	// Missing write token must fail closed (WriteEnabled=false), never reusing read token.
	opts, err := buildAPIOptions(cfg, logr.Discard())
	if err != nil {
		t.Fatalf("buildAPIOptions unexpected error: %v", err)
	}
	if opts.WriteEnabled || len(opts.WriteTokens) != 0 {
		t.Fatalf("expected writes disabled when write token fails to load, got %+v", opts)
	}

	// Overlapping read & write token must cause api.New to refuse startup.
	cfg.APIWriteTokenFile = ""
	cfg.APIWriteToken = cfg.APIToken
	opts, err = buildAPIOptions(cfg, logr.Discard())
	if err != nil {
		t.Fatalf("buildAPIOptions with inline write token error: %v", err)
	}
	store, _ := storage.NewJSONStorage(filepath.Join(t.TempDir(), "stonyperms"))
	mgr, err := manager.New(store)
	if err != nil {
		t.Fatalf("new manager: %v", err)
	}
	defer mgr.Close()

	if _, err := api.New(mgr, opts); err == nil {
		t.Fatal("expected api.New to refuse startup when read and write tokens overlap")
	}
}

func TestLoadConfigDatabaseAndValidation(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "sp.toml")

	dbToml := `
storage_type = "postgres"
storage_dir = "config/sp"

[database]
host = "pg.internal"
port = 5432
database = "perms"
username = "sp"
table_prefix = "sp_prod_"
ssl_mode = "require"
max_open_conns = 16
`
	if err := os.WriteFile(cfgPath, []byte(dbToml), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg, err := LoadConfig(cfgPath)
	if err != nil {
		t.Fatalf("LoadConfig postgres: %v", err)
	}
	if cfg.StorageType != "postgresql" || cfg.Database.Host != "pg.internal" || cfg.Database.TablePrefix != "sp_prod_" || cfg.Database.MaxOpenConns != 16 {
		t.Fatalf("unexpected database config: %+v", cfg)
	}

	if err := os.WriteFile(cfgPath, []byte(`storage_type = "invalid"`), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadConfig(cfgPath); err == nil {
		t.Fatal("expected error for invalid storage_type")
	}

	if err := os.WriteFile(cfgPath, []byte("storage_type = \"sqlite\"\n[database]\ntable_prefix = \"bad-prefix!\""), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadConfig(cfgPath); err == nil {
		t.Fatal("expected error for invalid database.table_prefix")
	}
}

func TestLoadConfigAllOptionsAndScrewups(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "exhaustive.toml")

	// 1. Every valid option round-trips cleanly.
	full := `
config_version = 4
default_group = "Member"
primary_group_calculation = "all-parents-by-weight"
storage_type = "sqlite3"
storage_dir = "custom/dir"
apply_gate_permissions = false
apply_server_contexts = false
enable_audit_log = false
api_enabled = true
api_listen = "127.0.0.1:8744"
api_token = "read-token-0123456789abcdef"
api_token_file = ""
api_allow_remote = true
api_snapshot_ttl_seconds = 60
api_write_enabled = true
api_write_token = "write-token-fedcba9876543210"
api_write_token_file = ""
api_rate_limit_per_sec = -1
api_rate_limit_burst = 50
api_write_rate_limit_per_sec = 10.5
api_write_rate_limit_burst = 20
api_sse_enabled = false
api_sse_max_clients = 8
api_editor_public_url = "https://perms.example.com///"
prefix_stacking = true
prefix_start_spacer = "["
prefix_middle_spacer = "|"
prefix_end_spacer = "] "
suffix_stacking = true
suffix_start_spacer = " ("
suffix_middle_spacer = ","
suffix_end_spacer = ")"
stack_deduplicate = false

[database]
file = "custom.db"
host = "127.0.0.1"
port = 5432
database = "sp"
username = "spuser"
table_prefix = "sp_"
ssl_mode = "require"
max_open_conns = 25
max_idle_conns = 5
conn_max_lifetime_seconds = 900
connect_timeout_seconds = 10
`
	if err := os.WriteFile(cfgPath, []byte(full), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg, err := LoadConfig(cfgPath)
	if err != nil {
		t.Fatalf("LoadConfig full: %v", err)
	}
	if cfg.DefaultGroup != "member" || cfg.PrimaryGroupCalculation != "all-parents-by-weight" || cfg.StorageType != "sqlite" {
		t.Fatalf("unexpected normalized fields: %+v", cfg)
	}
	if cfg.ApplyGatePermissions || cfg.ApplyServerContexts || cfg.EnableAuditLog || cfg.StackDeduplicate {
		t.Fatalf("expected false toggles to stick: %+v", cfg)
	}
	if !cfg.PrefixStacking || cfg.PrefixMiddleSpacer != "|" || !cfg.SuffixStacking || cfg.SuffixEndSpacer != ")" {
		t.Fatalf("unexpected stacking config: %+v", cfg)
	}
	if cfg.APIEditorPublicURL != "https://perms.example.com" || cfg.APISnapshotTTLSeconds != 60 || cfg.APIRateLimitPerSec != -1 {
		t.Fatalf("unexpected API fields: %+v", cfg)
	}

	// 2. Blank default_group and storage_dir fall back safely.
	blankFallbacks := "config_version = 4\ndefault_group = \"   \"\nstorage_dir = \"\"\n"
	if err := os.WriteFile(cfgPath, []byte(blankFallbacks), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg, err = LoadConfig(cfgPath)
	if err != nil {
		t.Fatalf("LoadConfig blank fallbacks: %v", err)
	}
	if cfg.DefaultGroup != "default" || cfg.StorageDir != "config/stonyperms" {
		t.Fatalf("expected safe fallbacks, got default_group=%q storage_dir=%q", cfg.DefaultGroup, cfg.StorageDir)
	}

	// 3. Exhaustive broken & misconfigured TOML cases must all return errors cleanly.
	badConfigs := map[string]string{
		"malformed_toml":       `config_version = 4` + "\n" + `storage_type = "unterminated`,
		"wrong_type_version":   `config_version = "four"`,
		"wrong_type_bool":      `config_version = 4` + "\n" + `api_enabled = "yes"`,
		"wrong_type_port":      "config_version = 4\n[database]\nport = \"5432\"\n",
		"bad_storage_type":     `config_version = 4` + "\n" + `storage_type = "oracle"`,
		"bad_primary_calc":     `config_version = 4` + "\n" + `primary_group_calculation = "parents_by_weight"`,
		"negative_db_port":     "config_version = 4\n[database]\nport = -1\n",
		"overflow_db_port":     "config_version = 4\n[database]\nport = 70000\n",
		"sqli_table_prefix":    "config_version = 4\n[database]\ntable_prefix = \"sp_; DROP TABLE users;\"\n",
		"bad_editor_url_ftp":   `config_version = 4` + "\n" + `api_editor_public_url = "ftp://example.com"`,
		"bad_editor_url_xss":   `config_version = 4` + "\n" + `api_editor_public_url = "javascript:alert(1)"`,
		"bad_editor_url_query": `config_version = 4` + "\n" + `api_editor_public_url = "https://example.com?leak=1"`,
		"bad_editor_url_frag":  `config_version = 4` + "\n" + `api_editor_public_url = "https://example.com#frag"`,
		"negative_ttl":         `config_version = 4` + "\n" + `api_snapshot_ttl_seconds = -5`,
		"overflow_ttl":         `config_version = 4` + "\n" + `api_snapshot_ttl_seconds = 9223372037`,
		"nan_rate_limit":       `config_version = 4` + "\n" + `api_rate_limit_per_sec = nan`,
		"inf_write_rate_limit": `config_version = 4` + "\n" + `api_write_rate_limit_per_sec = inf`,
	}
	for name, body := range badConfigs {
		t.Run(name, func(t *testing.T) {
			p := filepath.Join(t.TempDir(), name+".toml")
			if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
				t.Fatal(err)
			}
			if _, err := LoadConfig(p); err == nil {
				t.Fatalf("expected LoadConfig to reject %s", name)
			}
		})
	}
}

func TestAPIServerOptionsRejectSecurityMisconfigurations(t *testing.T) {
	store, err := storage.NewJSONStorage(filepath.Join(t.TempDir(), "stonyperms"))
	if err != nil {
		t.Fatal(err)
	}
	mgr, err := manager.New(store)
	if err != nil {
		t.Fatal(err)
	}
	defer mgr.Close()

	validRead := "read-token-0123456789abcdef"

	cases := map[string]api.Options{
		"remote_without_allow_remote": {
			Listen: "0.0.0.0:8737",
			Tokens: []string{validRead},
		},
		"missing_tokens": {
			Listen: "127.0.0.1:8737",
		},
		"short_token": {
			Listen: "127.0.0.1:8737",
			Tokens: []string{"too-short"},
		},
		"whitespace_token": {
			Listen: "127.0.0.1:8737",
			Tokens: []string{"bad token 0123456789"},
		},
		"too_many_tokens": {
			Listen: "127.0.0.1:8737",
			Tokens: []string{
				"tok1-0123456789abcdef",
				"tok2-0123456789abcdef",
				"tok3-0123456789abcdef",
				"tok4-0123456789abcdef",
				"tok5-0123456789abcdef",
			},
		},
		"tls_cert_without_key": {
			Listen:      "127.0.0.1:8737",
			Tokens:      []string{validRead},
			TLSCertFile: "cert.pem",
		},
		"tls_key_without_cert": {
			Listen:     "127.0.0.1:8737",
			Tokens:     []string{validRead},
			TLSKeyFile: "key.pem",
		},
		"write_enabled_without_write_tokens": {
			Listen:       "127.0.0.1:8737",
			Tokens:       []string{validRead},
			WriteEnabled: true,
		},
	}
	for name, opts := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := api.New(mgr, opts); err == nil {
				t.Fatalf("expected api.New to reject %s", name)
			}
		})
	}
}

func TestPluginInitFailsClosedOnInvalidConfig(t *testing.T) {
	badPath := filepath.Join(t.TempDir(), "broken.toml")
	if err := os.WriteFile(badPath, []byte("config_version = 4\nstorage_type = \"oracle\"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("STONYPERMS_CONFIG", badPath)

	if err := Plugin.Init(context.Background(), nil); err == nil {
		t.Fatal("expected Plugin.Init to return an error instead of falling back to default storage")
	}
}

func TestLoadConfigNestedV5AndMigrationFromFlatV4(t *testing.T) {
	dir := t.TempDir()
	v5Path := filepath.Join(dir, "v5.toml")
	v5 := `
config_version = 5

[proxy]
apply_proxy_permissions = false
apply_server_contexts = false

[standalone]
storage_type = "sqlite"
storage_dir = "custom/data"
default_group = "Member"
primary_group_calculation = "parents-by-weight"
audit_log = false

[standalone.database]
file = "nested.db"
table_prefix = "spv5_"
max_pool_size = 18
min_idle = 4
max_lifetime_seconds = 900
connect_timeout_seconds = 7

[standalone.stack]
prefix_enabled = true
prefix_mid_spacer = " | "
suffix_enabled = true
suffix_end_spacer = "]"
deduplicate = false

[http_api]
enabled = true
listen = "127.0.0.1:8799"
token = "read-token-0123456789abcdef"
token_file = ""
allow_remote = true
snapshot_ttl_seconds = 45
write_enabled = true
write_token = "write-token-fedcba9876543210"
write_token_file = ""
rate_limit_per_sec = 75
rate_limit_burst = 150
write_rate_limit_per_sec = 25
write_rate_limit_burst = 50
sse_enabled = false
sse_max_clients = 16
editor_public_url = "https://perms.example.com/"
`
	if err := os.WriteFile(v5Path, []byte(v5), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg, err := LoadConfig(v5Path)
	if err != nil {
		t.Fatalf("LoadConfig v5: %v", err)
	}
	if cfg.ConfigVersion != 5 || cfg.MigratedFrom != 0 {
		t.Fatalf("expected v5 without migration, got version=%d migratedFrom=%d", cfg.ConfigVersion, cfg.MigratedFrom)
	}
	if cfg.ApplyGatePermissions || cfg.ApplyServerContexts || cfg.EnableAuditLog || cfg.StackDeduplicate {
		t.Fatalf("expected false nested toggles preserved: %+v", cfg)
	}
	if cfg.StorageType != "sqlite" || cfg.StorageDir != "custom/data" || cfg.DefaultGroup != "member" || cfg.PrimaryGroupCalculation != "parents-by-weight" {
		t.Fatalf("unexpected standalone nested fields: %+v", cfg)
	}
	if cfg.Database.File != "nested.db" || cfg.Database.TablePrefix != "spv5_" || cfg.Database.MaxOpenConns != 18 || cfg.Database.MaxIdleConns != 4 || cfg.Database.ConnMaxLifetimeSeconds != 900 {
		t.Fatalf("unexpected database nested fields: %+v", cfg.Database)
	}
	if !cfg.PrefixStacking || cfg.PrefixMiddleSpacer != " | " || !cfg.SuffixStacking || cfg.SuffixEndSpacer != "]" {
		t.Fatalf("unexpected stack nested fields: %+v", cfg)
	}
	if !cfg.APIEnabled || cfg.APIListen != "127.0.0.1:8799" || !cfg.APIWriteEnabled || cfg.APISSEEnabled || cfg.APIEditorPublicURL != "https://perms.example.com" {
		t.Fatalf("unexpected http_api nested fields: %+v", cfg)
	}

	// Legacy flat v4 file migrates cleanly to v5 with backup while preserving all values.
	v4Path := filepath.Join(dir, "v4.toml")
	v4 := `
config_version = 4
storage_type = "sqlite"
default_group = "player"
api_enabled = true
api_listen = "127.0.0.1:8742"
prefix_stacking = true
prefix_middle_spacer = "-"
[database]
table_prefix = "legacy_"
max_open_conns = 14
`
	if err := os.WriteFile(v4Path, []byte(v4), 0o600); err != nil {
		t.Fatal(err)
	}
	migrated, err := LoadConfig(v4Path)
	if err != nil {
		t.Fatalf("LoadConfig v4 migration: %v", err)
	}
	if migrated.MigratedFrom != 4 || migrated.MigrationBackup == "" || migrated.ConfigVersion != 5 {
		t.Fatalf("expected v4->v5 migration metadata, got from=%d backup=%q ver=%d", migrated.MigratedFrom, migrated.MigrationBackup, migrated.ConfigVersion)
	}
	if migrated.StorageType != "sqlite" || migrated.DefaultGroup != "player" || !migrated.APIEnabled || migrated.APIListen != "127.0.0.1:8742" || !migrated.PrefixStacking || migrated.PrefixMiddleSpacer != "-" || migrated.Database.TablePrefix != "legacy_" || migrated.Database.MaxOpenConns != 14 {
		t.Fatalf("v4 values lost during migration: %+v", migrated)
	}
	if _, err := os.Stat(migrated.MigrationBackup); err != nil {
		t.Fatalf("expected migration backup file to exist: %v", err)
	}
}
