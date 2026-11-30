package main

import (
	"fmt"
	"math/rand"
	"os"
	"time"
)

// version is stamped by the build (-ldflags "-X main.version=v1").
var version = "dev"

func logLine(level, message string) {
	fmt.Printf("%s %-5s %s\n", time.Now().UTC().Format("2006-01-02T15:04:05.000Z"), level, message)
}

func env(name, fallback string) string {
	if v := os.Getenv(name); v != "" {
		return v
	}
	return fallback
}

func main() {
	profile := env("LOGGEN_PROFILE", "shop")
	variant := env("LOGGEN_VARIANT", "v1")
	logLine("INFO", fmt.Sprintf("loggen %s starting: profile %s, variant %s", version, profile, variant))
	control := startControl(env("LOGGEN_CONTROL", "loggen-control"))
	rng := rand.New(rand.NewSource(time.Now().UnixNano()))

	switch profile {
	case "shop":
		runShop(control, rng)
	case "shop-scenarios":
		runShopScenarios(control, rng, variant)
	default:
		logLine("ERROR", "unknown profile "+profile)
		os.Exit(1)
	}
}
