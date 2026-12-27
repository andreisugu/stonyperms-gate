package stonyperms

import (
	"context"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/go-logr/logr"
	"github.com/google/uuid"
	"github.com/robinbraemer/event"
	c "go.minekube.com/common/minecraft/component"
	"go.minekube.com/gate/pkg/edition/java/proxy"

	"github.com/andreisugu/stonyperms-gate/api"
	"github.com/andreisugu/stonyperms-gate/command"
	"github.com/andreisugu/stonyperms-gate/engine"
	"github.com/andreisugu/stonyperms-gate/manager"
	"github.com/andreisugu/stonyperms-gate/storage"
)

var (
	globalManager atomic.Pointer[manager.Manager]
)

// GetManager returns the active StonyPerms Manager instance, allowing other plugins to query permissions & metadata.
func GetManager() *manager.Manager {
	return globalManager.Load()
}

func buildAPIOptions(cfg *Config, log logr.Logger) (api.Options, error) {
	readTokens, err := api.LoadTokens(cfg.APIToken, cfg.APITokenFile, "STONYPERMS_API_TOKEN")
	if err != nil {
		return api.Options{}, err
	}

	writeEnabled := cfg.APIWriteEnabled
	var writeTokens []string
	if writeEnabled {
		wt, writeErr := api.LoadTokens(cfg.APIWriteToken, cfg.APIWriteTokenFile, "STONYPERMS_API_WRITE_TOKEN")
		if writeErr != nil {
			// Fail closed: never fall back to read tokens when write token loading fails.
			log.Error(writeErr, "StonyPerms HTTP write endpoints disabled; failed to load write token")
			writeEnabled = false
		} else {
			writeTokens = wt
		}
	}

	return api.Options{
		Listen:               cfg.APIListen,
		Tokens:               readTokens,
		WriteEnabled:         writeEnabled,
		WriteTokens:          writeTokens,
		RateLimitPerSec:      cfg.APIRateLimitPerSec,
		RateLimitBurst:       cfg.APIRateLimitBurst,
		WriteRateLimitPerSec: cfg.APIWriteRateLimitPerSec,
		WriteRateLimitBurst:  cfg.APIWriteRateLimitBurst,
		SSEEnabled:           cfg.APISSEEnabled,
		SSEMaxClients:        cfg.APISSEMaxClients,
		AllowRemote:          cfg.APIAllowRemote,
		TLSCertFile:          cfg.APITLSCert,
		TLSKeyFile:           cfg.APITLSKey,
		SnapshotTTL:          time.Duration(cfg.APISnapshotTTLSeconds) * time.Second,
		DefaultGroup:         cfg.DefaultGroup,
		PluginVersion:        Version(),
		Logger:               log,
	}, nil
}

func applyConfigToManager(cfg *Config, mgr *manager.Manager) {
	if cfg == nil || mgr == nil {
		return
	}
	mgr.SetDefaultGroup(cfg.DefaultGroup)
	mgr.SetAuditLogEnabled(cfg.EnableAuditLog)
	mgr.Engine().SetStackConfig(engine.StackConfig{
		PrefixEnabled:     cfg.PrefixStacking,
		PrefixStartSpacer: cfg.PrefixStartSpacer,
		PrefixMidSpacer:   cfg.PrefixMiddleSpacer,
		PrefixEndSpacer:   cfg.PrefixEndSpacer,
		SuffixEnabled:     cfg.SuffixStacking,
		SuffixStartSpacer: cfg.SuffixStartSpacer,
		SuffixMidSpacer:   cfg.SuffixMiddleSpacer,
		SuffixEndSpacer:   cfg.SuffixEndSpacer,
		Deduplicate:       cfg.StackDeduplicate,
	})
	mgr.Engine().SetPrimaryGroupCalculation(cfg.PrimaryGroupCalculation)
}

// ResolveWebBaseURL returns the base URL used by /sp editor, /sp verbose paste, and /sp tree.
func ResolveWebBaseURL(cfg *Config) string {
	if cfg == nil {
		return manager.DefaultPublicWebURL
	}
	if trimmed := strings.TrimSpace(cfg.APIEditorPublicURL); trimmed != "" {
		return strings.TrimRight(trimmed, "/")
	}
	if !cfg.APIEnabled {
		return manager.DefaultPublicWebURL
	}
	listen := strings.TrimSpace(cfg.APIListen)
	if listen == "" {
		listen = "127.0.0.1:8737"
	}
	host, port, err := net.SplitHostPort(listen)
	if err != nil {
		return manager.DefaultPublicWebURL
	}
	if host == "" || host == "0.0.0.0" || host == "::" {
		host = "127.0.0.1"
	}
	scheme := "http"
	if strings.TrimSpace(cfg.APITLSCert) != "" && strings.TrimSpace(cfg.APITLSKey) != "" {
		scheme = "https"
	}
	return scheme + "://" + net.JoinHostPort(host, port)
}

