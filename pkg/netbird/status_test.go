package netbird

import (
	"context"
	"encoding/json"
	"testing"
)

// The shape of `netbird status --json` as os-netbird passes it through,
// trimmed to the fields decoded and made up.
const runningStatus = `{
  "cliVersion": "0.82.0", "daemonVersion": "0.82.0", "daemonStatus": "Connected",
  "management": {"url": "https://nb.example.test:443", "connected": true, "error": ""},
  "signal": {"url": "https://nb.example.test:443", "connected": true, "error": ""},
  "relays": {"total": 2, "available": 1, "details": []},
  "netbirdIp": "100.90.0.5/16", "publicKey": "ignored", "fqdn": "fw.nb.example.test",
  "wireguardPort": 51820, "networks": ["192.0.2.0/24"],
  "quantumResistance": false, "lazyConnectionEnabled": true,
  "peers": {"total": 2, "connected": 1, "details": [
    {"fqdn": "nas.nb.example.test", "netbirdIp": "100.90.0.6", "status": "Connected", "connectionType": "P2P", "publicKey": "ignored"},
    {"fqdn": "laptop.nb.example.test", "netbirdIp": "100.90.0.7", "status": "Idle", "connectionType": "-"}
  ]}
}`

func TestStatusDecodesRunning(t *testing.T) {
	var s Status
	if err := json.Unmarshal([]byte(runningStatus), &s); err != nil {
		t.Fatal(err)
	}
	if s.DaemonStatus != "Connected" || !s.Management.Connected || s.Signal.URL == "" || s.Relays.Available != 1 ||
		s.WireguardPort != 51820 || len(s.Networks) != 1 || !s.LazyConnectionEnabled {
		t.Fatalf("top level: %+v", s)
	}
	if s.Peers.Total != 2 || s.Peers.Connected != 1 || len(s.Peers.Details) != 2 || s.Peers.Details[0].ConnectionType != "P2P" {
		t.Fatalf("peers: %+v", s.Peers)
	}
}

// With NetBird stopped the plugin cannot decode the CLI's output and returns
// an empty array; that is an empty status, not an error.
func TestStatusDecodesStopped(t *testing.T) {
	for _, body := range []string{"[]", " [ ] ", "null"} {
		var s Status
		if err := json.Unmarshal([]byte(body), &s); err != nil {
			t.Fatalf("%q: %v", body, err)
		}
		if s.DaemonStatus != "" || s.Peers.Total != 0 {
			t.Fatalf("%q: %+v", body, s)
		}
	}
}

// TestStatusLive reads a real instance, running or not.
func TestStatusLive(t *testing.T) {
	c := testController(t)
	s, err := c.StatusGet(context.Background())
	skipIfMissing(t, err, "os-netbird")
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("daemon %q, management connected %t, %d/%d peers connected", s.DaemonStatus, s.Management.Connected, s.Peers.Connected, s.Peers.Total)
}
