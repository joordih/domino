package authserver

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

const (
	StatusPending  = "pending"
	StatusComplete = "complete"
	StatusError    = "error"
)

type ProviderTokens struct {
	AccessToken  string    `json:"access_token"`
	RefreshToken string    `json:"refresh_token,omitempty"`
	ExpiresAt    time.Time `json:"expires_at"`
	AccountID    string    `json:"account_id,omitempty"`
}

type FlowSession struct {
	ID              string         `json:"id"`
	Provider        string         `json:"provider"`
	Status          string         `json:"status"`
	Message         string         `json:"message,omitempty"`
	State           string         `json:"state,omitempty"`
	CodeVerifier    string         `json:"code_verifier,omitempty"`
	RedirectURI     string         `json:"redirect_uri,omitempty"`
	AuthURL         string         `json:"auth_url,omitempty"`
	VerificationURL string         `json:"verification_url,omitempty"`
	UserCode        string         `json:"user_code,omitempty"`
	DeviceAuthID    string         `json:"device_auth_id,omitempty"`
	PollInterval    int            `json:"poll_interval,omitempty"`
	DominoToken     string         `json:"domino_token,omitempty"`
	Tokens          ProviderTokens `json:"tokens,omitempty"`
	CreatedAt       time.Time      `json:"created_at"`
}

type StoredSession struct {
	Provider     string         `json:"provider"`
	DominoToken  string         `json:"domino_token"`
	Tokens       ProviderTokens `json:"tokens"`
	UpdatedAt    time.Time      `json:"updated_at"`
}

type SessionStore struct {
	dir  string
	mu   sync.RWMutex
	flow map[string]*FlowSession
}

func NewSessionStore(dir string) (*SessionStore, error) {
	if dir == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return nil, err
		}
		dir = filepath.Join(home, ".domino-auth", "sessions")
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	return &SessionStore{dir: dir, flow: make(map[string]*FlowSession)}, nil
}

func (s *SessionStore) SaveFlow(f *FlowSession) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.flow[f.ID] = f
	data, err := json.MarshalIndent(f, "", "  ")
	if err != nil {
		return err
	}
	path := filepath.Join(s.dir, "flow_"+f.ID+".json")
	return os.WriteFile(path, data, 0o600)
}

func (s *SessionStore) GetFlow(id string) (*FlowSession, error) {
	s.mu.RLock()
	if f, ok := s.flow[id]; ok {
		s.mu.RUnlock()
		return f, nil
	}
	s.mu.RUnlock()
	path := filepath.Join(s.dir, "flow_"+id+".json")
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var f FlowSession
	if err := json.Unmarshal(data, &f); err != nil {
		return nil, err
	}
	s.mu.Lock()
	s.flow[id] = &f
	s.mu.Unlock()
	return &f, nil
}

func (s *SessionStore) SaveStored(st *StoredSession) error {
	if st.DominoToken == "" {
		return fmt.Errorf("missing domino token")
	}
	st.UpdatedAt = time.Now().UTC()
	data, err := json.MarshalIndent(st, "", "  ")
	if err != nil {
		return err
	}
	path := filepath.Join(s.dir, st.DominoToken+".json")
	return os.WriteFile(path, data, 0o600)
}

func (s *SessionStore) GetByDominoToken(token string) (*StoredSession, error) {
	path := filepath.Join(s.dir, token+".json")
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var st StoredSession
	if err := json.Unmarshal(data, &st); err != nil {
		return nil, err
	}
	return &st, nil
}

func (s *SessionStore) DeleteDominoToken(token string) error {
	path := filepath.Join(s.dir, token+".json")
	err := os.Remove(path)
	if os.IsNotExist(err) {
		return nil
	}
	return err
}

func (s *SessionStore) ListStored() ([]StoredSession, error) {
	entries, err := os.ReadDir(s.dir)
	if err != nil {
		return nil, err
	}
	var out []StoredSession
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		name := e.Name()
		if len(name) < 5 || name[:5] == "flow_" {
			continue
		}
		data, err := os.ReadFile(filepath.Join(s.dir, name))
		if err != nil {
			continue
		}
		var st StoredSession
		if err := json.Unmarshal(data, &st); err != nil {
			continue
		}
		out = append(out, st)
	}
	return out, nil
}
