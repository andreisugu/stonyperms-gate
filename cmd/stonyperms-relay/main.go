package main

import (
	"context"
	"flag"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/andreisugu/stonyperms-gate/relay"
)

func envString(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func envInt64(key string, fallback, minVal, maxVal int64) int64 {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.ParseInt(v, 10, 64); err == nil && n >= minVal && n <= maxVal {
			return n
		}
	}
	return fallback
}

func clampInt64(val, minVal, maxVal int64) int64 {
	if val < minVal {
		return minVal
	}
	if val > maxVal {
		return maxVal
	}
	return val
}

func envBool(key string, fallback bool) bool {
	if v := os.Getenv(key); v != "" {
		if b, err := strconv.ParseBool(v); err == nil {
			return b
		}
	}
	return fallback
}

func main() {
	const (
		minTTLSeconds    int64 = 60
		maxTTLSeconds    int64 = 86400
		minMaxTotalBytes int64 = 1 << 20
		maxMaxTotalBytes int64 = 2 << 30
		minMaxEntries    int64 = 16
		maxMaxEntries    int64 = 1000000
	)
	listen := flag.String("listen", envString("RELAY_LISTEN", "127.0.0.1:8787"), "HTTP listen address")
	ttlSeconds := flag.Int64("ttl-seconds", envInt64("RELAY_TTL_SECONDS", 3600, minTTLSeconds, maxTTLSeconds), "Paste retention lifetime in seconds (60..86400)")
	maxTotalBytes := flag.Int64("max-total-bytes", envInt64("RELAY_MAX_TOTAL_BYTES", relay.DefaultMaxTotalBytes, minMaxTotalBytes, maxMaxTotalBytes), "Maximum total ciphertext bytes held in memory (1 MiB..2 GiB)")
	maxEntries := flag.Int("max-entries", int(envInt64("RELAY_MAX_ENTRIES", 4096, minMaxEntries, maxMaxEntries)), "Maximum stored pastes (16..1000000)")
	trustCFIP := flag.Bool("trust-cf-ip", envBool("RELAY_TRUST_CF_IP", false), "Trust CF-Connecting-IP header (only behind Cloudflare)")
	trustXFF := flag.Bool("trust-xff", envBool("RELAY_TRUST_XFF", false), "Trust rightmost valid X-Forwarded-For hop (only behind a trusted reverse proxy)")
	flag.Parse()

	clampedTTL := clampInt64(*ttlSeconds, minTTLSeconds, maxTTLSeconds)
	clampedMaxBytes := clampInt64(*maxTotalBytes, minMaxTotalBytes, maxMaxTotalBytes)
	clampedMaxEntries := int(clampInt64(int64(*maxEntries), minMaxEntries, maxMaxEntries))

	store := relay.NewServer(relay.Config{
		TTL:                 time.Duration(clampedTTL) * time.Second,
		MaxTotalBytes:       clampedMaxBytes,
		MaxEntries:          clampedMaxEntries,
		TrustCFConnectingIP: *trustCFIP,
		TrustXForwardedFor:  *trustXFF,
	})
	defer store.Close()

	httpSrv := &http.Server{
		Addr:              *listen,
		Handler:           store,
		MaxHeaderBytes:    16 << 10,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	go func() {
		log.Printf("stonyperms-relay listening on %s (format=SP1E v1, ttl=%ds, maxTotalBytes=%d, maxEntries=%d)", *listen, clampedTTL, clampedMaxBytes, clampedMaxEntries)
		if err := httpSrv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("listen: %v", err)
		}
	}()

	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = httpSrv.Shutdown(shutdownCtx)
}
