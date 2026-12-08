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
	/*
		No startup line (v3): a line written once per container is not in a baseline captured after the pod started,
		so every rollout made Drift report it as new, and the A/B as only in the side that had just started.
		The version is in the image (its tag and its revision label).
	*/
	control := startControl(env("LOGGEN_CONTROL", "loggen-control"))
	rng := rand.New(rand.NewSource(time.Now().UnixNano()))

	switch profile {
	case "shop":
		runShop(control, rng)
	case "shop-scenarios":
		runShopScenarios(control, rng, variant)
	case "ab":
		runAb(rng, variant)
	case "scale":
		runScale(rng, variant)
	default:
		logLine("ERROR", "unknown profile "+profile)
		os.Exit(1)
	}
}
