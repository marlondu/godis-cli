package core

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

// RedisServer is one saved Redis connection. Auth holds an encrypted password.
type RedisServer struct {
	Name string `json:"name"`
	Host string `json:"host"`
	Port int    `json:"port"`
	Auth string `json:"auth"`
}

// String renders the server as indented JSON.
func (rs RedisServer) String() string {
	data, _ := json.MarshalIndent(rs, "", "  ") // these fields always marshal
	return string(data)
}

// Store owns the on-disk server list. Load happens lazily on first use.
type Store struct {
	path    string
	servers []RedisServer
	loaded  bool
}

// NewStore opens the current user's server list under ~/.godis-cli/.
func NewStore() (*Store, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("find home directory: %w", err)
	}
	dir := filepath.Join(home, ".godis-cli")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, fmt.Errorf("create %s: %w", dir, err)
	}
	return &Store{path: filepath.Join(dir, "servers.json")}, nil
}

// NewStoreAt opens a store at an explicit path, primarily for tests.
func NewStoreAt(path string) *Store {
	return &Store{path: path}
}

func (s *Store) load() error {
	if s.loaded {
		return nil
	}
	f, err := os.Open(s.path)
	if errors.Is(err, os.ErrNotExist) {
		s.loaded = true
		return nil
	}
	if err != nil {
		return fmt.Errorf("open %s: %w", s.path, err)
	}
	defer f.Close()

	if err := json.NewDecoder(f).Decode(&s.servers); err != nil {
		return fmt.Errorf("decode %s: %w", s.path, err)
	}
	if s.servers == nil {
		s.servers = []RedisServer{}
	}
	s.loaded = true
	return nil
}

func (s *Store) save() error {
	servers := s.servers
	if servers == nil {
		servers = []RedisServer{}
	}
	data, err := json.MarshalIndent(servers, "", "  ")
	if err != nil {
		return fmt.Errorf("encode servers: %w", err)
	}
	data = append(data, '\n')
	if err := os.WriteFile(s.path, data, 0o600); err != nil {
		return fmt.Errorf("write %s: %w", s.path, err)
	}
	return nil
}

// List writes every saved server to out.
func (s *Store) List(out io.Writer) error {
	if err := s.load(); err != nil {
		return err
	}
	fmt.Fprintln(out, "Servers(Name:Host):")
	for _, srv := range s.servers {
		fmt.Fprintln(out, srv.String())
	}
	return nil
}

// Info writes one saved server's configuration to out.
func (s *Store) Info(name string, out io.Writer) error {
	srv, err := s.Find(name)
	if err != nil {
		return err
	}
	fmt.Fprintln(out, srv.String())
	return nil
}

// Find returns the saved server with the given name.
func (s *Store) Find(name string) (RedisServer, error) {
	if err := s.load(); err != nil {
		return RedisServer{}, err
	}
	for _, srv := range s.servers {
		if srv.Name == name {
			return srv, nil
		}
	}
	return RedisServer{}, fmt.Errorf("server %q not found", name)
}

// Add saves a new server. An empty name defaults to the host.
func (s *Store) Add(name, host string, port int, auth string) error {
	if host == "" {
		return errors.New("host is required; use -h to specify it")
	}
	if name == "" {
		name = host
	}
	if err := s.load(); err != nil {
		return err
	}
	for _, srv := range s.servers {
		if srv.Name == name || (srv.Host == host && srv.Port == port) {
			return fmt.Errorf("name %q or server %s:%d already exists", name, host, port)
		}
	}
	s.servers = append(s.servers, RedisServer{
		Name: name, Host: host, Port: port, Auth: Encrypt(auth),
	})
	return s.save()
}

// KeepPort tells Update to leave the stored port alone; -p was not passed.
const KeepPort = -1

// Update changes the server matching name (or host:port) with the given values.
// An empty host/auth leaves that field unchanged; KeepPort leaves the port alone.
func (s *Store) Update(name, host string, port int, auth string) error {
	if err := s.load(); err != nil {
		return err
	}
	for i := range s.servers {
		srv := &s.servers[i]
		if !((srv.Host == host && srv.Port == port) || (name != "" && srv.Name == name)) {
			continue
		}
		if name != "" {
			srv.Name = name
		}
		if host != "" {
			srv.Host = host
		}
		if port != KeepPort {
			srv.Port = port
		}
		if auth != "" {
			srv.Auth = Encrypt(auth)
		}
		return s.save()
	}
	return fmt.Errorf("name %q or host %q not found", name, host)
}

// Remove deletes the server matching name and/or host. At least one is required.
func (s *Store) Remove(name, host string) error {
	if name == "" && host == "" {
		return errors.New("specify -n and/or -h to remove a server")
	}
	if err := s.load(); err != nil {
		return err
	}
	kept := s.servers[:0]
	for _, srv := range s.servers {
		if name != "" && srv.Name != name {
			kept = append(kept, srv)
			continue
		}
		if host != "" && srv.Host != host {
			kept = append(kept, srv)
		}
	}
	s.servers = kept
	return s.save()
}
