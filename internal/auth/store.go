package auth

import (
	"encoding/json"
	"os"
	"path/filepath"
	"time"
)

type SessionEntry struct {
	Token   string `json:"token"`
	Expires string `json:"expires,omitempty"`
}

type File struct {
	Server   string                  `json:"server"`
	Sessions map[string]SessionEntry `json:"sessions"`
}

func StorePath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return filepath.Join(".config", "domino", "auth.json"), nil
	}
	return filepath.Join(dir, "domino", "auth.json"), nil
}

func Load() (*File, error) {
	path, err := StorePath()
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return &File{Sessions: map[string]SessionEntry{}}, nil
		}
		return nil, err
	}
	var f File
	if err := json.Unmarshal(data, &f); err != nil {
		return nil, err
	}
	if f.Sessions == nil {
		f.Sessions = map[string]SessionEntry{}
	}
	return &f, nil
}

func Save(f *File) error {
	path, err := StorePath()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	data, err := json.MarshalIndent(f, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o600)
}

func SetToken(server, provider, token, expires string) error {
	f, err := Load()
	if err != nil {
		return err
	}
	f.Server = server
	f.Sessions[provider] = SessionEntry{Token: token, Expires: expires}
	return Save(f)
}

func Clear(provider string) error {
	f, err := Load()
	if err != nil {
		return err
	}
	delete(f.Sessions, provider)
	return Save(f)
}

func Has(provider string) bool {
	f, err := Load()
	if err != nil {
		return false
	}
	e, ok := f.Sessions[provider]
	return ok && e.Token != ""
}

func Token(provider string) (string, string, bool) {
	f, err := Load()
	if err != nil || f.Server == "" {
		return "", "", false
	}
	e, ok := f.Sessions[provider]
	return f.Server, e.Token, ok && e.Token != ""
}

func LinkedProviders() []string {
	f, err := Load()
	if err != nil {
		return nil
	}
	var out []string
	for p, e := range f.Sessions {
		if e.Token != "" {
			out = append(out, p)
		}
	}
	return out
}

func ParseExpires(s string) time.Time {
	if s == "" {
		return time.Time{}
	}
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		return time.Time{}
	}
	return t
}
