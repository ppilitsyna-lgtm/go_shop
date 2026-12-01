package secret

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"net/http"
	"shop/domain"
	"sync"
)

type Secret struct {
	mu     sync.Mutex
	tokens map[string]domain.User
}

func New() *Secret {
	return &Secret{tokens: map[string]domain.User{}}
}

func (s *Secret) Issue(usr *domain.User) (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	token := hex.EncodeToString(b)
	s.mu.Lock()
	s.tokens[token] = domain.User{Id: usr.Id, Login: usr.Login, Role: usr.Role}
	s.mu.Unlock()
	return token, nil
}

func (s *Secret) Parse(token string) (domain.User, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	usr, ok := s.tokens[token]
	if !ok {
		return domain.User{}, errors.New("токен не найден")
	}
	return usr, nil
}

func (s *Secret) Delete(token string) {
	s.mu.Lock()
	delete(s.tokens, token)
	s.mu.Unlock()
}

func Token(r *http.Request) string {
	if t := r.Header.Get("Authorization"); t != "" {
		return t
	}
	if c, err := r.Cookie("token"); err == nil {
		return c.Value
	}
	return ""
}
