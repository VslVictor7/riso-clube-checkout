# Riso Clube

Loja de zines independentes com checkout Pix em sandbox, planejado para o gateway Juntos Se Faz.

## Execução local

1. Copie `.env.example` para `.env` e defina `POSTGRES_PASSWORD` para o banco local. `POSTGRES_DB` e `POSTGRES_USER` podem usar os valores do exemplo.
2. Rode `docker compose up --build`.
3. Abra o [Swagger UI](http://localhost:8080/docs) ou confira `curl.exe -i http://localhost:8080/health` no Windows (`curl` no Linux).

`GET /health` responde `200` quando o PostgreSQL está acessível e `503` com Problem Details se a conexão falhar. O OpenAPI fica em `/openapi.json`. Em `docker compose logs -f app`, procure o valor de `X-Request-ID` retornado para localizar o registro da chamada.

## Verificação

Na pasta `backend/`, rode `go test ./...`. A suíte fica em `backend/tests/` e espelha os pacotes testados. Ela cobre os status `200`, `404` e `503` da API, os logs de acesso e o cliente do Juntos Se Faz com um servidor HTTP local.
