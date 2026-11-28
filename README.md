# Riso Clube

Loja de zines independentes com checkout Pix em sandbox, planejado para o gateway Juntos Se Faz.

## Execução local

1. Copie `.env.example` para `.env` e defina `POSTGRES_PASSWORD` para o banco local. `POSTGRES_DB` e `POSTGRES_USER` podem usar os valores do exemplo.
2. Rode `docker compose up --build`.
3. Abra o [Swagger UI](http://localhost:8080/docs) ou confira `curl.exe -i http://localhost:8080/health` no Windows (`curl` no Linux).

`GET /health` responde `200` quando o PostgreSQL está acessível e `503` com Problem Details se a conexão falhar. O OpenAPI fica em `/openapi.json`. Em `docker compose logs -f app`, procure o valor de `X-Request-ID` retornado para localizar o registro da chamada.

## Conta de demonstração

Preencha `DEMO_EMAIL` e `DEMO_PASSWORD` no `.env` antes de subir o Compose. A senha deve ter de 12 a 128 bytes. Na inicialização, Goose aplica as migrações e a aplicação cria a conta se o e-mail ainda não existir. Esses valores provisionam a conta inicial; mudar a variável de senha não altera uma conta já cadastrada. Sem as duas variáveis, a aplicação sobe sem criar uma conta.

No Swagger, use `POST /api/auth/session` com `email` e `password`. O navegador guarda o cookie `HttpOnly`; use `GET /api/auth/session` para consultar a conta e `DELETE /api/auth/session` para revogar a sessão. A sessão expira em 12 horas. Abra a aplicação pela origem definida em `PUBLIC_ORIGIN` (por padrão `http://localhost:8080`); no deploy, configure a origem pública HTTPS para ativar o cookie `Secure`.

## Verificação

Na pasta `backend/`, rode `go test ./...`. A suíte em `backend/tests/` cobre a saúde da API, os logs de acesso, a rejeição segura de solicitações de login e o cliente do Juntos Se Faz com um servidor HTTP local.

Para regenerar as consultas do sqlc, rode `sqlc generate` em `backend/` com sqlc `1.31.1`.
