package config

import (
	"errors"
	"fmt"
	"os"

	"github.com/jackc/pgx/v5"
)

// Config reúne a configuração lida na inicialização.
type Config struct {
	HTTPAddr string
	Database *pgx.ConnConfig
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
	return Config{HTTPAddr: addr, Database: database}, nil
}
