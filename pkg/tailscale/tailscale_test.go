package tailscale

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

// TestSettings changes loginTimeout and acceptDNS, reads them back and restores.
func TestSettings(t *testing.T) {
	c := testController(t)
	ctx := context.Background()
	orig, err := c.SettingsGet(ctx)
	skipIfMissing(t, err, "os-tailscale")
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if _, err := c.SettingsSet(ctx, &orig.Settings); err != nil {
			t.Errorf("restore: %v", err)
		}
	}()
	want := orig.Settings
	want.LoginTimeout = "17"
	want.AcceptDNS = map[string]string{"0": "1", "1": "0"}[orig.Settings.AcceptDNS]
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

// TestAuthentication changes the login server and reads it back; an unset
// pre-auth key is not sent, so the stored one is left alone.
func TestAuthentication(t *testing.T) {
	c := testController(t)
	ctx := context.Background()
	orig, err := c.AuthenticationGet(ctx)
	skipIfMissing(t, err, "os-tailscale")
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if _, err := c.AuthenticationSet(ctx, &Authentication{LoginServer: orig.Authentication.LoginServer}); err != nil {
			t.Errorf("restore: %v", err)
		}
	}()
	want := Authentication{LoginServer: "https://hs.example.test"}
	if res, err := c.AuthenticationSet(ctx, &want); err != nil || res.Result != "saved" {
		t.Fatalf("set: %+v, %v", res, err)
	}
	got, err := c.AuthenticationGet(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if got.Authentication.LoginServer != want.LoginServer {
		t.Fatalf("login server %q, want %q", got.Authentication.LoginServer, want.LoginServer)
	}
	if got.Authentication.PreAuthKey != orig.Authentication.PreAuthKey {
		t.Fatalf("pre-auth key changed although none was sent")
	}
}

// TestSubnet adds, reads, updates and deletes an advertised subnet.
func TestSubnet(t *testing.T) {
	c := testController(t)
	ctx := context.Background()
	if _, err := c.SettingsGet(ctx); err != nil {
		skipIfMissing(t, err, "os-tailscale")
		t.Fatal(err)
	}
	s := &Subnet{Subnet: "10.123.0.0/24", Description: "opnsense-go test"}
	id, err := c.AddSubnet(ctx, s)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = c.DeleteSubnet(ctx, id) }()
	got, err := c.GetSubnet(ctx, id)
	if err != nil || !reflect.DeepEqual(got, s) {
		t.Fatalf("get: %+v, %v; want %+v", got, err, s)
	}
	s.Description = "opnsense-go test, updated"
	if err := c.UpdateSubnet(ctx, id, s); err != nil {
		t.Fatal(err)
	}
	if got, err = c.GetSubnet(ctx, id); err != nil || got.Description != s.Description {
		t.Fatalf("after update: %+v, %v", got, err)
	}
	if err := c.DeleteSubnet(ctx, id); err != nil {
		t.Fatal(err)
	}
	if _, err := c.GetSubnet(ctx, id); err == nil {
		t.Fatal("subnet still there after delete")
	}
}
