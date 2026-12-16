package main

import (
	"errors"
	"flag"
	"fmt"
	"hash/fnv"
	"os"
	"sort"
	"strconv"
	"strings"
)

// Placeholder keys. Every file under the web root may contain
// CHANGEME_<KEY>; when SITE_<KEY> is set, the server substitutes it at load.
// Operators who prefer to edit files directly (for example with Ansible's
// replace module) can leave the variables unset.
var placeholderKeys = []string{
	"BRAND",   // product name, e.g. "Northwind Ingest"
	"HOST",    // this edge's hostname, e.g. "edge-1.example.com"
	"REGION",  // region code shown on the panel, e.g. "eu-north-1"
	"CITY",    // city of this edge, e.g. "Stockholm"
	"EMAIL",   // public contact address, e.g. "hello@example.com"
	"COMPANY", // legal entity and seat, e.g. "Northwind Labs AB, Stockholm"
}

type Config struct {
	Listen    string
	Root      string
	AccessLog bool
	Values    map[string]string // placeholder key -> value (only keys that were set)
	Seed      uint64
	Version   string
}

func loadConfig(args []string) (*Config, error) {
	fs := flag.NewFlagSet("decoy-site", flag.ContinueOnError)
	cfg := &Config{Values: map[string]string{}}
	fs.StringVar(&cfg.Listen, "listen", envOr("SITE_LISTEN", "127.0.0.1:8088"), "address to listen on: host:port or unix:/path/to.sock")
	fs.StringVar(&cfg.Root, "root", envOr("SITE_ROOT", "web"), "directory with templates/ and static/")
	fs.BoolVar(&cfg.AccessLog, "access-log", os.Getenv("SITE_ACCESS_LOG") == "1", "log method, path, status and duration (never client addresses)")
	fs.StringVar(&cfg.Version, "version-label", envOr("SITE_VERSION", "2.19.3"), "product version shown in the footer and API")
	if err := fs.Parse(args); err != nil {
		return nil, err
	}

	for _, k := range placeholderKeys {
		v, ok := os.LookupEnv("SITE_" + k)
		if !ok || v == "" {
			continue
		}
		if strings.ContainsAny(v, "<>\"`") || strings.Contains(v, "{{") || strings.Contains(v, "}}") {
			return nil, fmt.Errorf("SITE_%s contains characters that are not allowed in a placeholder value", k)
		}
		cfg.Values[k] = v
	}

	if s := os.Getenv("SITE_SEED"); s != "" {
		n, err := strconv.ParseUint(s, 10, 64)
		if err != nil {
			return nil, errors.New("SITE_SEED must be an unsigned integer")
		}
		cfg.Seed = n
	} else {
		h := fnv.New64a()
		h.Write([]byte(cfg.value("HOST")))
		cfg.Seed = h.Sum64()
	}
	return cfg, nil
}

// value returns the configured value for key, or the literal placeholder.
func (c *Config) value(key string) string {
	if v, ok := c.Values[key]; ok {
		return v
	}
	return "CHANGEME_" + key
}

// substitute replaces every configured CHANGEME_<KEY> token in s.
func (c *Config) substitute(s string) string {
	keys := make([]string, 0, len(c.Values))
	for k := range c.Values {
		keys = append(keys, k)
	}
	// Longest first, so no key can eat the prefix of another.
	sort.Slice(keys, func(i, j int) bool { return len(keys[i]) > len(keys[j]) })
	for _, k := range keys {
		s = strings.ReplaceAll(s, "CHANGEME_"+k, c.Values[k])
	}
	return s
}

func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
