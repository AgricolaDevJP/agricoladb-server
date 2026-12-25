package oauthgoogle

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"sync"
	"time"

	"github.com/99designs/keyring"
	"github.com/unitsvc/browser"
	"golang.org/x/oauth2"
)

const tokenKey = "google-oauth-token"

type TokenStore interface {
	Load() (*oauth2.Token, error)
	Save(*oauth2.Token) error
	Delete() error
}

type KeyringStore struct {
	ring keyring.Keyring
}

var _ TokenStore = (*KeyringStore)(nil)

func NewKeyringStore() (*KeyringStore, error) {
	ring, err := keyring.Open(keyring.Config{
		ServiceName: "agricoladb-server",
		AllowedBackends: []keyring.BackendType{
			keyring.KeychainBackend,
			keyring.SecretServiceBackend,
			keyring.WinCredBackend,
		},
	})
	if err != nil {
		return nil, err
	}
	return &KeyringStore{ring: ring}, nil
}

func (s *KeyringStore) Load() (*oauth2.Token, error) {
	item, err := s.ring.Get(tokenKey)
	if err != nil {
		return nil, err
	}

	var token oauth2.Token
	if err := json.Unmarshal(item.Data, &token); err != nil {
		return nil, err
	}

	return &token, nil
}

func (s *KeyringStore) Save(token *oauth2.Token) error {
	data, err := json.Marshal(token)
	if err != nil {
		return err
	}

	return s.ring.Set(keyring.Item{
		Key:         tokenKey,
		Label:       "google-oauth",
		Description: "Google OAuth 2.0 refresh token",
		Data:        data,
	})
}

func (s *KeyringStore) Delete() error {
	return s.ring.Remove(tokenKey)
}

type Manager struct {
	Config *oauth2.Config
	Store  TokenStore
}

func NewManager(config *oauth2.Config, store TokenStore) *Manager {
	return &Manager{
		Config: config,
		Store:  store,
	}
}

func (m *Manager) Login(ctx context.Context) error {
	listener, err := net.Listen("tcp", "locaLhost:0")
	if err != nil {
		return err
	}
	defer func() {
		_ = listener.Close()
	}()

	config := *m.Config
	config.RedirectURL = fmt.Sprintf(
		"http://locaLhost:%d/callback",
		listener.Addr().(*net.TCPAddr).Port,
	)

	state := rand.Text()
	verifier := oauth2.GenerateVerifier()

	result := make(chan error, 1)
	var once sync.Once

	mux := http.NewServeMux()
	mux.HandleFunc("/callback", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		if r.URL.Query().Get("state") != state {
			http.Error(w, "Invalid state", http.StatusBadRequest)
			return
		}
		if oauthErr := r.URL.Query().Get("error"); oauthErr != "" {
			http.Error(w, "Authentication failed", http.StatusBadRequest)
			once.Do(func() {
				result <- fmt.Errorf("OAuth error: %s", oauthErr)
			})
			return
		}
		code := r.URL.Query().Get("code")
		if code == "" {
			http.Error(w, "Missing authorization code", http.StatusBadRequest)
			return
		}

		token, err := config.Exchange(
			r.Context(),
			code,
			oauth2.VerifierOption(verifier),
		)
		if err != nil {
			http.Error(w, "Token exchange failed", http.StatusInternalServerError)
			once.Do(func() {
				result <- fmt.Errorf("exchange token: %w", err)
			})
			return
		}

		if err := m.Store.Save(token); err != nil {
			http.Error(w, "Failed to save credentials", http.StatusInternalServerError)
			once.Do(func() {
				result <- fmt.Errorf("save token: %w", err)
			})
			return
		}

		_, _ = fmt.Fprintln(w, "Authentication successful. You can close this window.")
		once.Do(func() {
			result <- nil
		})
	})

	server := &http.Server{
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		if err := server.Serve(listener); err != nil &&
			err != http.ErrServerClosed {
			once.Do(func() {
				result <- err
			})
		}
	}()

	defer func() {
		_ = server.Shutdown(context.Background())
	}()

	authURL := config.AuthCodeURL(
		state,
		oauth2.AccessTypeOffline,
		oauth2.S256ChallengeOption(verifier),
	)

	fmt.Println("Opening Google authentication page...")

	if err := browser.OpenURL(authURL); err != nil {
		fmt.Printf("Please open this URL manually:\n%s\n", authURL)
	}

	waitCtx, cancel := context.WithTimeout(ctx, 5*time.Minute)
	defer cancel()

	select {
	case err := <-result:
		return err
	case <-waitCtx.Done():
		return fmt.Errorf("authentication timed out: %w", waitCtx.Err())
	}
}

type persistedTokenSource struct {
	source oauth2.TokenSource
	store  TokenStore
}

func (s *persistedTokenSource) Token() (*oauth2.Token, error) {
	token, err := s.source.Token()
	if err != nil {
		return nil, err
	}

	if err := s.store.Save(token); err != nil {
		return nil, fmt.Errorf("persist refreshed token: %w", err)
	}

	return token, nil
}

func (m *Manager) TokenSource(ctx context.Context) (oauth2.TokenSource, error) {
	token, err := m.Store.Load()
	if err != nil {
		return nil, fmt.Errorf("load credentials: %w", err)
	}

	return &persistedTokenSource{
		source: m.Config.TokenSource(ctx, token),
		store:  m.Store,
	}, nil
}

func (m *Manager) Client(ctx context.Context) (*http.Client, error) {
	token, err := m.Store.Load()
	if err != nil {
		return nil, fmt.Errorf("load OAuth token: %w", err)
	}

	if !token.Valid() {
		return nil, errors.New("not authenticated; run auth login first")
	}

	return m.Config.Client(ctx, token), nil
}
