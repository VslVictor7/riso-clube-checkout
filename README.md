# Riso Clube

Loja de zines independentes com checkout Pix simulado e integração com o sandbox do Juntos Se Faz.

## Execução local

1. Copie `.env.example` para `.env` e defina `POSTGRES_PASSWORD` para o banco local. `POSTGRES_DB` e `POSTGRES_USER` podem usar os valores do exemplo.
2. Rode `docker compose up --build`.
3. Abra o [Swagger UI](http://localhost:8080/docs) ou confira `curl.exe -i http://localhost:8080/health` no Windows (`curl` no Linux).

`GET /health` responde `200` quando o PostgreSQL está acessível e `503` com Problem Details se a conexão falhar. O OpenAPI fica em `/openapi.json`. Em `docker compose logs -f app`, procure o valor de `X-Request-ID` retornado para localizar o registro da chamada.

## Conta de demonstração

Preencha `DEMO_EMAIL` e `DEMO_PASSWORD` no `.env` antes de subir o Compose. A senha deve ter de 12 a 128 bytes. Na inicialização, Goose aplica as migrações e a aplicação cria a conta se o e-mail ainda não existir. Esses valores provisionam a conta inicial; mudar a variável de senha não altera uma conta já cadastrada. Sem as duas variáveis, a aplicação sobe sem criar uma conta.

No Swagger, use `POST /api/auth/session` com `email` e `password`. O navegador guarda o cookie `HttpOnly`; use `GET /api/auth/session` para consultar a conta e `DELETE /api/auth/session` para revogar a sessão. A sessão expira em 12 horas. Abra a aplicação pela origem definida em `PUBLIC_ORIGIN` (por padrão `http://localhost:8080`); no deploy, configure a origem pública HTTPS para ativar o cookie `Secure`.

## Criar um Pix simulado

No Swagger, faça login e envie `POST /api/payments` com `Idempotency-Key: compra-01` e o corpo `{"productId":"ruido-de-papel","scenario":"approved"}`. A API calcula o preço em centavos. Uma nova tentativa com resultado do simulador retorna `201`, inclusive se recusada; o código Pix retornado não é pagável.

Use a mesma chave para repetir a tentativa: `200` devolve o resultado já salvo, `202` indica processamento ou resultado sem confirmação, e `409` indica que a chave já foi usada com outro produto ou cenário. Em caso de `502`, repita com a mesma chave para recuperar a tentativa sem chamar o provedor de novo.

`PAYMENT_GATEWAY=local` é o padrão e roda a simulação sem rede. Para usar o Juntos Se Faz, configure `PAYMENT_GATEWAY=sandbox` junto de `JUNTOS_SE_FAZ_TOKEN` no backend. A resposta indica a origem em `source`. A validação no sandbox está pendente; os testes usam dados fictícios e simulação local.

## Histórico de pagamentos

Depois de fazer login no Swagger, use `GET /api/payments` para listar os pagamentos da sua conta, do mais recente ao mais antigo. Uma conta sem pagamentos recebe `200` com `[]`. Use o `id` da criação ou da lista em `GET /api/payments/{id}` para ver os detalhes. Um ID inexistente ou de outra conta retorna `404`; sem sessão válida, ambas as rotas retornam `401`. As consultas leem o PostgreSQL e funcionam no modo `local`.

## Verificação

Na pasta `backend/`, rode `go test ./...`. A suíte em `backend/tests/` cobre a saúde da API, os logs de acesso, a rejeição segura de solicitações de login e o cliente do Juntos Se Faz com um servidor HTTP local.

Para regenerar as consultas do sqlc, rode `sqlc generate` em `backend/` com sqlc `1.31.1`.

Para executar também o teste de concorrência, persistência e acesso ao histórico por conta, aponte `TEST_POSTGRES_DSN` para um PostgreSQL de teste com permissão de criar schemas e rode `go test ./tests/internal/adapters/httpapi -run TestPaymentsWithPostgres`. O teste aplica as migrações em um schema temporário e não chama o Juntos Se Faz.
