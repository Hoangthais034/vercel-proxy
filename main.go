package main

import (
	"encoding/json"
	"flag"
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/yhoths/vercel-proxy/api"
)

// BuildVersion is set at build time via -ldflags.
var BuildVersion = "dev"

func main() {
	addr := flag.String("addr", "", "address to listen on")
	configPath := flag.String("config", "", "path to JSON config file")
	flag.Parse()

	if *addr == "" {
		if port := os.Getenv("PORT"); port != "" {
			*addr = ":" + port
		} else {
			*addr = ":3000"
		}
	}

	config, err := loadConfig(*configPath)
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
		return
	}

	// Apply env vars to config when no config file is provided
	if *configPath == "" {
		if os.Getenv("FORCE_REFERER") == "true" {
			config.ForceReferer = true
		}
		if v := os.Getenv("CUSTOM_REFERER"); v != "" {
			config.CustomReferer = v
		}
		if v := os.Getenv("SOCKS5_PROXY"); v != "" {
			config.Socks5Proxy = v
		}
		if v := os.Getenv("DOMAIN_WHITELIST"); v != "" {
			for _, d := range strings.Split(v, ",") {
				config.DomainWhitelist = append(config.DomainWhitelist, strings.TrimSpace(d))
			}
		}
		if os.Getenv("DISABLE_COMPRESSION") == "true" {
			config.DisableCompression = true
		}
		if os.Getenv("DISABLE_GLOBAL_CORS") == "true" {
			config.DisableGlobalCORS = true
		}
	}

	proxy, err := api.NewProxy(config)
	if err != nil {
		log.Fatalf("Failed to create proxy: %v", err)
		return
	}

	log.Printf("Listening on %s", *addr)
	err = http.ListenAndServe(*addr, proxy)
	if err != nil {
		log.Fatalf("Failed to start server: %v", err)
		return
	}
}

func loadConfig(path string) (api.Config, error) {
	if path == "" {
		return api.Config{}, nil
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return api.Config{}, err
	}

	var config api.Config
	if err := json.Unmarshal(data, &config); err != nil {
		return api.Config{}, err
	}
	return config, nil
}
