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

var BuildVersion = "dev"

func main() {
	configPath := flag.String("config", "", "path to JSON config file")
	flag.Parse()

	config := loadConfig(*configPath)

	if v := os.Getenv("FORCE_REFERER"); v == "true" {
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

	proxy, err := api.NewProxy(config)
	if err != nil {
		log.Fatalf("Failed to create proxy: %v", err)
		return
	}

	addr := ":" + os.Getenv("PORT")
	if addr == ":" {
		addr = ":3000"
	}

	log.Printf("Listening on %s", addr)
	log.Fatal(http.ListenAndServe(addr, proxy))
}

func loadConfig(path string) api.Config {
	if path == "" {
		return api.Config{}
	}
	data, err := os.ReadFile(path)
	if err != nil {
		log.Printf("Warning: cannot read config: %v", err)
		return api.Config{}
	}
	var config api.Config
	if err := json.Unmarshal(data, &config); err != nil {
		log.Printf("Warning: invalid config JSON: %v", err)
		return api.Config{}
	}
	return config
}
