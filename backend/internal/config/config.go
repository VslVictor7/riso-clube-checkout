package config

import (
	"errors"
	"fmt"
	"net/netip"
	"net/url"
	"os"
	"strings"
	"unicode"

	"github.com/jackc/pgx/v5"
)

// Config reúne a configuração lida na inicialização.
type Config struct {
	HTTPAddr            string
	PublicOrigin        string
	TrustedProxyIP      netip.Addr
	FrontendDir         string
	Database            *pgx.ConnConfig
	DemoEmail           string
	DemoPassword        string
	PaymentMode         string
	PagsmileAppID       string
	PagsmileSecurityKey string
	PagsmileNotifyURL   string
}

// Load valida as variáveis fornecidas pelo ambiente do processo.
func Load() (Config, error) {
	for _, name := range []string{"PGHOST", "PGDATABASE", "PGUSER", "PGPASSWORD"} {
		if os.Getenv(name) == "" {
			return Config{}, fmt.Errorf("variável %s obrigatória", name)
		}
	}

	// A mensagem do driver pode incluir parâmetros de conexão.
	database, err := pgx.ParseConfig("")
	if err != nil {
		return Config{}, errors.New("configuração do PostgreSQL inválida")
	}

	addr := os.Getenv("HTTP_ADDR")
	if addr == "" {
		addr = ":8080"
	}
	origin := os.Getenv("PUBLIC_ORIGIN")
	if origin == "" {
		origin = "http://localhost:8080"
	}
	parsed, err := url.Parse(origin)
	if err != nil || parsed.Hostname() == "" || (parsed.Scheme != "http" && parsed.Scheme != "https") ||
		origin != parsed.Scheme+"://"+parsed.Host {
		return Config{}, errors.New("PUBLIC_ORIGIN deve conter apenas esquema, host e porta opcional")
	}
	var trustedProxyIP netip.Addr
	if proxy := os.Getenv("TRUSTED_PROXY_IP"); proxy != "" {
		trustedProxyIP, err = netip.ParseAddr(proxy)
		if err != nil || trustedProxyIP.Zone() != "" {
			return Config{}, errors.New("TRUSTED_PROXY_IP deve ser um endereço IPv4 ou IPv6 sem porta")
		}
	}
	demoEmail, demoPassword := os.Getenv("DEMO_EMAIL"), os.Getenv("DEMO_PASSWORD")
	if (demoEmail == "") != (demoPassword == "") {
		return Config{}, errors.New("configure DEMO_EMAIL e DEMO_PASSWORD juntos")
	}
	mode := os.Getenv("PAYMENT_GATEWAY")
	if mode == "" {
		mode = "local"
	}
	if mode != "local" && mode != "pagsmile" {
		return Config{}, errors.New("PAYMENT_GATEWAY deve ser local ou pagsmile")
	}
	cfg := Config{
		HTTPAddr: addr, PublicOrigin: origin, FrontendDir: os.Getenv("FRONTEND_DIR"), Database: database,
		TrustedProxyIP: trustedProxyIP,
		DemoEmail:      demoEmail, DemoPassword: demoPassword,
		PaymentMode: mode,
	}
	if mode == "pagsmile" {
		cfg.PagsmileAppID = os.Getenv("PAGSMILE_APP_ID")
		cfg.PagsmileSecurityKey = os.Getenv("PAGSMILE_SECURITY_KEY")
		cfg.PagsmileNotifyURL = os.Getenv("PAGSMILE_NOTIFY_URL")

		if cfg.PagsmileAppID == "" || len(cfg.PagsmileAppID) > 32 || strings.Contains(cfg.PagsmileAppID, ":") ||
			strings.ContainsFunc(cfg.PagsmileAppID, unicode.IsSpace) || strings.ContainsFunc(cfg.PagsmileAppID, unicode.IsControl) {
			return Config{}, errors.New("PAGSMILE_APP_ID obrigatório e deve ser um App ID válido do sandbox")
		}
		if cfg.PagsmileSecurityKey == "" || strings.ContainsFunc(cfg.PagsmileSecurityKey, unicode.IsSpace) ||
			strings.ContainsFunc(cfg.PagsmileSecurityKey, unicode.IsControl) {
			return Config{}, errors.New("PAGSMILE_SECURITY_KEY obrigatória e deve ser uma chave válida do sandbox")
		}
		notify, err := url.Parse(cfg.PagsmileNotifyURL)
		if err != nil || notify.Scheme != "https" || notify.Hostname() == "" || notify.User != nil || notify.Fragment != "" {
			return Config{}, errors.New("PAGSMILE_NOTIFY_URL deve ser uma URL HTTPS sem credenciais ou fragmento")
		}
	}
	return cfg, nil
}
