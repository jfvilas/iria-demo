package main

import (
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
	"sync/atomic"
	"time"
)

// The modes the presenter switches between, written in the control ConfigMap (key "mode").
const (
	ModeNormal      = "normal"
	ModeIncident    = "incident"     // profile shop: a database incident
	ModeBackupStops = "backup-stops" // profile shop-scenarios: a message stops coming
	ModeErrorStorm  = "error-storm"  // profile shop-scenarios: an error comes far more often
)

const serviceAccount = "/var/run/secrets/kubernetes.io/serviceaccount"

// Control reads the mode from a ConfigMap through the Kubernetes API every few seconds: a mounted ConfigMap
// takes up to a minute to change in the pod, and the presenter wants the change now.
type Control struct {
	mode atomic.Value
}

func (c *Control) Mode() string {
	if m, ok := c.mode.Load().(string); ok {
		return m
	}
	return ModeNormal
}

func startControl(configMap string) *Control {
	c := &Control{}
	c.mode.Store(ModeNormal)
	client, base, token, err := inClusterClient()
	if err != nil {
		logLine("WARN", fmt.Sprintf("loggen: no control (%v), staying in mode %s", err, ModeNormal))
		return c
	}
	url := base + "/configmaps/" + configMap
	go func() {
		for {
			if mode, err := readMode(client, url, token); err == nil && mode != c.Mode() {
				c.mode.Store(mode)
			}
			time.Sleep(2 * time.Second)
		}
	}()
	return c
}

func inClusterClient() (*http.Client, string, string, error) {
	token, err := os.ReadFile(serviceAccount + "/token")
	if err != nil {
		return nil, "", "", err
	}
	namespace, err := os.ReadFile(serviceAccount + "/namespace")
	if err != nil {
		return nil, "", "", err
	}
	ca, err := os.ReadFile(serviceAccount + "/ca.crt")
	if err != nil {
		return nil, "", "", err
	}
	pool := x509.NewCertPool()
	pool.AppendCertsFromPEM(ca)
	client := &http.Client{Timeout: 5 * time.Second, Transport: &http.Transport{TLSClientConfig: &tls.Config{RootCAs: pool}}}
	base := "https://kubernetes.default.svc/api/v1/namespaces/" + strings.TrimSpace(string(namespace))
	return client, base, strings.TrimSpace(string(token)), nil
}

func readMode(client *http.Client, url, token string) (string, error) {
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	res, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return "", fmt.Errorf("HTTP %d", res.StatusCode)
	}
	var cm struct {
		Data map[string]string `json:"data"`
	}
	if err := json.NewDecoder(res.Body).Decode(&cm); err != nil {
		return "", err
	}
	if mode := strings.TrimSpace(cm.Data["mode"]); mode != "" {
		return mode, nil
	}
	return ModeNormal, nil
}
