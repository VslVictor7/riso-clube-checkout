package config

import (
	"errors"
	"fmt"
	"net/url"
	"os"

	"github.com/jackc/pgx/v5"
)

// Config reúne a configuração lida na inicialização.
type Config struct {
	HTTPAddr     string
	PublicOrigin string
	Database     *pgx.ConnConfig
	DemoEmail    string
	DemoPassword string
	PaymentMode  string
	GatewayToken string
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
	demoEmail, demoPassword := os.Getenv("DEMO_EMAIL"), os.Getenv("DEMO_PASSWORD")
	if (demoEmail == "") != (demoPassword == "") {
		return Config{}, errors.New("configure DEMO_EMAIL e DEMO_PASSWORD juntos")
	}
	mode := os.Getenv("PAYMENT_GATEWAY")
	if mode == "" {
		mode = "local"
	}
	if mode != "local" && mode != "sandbox" {
		return Config{}, errors.New("PAYMENT_GATEWAY deve ser local ou sandbox")
	}
	return Config{
		HTTPAddr: addr, PublicOrigin: origin, Database: database,
		DemoEmail: demoEmail, DemoPassword: demoPassword,
		PaymentMode: mode, GatewayToken: os.Getenv("JUNTOS_SE_FAZ_TOKEN"),
	}, nil
}
