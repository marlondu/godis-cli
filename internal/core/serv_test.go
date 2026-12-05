package core

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestStoreAddListInfoUpdateRemove(t *testing.T) {
	s := NewStoreAt(filepath.Join(t.TempDir(), "servers.json"))
	var out bytes.Buffer

	if err := s.List(&out); err != nil {
		t.Fatalf("List on missing file: %v", err)
	}
	if err := s.Add("local", "127.0.0.1", 6379, "secret"); err != nil {
		t.Fatalf("Add: %v", err)
	}
	if err := s.Add("v6", "::1", 6380, ""); err != nil {
		t.Fatalf("Add IPv6: %v", err)
	}
	if err := s.Add("local", "other", 6379, ""); err == nil {
		t.Error("duplicate name should be rejected")
	}

	out.Reset()
	if err := s.List(&out); err != nil {
		t.Fatalf("List: %v", err)
	}
	if !strings.Contains(out.String(), `"name": "local"`) || !strings.Contains(out.String(), `"host": "::1"`) {
		t.Errorf("List output missing servers:\n%s", out.String())
	}

	srv, err := s.Find("local")
	if err != nil {
		t.Fatalf("Find: %v", err)
	}
	if Decrypt(srv.Auth) != "secret" {
		t.Errorf("stored password = %q", srv.Auth)
	}

	// Reload from disk to prove JSON persistence.
	reloaded := NewStoreAt(s.path)
	out.Reset()
	if err := reloaded.List(&out); err != nil {
		t.Fatalf("List after reload: %v", err)
	}
	if !strings.Contains(out.String(), `"host": "::1"`) {
		t.Errorf("IPv6 server lost on reload:\n%s", out.String())
	}

	if err := s.Update("local", "", KeepPort, "new-secret"); err != nil {
		t.Fatalf("Update without -p: %v", err)
	}
	srv, err = s.Find("local")
	if err != nil {
		t.Fatal(err)
	}
	if srv.Port != 6379 || Decrypt(srv.Auth) != "new-secret" {
		t.Errorf("Update changed wrong fields: %+v", srv)
	}

	if err := s.Remove("local", ""); err != nil {
		t.Fatalf("Remove: %v", err)
	}
	if _, err := s.Find("local"); err == nil {
		t.Error("removed server still found")
	}
	if err := s.Remove("", ""); err == nil {
		t.Error("empty Remove should be rejected instead of wiping the list")
	}

	data, err := os.ReadFile(s.path)
	if err != nil {
		t.Fatal(err)
	}
	var saved []RedisServer
	if err := json.Unmarshal(data, &saved); err != nil {
		t.Fatalf("cache is not JSON: %v\n%s", err, data)
	}
	if len(saved) != 1 || saved[0].Name != "v6" || saved[0].Host != "::1" || saved[0].Port != 6380 {
		t.Errorf("unexpected saved servers: %+v", saved)
	}
}

func TestStoreOperationsReturnErrors(t *testing.T) {
	s := NewStoreAt(filepath.Join(t.TempDir(), "missing-dir", "servers.json"))
	if err := s.Add("x", "host", 6379, ""); err == nil {
		t.Error("Add should fail when the cache cannot be written")
	}
	if err := s.Update("x", "", 6379, ""); err == nil {
		t.Error("Update should report a missing server")
	}
}
