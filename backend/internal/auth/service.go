package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"errors"
	"net/mail"
	"strings"
	"time"

	"golang.org/x/crypto/argon2"
)

var (
	ErrUnauthorized = errors.New("credenciais ou sessão inválidas")
	ErrInvalidInput = errors.New("e-mail ou senha em formato inválido")
	ErrBusy         = errors.New("autenticação ocupada")
)

// SessionTTL é a validade da sessão a partir do login.
const SessionTTL = 12 * time.Hour

// User identifica a conta, sem seus dados de autenticação.
type User struct {
	ID    int64  `json:"id" doc:"Identificador da conta." example:"1"`
	Email string `json:"email" doc:"E-mail da conta." format:"email" example:"demo@example.com"`
}

// Credentials são os dados necessários para verificar uma senha.
type Credentials struct {
	UserID int64
	Salt   []byte
	Hash   []byte
}

// Store é o conjunto de operações de persistência necessárias à autenticação.
type Store interface {
	InsertDemoUser(ctx context.Context, email string, salt, hash []byte) error
	FindCredentials(ctx context.Context, email string) (Credentials, error)
	InsertSession(ctx context.Context, tokenHash []byte, userID int64, expiresAt time.Time) error
	FindSessionUser(ctx context.Context, tokenHash []byte) (User, error)
	DeleteSession(ctx context.Context, tokenHash []byte) error
}

// Service verifica credenciais e administra sessões revogáveis.
type Service struct {
	store     Store
	hashSlots chan struct{}
}

// New conecta as regras de autenticação ao armazenamento.
func New(store Store) *Service {
	return &Service{store: store, hashSlots: make(chan struct{}, 4)}
}

// ProvisionDemo insere a conta inicial se ela ainda não existir.
func (s *Service) ProvisionDemo(ctx context.Context, email, password string) error {
	email = normalizeEmail(email)
	if email == "" || len(password) < 12 || len(password) > 128 {
		return ErrInvalidInput
	}
	var salt [16]byte
	rand.Read(salt[:])
	return s.store.InsertDemoUser(ctx, email, salt[:], passwordHash(password, salt[:]))
}

// Login emite um token opaco e persiste somente seu hash.
func (s *Service) Login(ctx context.Context, email, password string) (User, string, error) {
	email = normalizeEmail(email)
	if email == "" || len(password) == 0 || len(password) > 128 {
		return User{}, "", ErrInvalidInput
	}
	// Cada hash usa memória. Limita o custo concorrente sem enfileirar tentativas.
	select {
	case s.hashSlots <- struct{}{}:
		defer func() { <-s.hashSlots }()
	default:
		return User{}, "", ErrBusy
	}

	credentials, err := s.store.FindCredentials(ctx, email)
	if errors.Is(err, ErrUnauthorized) {
		// Executa o mesmo cálculo para contas inexistentes.
		credentials = Credentials{Salt: make([]byte, 16), Hash: make([]byte, 32)}
	} else if err != nil {
		return User{}, "", err
	}
	match := subtle.ConstantTimeCompare(passwordHash(password, credentials.Salt), credentials.Hash)
	if err != nil || match != 1 {
		return User{}, "", ErrUnauthorized
	}

	token := rand.Text()
	digest := sha256.Sum256([]byte(token))
	if err := s.store.InsertSession(ctx, digest[:], credentials.UserID, time.Now().Add(SessionTTL)); err != nil {
		return User{}, "", err
	}
	return User{ID: credentials.UserID, Email: email}, token, nil
}

// CurrentUser busca uma sessão ainda válida.
func (s *Service) CurrentUser(ctx context.Context, token string) (User, error) {
	if token == "" {
		return User{}, ErrUnauthorized
	}
	digest := sha256.Sum256([]byte(token))
	return s.store.FindSessionUser(ctx, digest[:])
}

// Logout revoga a sessão. Repetir a operação é seguro.
func (s *Service) Logout(ctx context.Context, token string) error {
	if token == "" {
		return nil
	}
	digest := sha256.Sum256([]byte(token))
	return s.store.DeleteSession(ctx, digest[:])
}

func normalizeEmail(email string) string {
	email = strings.ToLower(strings.TrimSpace(email))
	if len(email) > 254 {
		return ""
	}
	address, err := mail.ParseAddress(email)
	if err != nil || address.Address != email {
		return ""
	}
	return email
}

func passwordHash(password string, salt []byte) []byte {
	return argon2.IDKey([]byte(password), salt, 2, 19*1024, 1, 32)
}
