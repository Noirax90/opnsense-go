package netbird

import (
	"context"
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/browningluke/opnsense-go/pkg/api"
)

func testController(t *testing.T) *Controller {
	t.Helper()
	if os.Getenv("OPNSENSE_URI") == "" {
		t.Skip("OPNSENSE_URI not set")
	}
	return &Controller{Api: api.NewClient(api.Options{
		Uri:           os.Getenv("OPNSENSE_URI"),
		APIKey:        os.Getenv("OPNSENSE_API_KEY"),
		APISecret:     os.Getenv("OPNSENSE_API_SECRET"),
		AllowInsecure: true,
		MaxBackoff:    30,
		MinBackoff:    1,
		MaxRetries:    4,
	})}
}

func skipIfMissing(t *testing.T, err error, plugin string) {
	t.Helper()
	if err != nil && strings.Contains(err.Error(), "status code 404") {
		t.Skip(plugin + " plugin not installed")
	}
}

// TestSettings flips a setting in several sections, reads them back and restores.
func TestSettings(t *testing.T) {
	c := testController(t)
	ctx := context.Background()
	orig, err := c.SettingsGet(ctx)
	skipIfMissing(t, err, "os-netbird")
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if _, err := c.SettingsSet(ctx, &orig.Settings); err != nil {
			t.Errorf("restore: %v", err)
		}
	}()
	flip := map[string]string{"0": "1", "1": "0"}
	want := orig.Settings
	want.General.WireguardPort = "51888"
	want.SSH.EnableSFTP = flip[orig.Settings.SSH.EnableSFTP]
	want.Routing.AccessLan = flip[orig.Settings.Routing.AccessLan]
	want.Syslog.LogLevel = "debug"
	if orig.Settings.Syslog.LogLevel == "debug" {
		want.Syslog.LogLevel = "warn"
	}
	if res, err := c.SettingsSet(ctx, &want); err != nil || res.Result != "saved" {
		t.Fatalf("set: %+v, %v", res, err)
	}
	got, err := c.SettingsGet(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got.Settings, want) {
		t.Fatalf("read back %+v, want %+v", got.Settings, want)
	}
}

// TestAuthentication changes the management URL and reads it back. The setup
// key is write-only: get returns it empty, and an unset key is not sent.
func TestAuthentication(t *testing.T) {
	c := testController(t)
	ctx := context.Background()
	orig, err := c.AuthenticationGet(ctx)
	skipIfMissing(t, err, "os-netbird")
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if _, err := c.AuthenticationSet(ctx, &Authentication{ManagementURL: orig.Authentication.ManagementURL}); err != nil {
			t.Errorf("restore: %v", err)
		}
	}()
	want := Authentication{ManagementURL: "https://nb.example.test"}
	if res, err := c.AuthenticationSet(ctx, &want); err != nil || res.Result != "saved" {
		t.Fatalf("set: %+v, %v", res, err)
	}
	got, err := c.AuthenticationGet(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if got.Authentication.ManagementURL != want.ManagementURL {
		t.Fatalf("management URL %q, want %q", got.Authentication.ManagementURL, want.ManagementURL)
	}
}