// Plugin is the primary Gate proxy plugin entrypoint for StonyPerms.
var Plugin = proxy.Plugin{
	Name: "StonyPerms",
	Init: func(ctx context.Context, p *proxy.Proxy) error {
		log := logr.FromContextOrDiscard(ctx)
		configPath := strings.TrimSpace(os.Getenv("STONYPERMS_CONFIG"))
		if configPath == "" {
			configPath = filepath.Join("config", "stonyperms.toml")
		}

		cfg, err := LoadConfig(configPath)
		if err != nil {
			return fmt.Errorf("load stonyperms config %s: %w", configPath, err)
		}
		if cfg.MigrationBackup != "" {
			log.Info("Migrated StonyPerms config", "fromVersion", cfg.MigratedFrom, "toVersion", CurrentConfigVersion, "backup", cfg.MigrationBackup)
		}
		var cfgPtr atomic.Pointer[Config]
		cfgPtr.Store(cfg)

		store, err := storage.Open(cfg.StorageType, cfg.StorageDir, storage.SQLConfig{
			File:                   cfg.Database.File,
			Host:                   cfg.Database.Host,
			Port:                   cfg.Database.Port,
			Database:               cfg.Database.Database,
			Username:               cfg.Database.Username,
			Password:               cfg.Database.Password,
			PasswordFile:           cfg.Database.PasswordFile,
			TablePrefix:            cfg.Database.TablePrefix,
			SSLMode:                cfg.Database.SSLMode,
			MaxOpenConns:           cfg.Database.MaxOpenConns,
			MaxIdleConns:           cfg.Database.MaxIdleConns,
			ConnMaxLifetimeSeconds: cfg.Database.ConnMaxLifetimeSeconds,
			ConnectTimeoutSeconds:  cfg.Database.ConnectTimeoutSeconds,
		})
		if err != nil {
			return err
		}

		mgr, err := manager.New(store)
		if err != nil {
			return err
		}
		if cfg.StorageDir != "" {
			mgr.SetExportDir(filepath.Join(cfg.StorageDir, "exports"))
			mgr.SetImportDir(filepath.Join(cfg.StorageDir, "imports"))
		}
		mgr.SetEditorChangeNotifier(func(notice manager.EditorChangeNotice) {
			if len(notice.Summary.Diff) == 0 {
				return
			}
			for _, pl := range p.Players() {
				if pl == nil {
					continue
				}
				if !pl.HasPermission("stonyperms.log.notify") && !pl.HasPermission("stonyperms.admin") && !pl.HasPermission("*") {
					continue
				}
				if !mgr.LogNotifyEnabled(pl.Username()) {
					continue
				}
				_ = pl.SendMessage(&c.Text{Content: fmt.Sprintf("§8[§bStonyPerms§8] §7%s applied §f%d §7change(s):", notice.Actor, len(notice.Summary.Diff))})
				for i, line := range notice.Summary.Diff {
					if i >= 12 {
						_ = pl.SendMessage(&c.Text{Content: "§8  ... more in the audit log"})
						break
					}
					color := "§e"
					if strings.HasPrefix(line, "+") {
						color = "§a"
					} else if strings.HasPrefix(line, "-") {
						color = "§c"
					}
					_ = pl.SendMessage(&c.Text{Content: "§8  " + color + line})
				}
			}
		})
		globalManager.Store(mgr)
		applyConfigToManager(cfg, mgr)

		// Start the optional HTTP API used by backend adapters and integrations.
		// A configuration error disables the API (or write tier) without
		// preventing Gate from starting with local permission enforcement intact.
		apiStarted := false
		if cfg.APIEnabled {
			apiOpts, tokenErr := buildAPIOptions(cfg, log)
			if tokenErr != nil {
				log.Error(tokenErr, "StonyPerms HTTP API not started")
			} else {
				apiServer, apiErr := api.New(mgr, apiOpts)
				if apiErr != nil {
					log.Error(apiErr, "StonyPerms HTTP API not started")
				} else if startErr := apiServer.Start(ctx); startErr != nil {
					log.Error(startErr, "StonyPerms HTTP API not started")
				} else {
					apiStarted = true
				}
			}
		}

		resolveWebConfig := func(c *Config) manager.WebConfig {
			webBaseURL := ResolveWebBaseURL(c)
			if c.APIEnabled && !apiStarted && strings.TrimSpace(c.APIEditorPublicURL) == "" {
				webBaseURL = manager.DefaultPublicWebURL
			}
			return manager.WebConfig{
				BaseURL:       webBaseURL,
				DefaultGroup:  c.DefaultGroup,
				LiveSave:      apiStarted,
				PluginVersion: Version(),
				PasteURL:      c.WebPasteURL,
			}
		}
		mgr.SetWebConfig(resolveWebConfig(cfg))
		startupCfg := cfg
		command.SetConfigReloadHookWithSummary(func() (string, error) {
			next, loadErr := LoadConfig(configPath)
			if loadErr != nil {
				return "", loadErr
			}
			if next.MigrationBackup != "" {
				log.Info("Migrated StonyPerms config", "fromVersion", next.MigratedFrom, "toVersion", CurrentConfigVersion, "backup", next.MigrationBackup)
			}
			if next.APIEnabled && !api.IsLoopbackListen(next.APIListen) && (strings.TrimSpace(next.APITLSCert) == "" || strings.TrimSpace(next.APITLSKey) == "") {
				log.Info("WARNING: HTTP API config specifies plain HTTP on a non-loopback address; enable TLS or restrict to a private tailnet/WireGuard interface",
					"addr", next.APIListen,
				)
			}
			cfgPtr.Store(next)
			applyConfigToManager(next, mgr)
			mgr.SetWebConfig(resolveWebConfig(next))

			var restartNotes []string
			if next.APIEnabled != startupCfg.APIEnabled ||
				next.APIListen != startupCfg.APIListen ||
				next.APIAllowRemote != startupCfg.APIAllowRemote ||
				next.APITLSCert != startupCfg.APITLSCert ||
				next.APITLSKey != startupCfg.APITLSKey ||
				next.APIWriteEnabled != startupCfg.APIWriteEnabled ||
				next.APISSEEnabled != startupCfg.APISSEEnabled {
				restartNotes = append(restartNotes, "HTTP listener/TLS/mode")
			}
			if next.StorageType != startupCfg.StorageType ||
				next.StorageDir != startupCfg.StorageDir ||
				next.Database != startupCfg.Database {
				restartNotes = append(restartNotes, "storage/database")
			}
			summary := "(applied: proxy hooks, default_group, primary_group_calculation, audit_log, stack, editor_public_url, web_paste_url)"
			if len(restartNotes) > 0 {
				summary += " — restart required for: " + strings.Join(restartNotes, ", ")
			}
			return summary, nil
		})

		var serverNames []string
		for _, srv := range p.Servers() {
			if srv != nil && srv.ServerInfo() != nil {
				if name := strings.TrimSpace(srv.ServerInfo().Name()); name != "" {
					serverNames = append(serverNames, name)
				}
			}
		}
		mgr.SetWebRuntimeHints(serverNames, nil)
		context.AfterFunc(ctx, mgr.Close)

		var serverContexts sync.Map

		// 1. Hook Gate Permissions Setup Event (Core Permission Provider)
		event.Subscribe(p.Event(), 0, func(e *proxy.PermissionsSetupEvent) {
			cur := cfgPtr.Load()
			if cur == nil || !cur.ApplyGatePermissions {
				return
			}
			subj := e.Subject()
			if pl, ok := subj.(proxy.Player); ok {
				uid := uuid.UUID(pl.ID())
				_ = mgr.GetOrCreateUser(uid, pl.Username())
				e.SetFunc(mgr.GatePermissionFunc(uid, func() map[string]string {
					ctxs := make(map[string]string)
					active := cfgPtr.Load()
					if active != nil && active.ApplyServerContexts {
						if val, ok := serverContexts.Load(pl.ID()); ok {
							if sName, ok := val.(string); ok && sName != "" {
								ctxs["server"] = sName
							}
						} else if s := pl.CurrentServer(); s != nil {
							ctxs["server"] = s.Server().ServerInfo().Name()
						}
					}
					return ctxs
				}))
			}
		})

		// 2. Track dynamic server context on server switch & disconnect cleanup
		event.Subscribe(p.Event(), 0, func(e *proxy.ServerPostConnectEvent) {
			cur := cfgPtr.Load()
			if cur == nil || !cur.ApplyServerContexts {
				return
			}
			if s := e.Player().CurrentServer(); s != nil {
				serverContexts.Store(e.Player().ID(), s.Server().ServerInfo().Name())
			}
		})

		event.Subscribe(p.Event(), 0, func(e *proxy.DisconnectEvent) {
			serverContexts.Delete(e.Player().ID())
		})

		// 3. Register Command aliases (/spg, /stonypermsgate) — leaving /sp and /stonyperms free for backends
		command.RegisterCommands(p, mgr)

		// 4. Check Gate configuration and log warning if builtin command permissions are disabled
		if !p.Config().RequireBuiltinCommandPermissions {
			log.Info("NOTE: Gate's 'requireBuiltinCommandPermissions' is set to false in config.yml. Built-in proxy commands (/server, /send, /glist) will bypass permissions until enabled.")
		}

		storageTarget := cfg.StorageDir
		if describer, ok := store.(interface{ DescribeTarget() string }); ok {
			storageTarget = describer.DescribeTarget()
		}
		uCount, gCount, tCount, _ := mgr.Stats()
		log.Info("StonyPerms successfully initialized",
			"users", uCount,
			"groups", gCount,
			"tracks", tCount,
			"storage", cfg.StorageType,
			"target", storageTarget,
			"gate_hooks", cfg.ApplyGatePermissions,
		)

		return nil
	},
}
