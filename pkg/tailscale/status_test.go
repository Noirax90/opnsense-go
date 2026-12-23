package tailscale

import (
	"context"
	"encoding/json"
	"testing"
)

// The shape of `tailscale status --json` as os-tailscale passes it through,
// trimmed to the fields decoded and made up.
const runningStatus = `{
  "Version": "1.104.7",
  "BackendState": "Running",
  "TailscaleIPs": ["100.64.0.10", "fd7a:115c:a1e0::a"],
  "MagicDNSSuffix": "ts.example.test",
  "CurrentTailnet": {"Name": "example.test", "MagicDNSSuffix": "ts.example.test", "MagicDNSEnabled": true},
  "Self": {"HostName": "fw", "DNSName": "fw.ts.example.test.", "OS": "freebsd",
           "TailscaleIPs": ["100.64.0.10"], "PrimaryRoutes": ["192.0.2.0/24"],
           "Online": true, "ExitNode": false, "ExitNodeOption": true, "PublicKey": "nodekey:ignored"},
  "Peer": {
    "nodekey:aaaa": {"HostName": "nas", "DNSName": "nas.ts.example.test.", "OS": "linux",
                     "TailscaleIPs": ["100.64.0.11"], "PrimaryRoutes": null, "Online": true},
    "nodekey:bbbb": {"HostName": "laptop", "OS": "macOS", "TailscaleIPs": ["100.64.0.12"], "Online": false}
  },
  "User": {"1": {"LoginName": "ignored"}}
}`

func TestStatusDecodesRunning(t *testing.T) {
	var s Status
	if err := json.Unmarshal([]byte(runningStatus), &s); err != nil {
		t.Fatal(err)
	}
	if s.BackendState != "Running" || len(s.TailscaleIPs) != 2 || s.CurrentTailnet.Name != "example.test" || !s.CurrentTailnet.MagicDNSEnabled {
		t.Fatalf("top level: %+v", s)
	}
	if s.Self.HostName != "fw" || !s.Self.ExitNodeOption || len(s.Self.PrimaryRoutes) != 1 || s.Self.PrimaryRoutes[0] != "192.0.2.0/24" {
		t.Fatalf("self: %+v", s.Self)
	}
	if len(s.Peer) != 2 || s.Peer["nodekey:aaaa"].HostName != "nas" || s.Peer["nodekey:bbbb"].Online {
		t.Fatalf("peers: %+v", s.Peer)
	}
	if s.Error != "" {
		t.Fatalf("error %q on a running status", s.Error)
	}
}

// With tailscaled stopped the plugin answers with an error object instead.
func TestStatusDecodesStopped(t *testing.T) {
	var s Status
	if err := json.Unmarshal([]byte(`{"error": "Unable to determine Tailscale status, is the service running?"}`), &s); err != nil {
		t.Fatal(err)
	}
	if s.Error == "" || s.BackendState != "" || len(s.Peer) != 0 {
		t.Fatalf("stopped: %+v", s)
	}
}

// TestStatusLive reads a real instance, running or not.
func TestStatusLive(t *testing.T) {
	c := testController(t)
	s, err := c.StatusGet(context.Background())
	skipIfMissing(t, err, "os-tailscale")
	if err != nil {
		t.Fatal(err)
	}
	if s.BackendState == "" && s.Error == "" {
		t.Fatalf("neither a backend state nor an error: %+v", s)
	}
	t.Logf("backend %q, %d tailnet IPs, %d peers, error %q", s.BackendState, len(s.TailscaleIPs), len(s.Peer), s.Error)
}
