package main

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"sync"
)

// A demo bank's customers sign in here. The passwords are kept as SHA-256: a demo, not a model of how to store them.

var errWrongCredentials = errors.New("wrong user or password")

// Sessions knows the customers and the sessions they have opened.
type Sessions struct {
	mu     sync.Mutex
	users  map[string]string // user → SHA-256 of the password
	tokens map[string]string // token → user
}

func NewSessions(users map[string]string) *Sessions {
	return &Sessions{users: users, tokens: map[string]string{}}
}

// SignIn opens a session for a user whose password matches, and returns its token.
func (s *Sessions) SignIn(user, password string) (string, error) {
	want, ok := s.users[user]
	sum := sha256.Sum256([]byte(password))
	if !ok || subtle.ConstantTimeCompare([]byte(want), []byte(hex.EncodeToString(sum[:]))) != 1 {
		return "", errWrongCredentials
	}
	raw := make([]byte, 16)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}
	token := hex.EncodeToString(raw)
	s.mu.Lock()
	s.tokens[token] = user
	s.mu.Unlock()
	return token, nil
}

// seedUsers: the demo customers, all with the password "demo".
func seedUsers() map[string]string {
	sum := sha256.Sum256([]byte("demo"))
	demo := hex.EncodeToString(sum[:])
	return map[string]string{"ana.ruiz": demo, "bruno.costa": demo, "carla.mendes": demo, "david.ortega": demo}
}
