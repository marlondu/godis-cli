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

func TestStoreReadsLegacyCacheButWritesToNewPath(t *testing.T) {
	dir := t.TempDir()
	legacy := filepath.Join(dir, "old", "cli.cache")
	current := filepath.Join(dir, ".godis-cli", "servers.json")
	for _, p := range []string{filepath.Dir(legacy), filepath.Dir(current)} {
		if err := os.MkdirAll(p, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(legacy, []byte("old-host:127.0.0.1:6379:\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	s := &Store{path: current, fallbacks: []string{legacy}}
	var out bytes.Buffer
	if err := s.List(&out); err != nil {
		t.Fatalf("List: %v", err)
	}
	if !strings.Contains(out.String(), `"name": "old-host"`) {
		t.Errorf("legacy colon-format server not read:\n%s", out.String())
	}

	if err := s.Add("new-host", "10.0.0.1", 6379, ""); err != nil {
		t.Fatalf("Add: %v", err)
	}
	data, err := os.ReadFile(current)
	if err != nil {
		t.Errorf("expected new JSON cache file: %v", err)
	} else if !json.Valid(data) || !strings.Contains(string(data), `"name": "new-host"`) {
		t.Errorf("unexpected new cache contents:\n%s", data)
	}
	fresh := NewStoreAt(current)
	out.Reset()
	if err := fresh.List(&out); err != nil {
		t.Fatalf("List from new path: %v", err)
	}
	if !strings.Contains(out.String(), `"name": "new-host"`) || !strings.Contains(out.String(), `"name": "old-host"`) {
		t.Errorf("migrated servers not persisted:\n%s", out.String())
	}
}

func TestStoreOperationsReturnErrors(t *testing.T) {
	s := NewStoreAt(filepath.Join(t.TempDir(), "missing-dir", "cli.cache"))
	if err := s.Add("x", "host", 6379, ""); err == nil {
		t.Error("Add should fail when the cache cannot be written")
	}
	if err := s.Update("x", "", 6379, ""); err == nil {
		t.Error("Update should report a missing server")
	}
}
