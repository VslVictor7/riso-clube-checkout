# Riso Clube

Loja de zines independentes com checkout Pix no sandbox da Pagsmile e um simulador local para demonstração sem credenciais.

O projeto demonstra o fluxo completo de compra: escolher um zine, entrar na conta, criar um pedido Pix e acompanhar seu status e histórico.

## Demo local sem credenciais da Pagsmile

1. Copie `.env.example` para `.env`. Defina `POSTGRES_PASSWORD`, `DEMO_EMAIL` e `DEMO_PASSWORD` (12 a 128 bytes) e mantenha `PAYMENT_GATEWAY=local`. `POSTGRES_DB` e `POSTGRES_USER` podem usar os valores do exemplo.
2. Rode `docker compose up --build`.
3. Abra a [vitrine](http://localhost:8080/) e entre com a conta de demonstração. Clique em **Comprar**, selecione **Aprovado** e simule o Pix. Use **Nova tentativa** para repetir com **Recusado**.
4. Abra **Minha conta** e confira o status e o valor registrado de cada pedido. Saia da conta para conferir que o histórico deixa de aparecer.

O [Swagger UI](http://localhost:8080/docs) documenta a API. O OpenAPI fica em `/openapi.json`.

## Tecnologias e arquitetura

- **Backend:** Go, Huma, PostgreSQL, Goose e sqlc. O domínio define preço e idempotência; os adaptadores cuidam de HTTP, banco e gateway.
- **Frontend:** React, TypeScript, Vite e Tailwind. O Orval gera o cliente `fetch` e os hooks do TanStack Query a partir do OpenAPI.
- **Execução:** Docker Compose com a aplicação e o PostgreSQL. O Go serve os arquivos do Vite compilado na mesma origem da API.

`GET /health` responde `200` quando o PostgreSQL está acessível e `503` com Problem Details se a conexão falhar. Em `docker compose logs -f app`, procure o valor de `X-Request-ID` retornado para localizar o registro da chamada.

## Desenvolvimento da vitrine

Com a API rodando em `http://localhost:8080`, use Node.js 24 e rode na pasta `frontend/`:

```bash
npm ci
npm run dev
```

Abra `http://localhost:5173`. O Vite encaminha `/api` para o Go. Rode `npm run generate:api` quando o OpenAPI mudar: o Orval atualiza `src/shared/api/generated.ts` com os tipos, as funções `fetch` e os hooks e chaves do TanStack Query. O arquivo gerado está no Git para que o build funcione sem uma API rodando. `npm test`, `npm run lint` e `npm run build` verificam o frontend.

Para testar login e checkout pelo Vite, configure `PUBLIC_ORIGIN=http://localhost:5173` no `.env` e recrie o serviço `app`. Para usar a vitrine servida pelo Go, volte para `PUBLIC_ORIGIN=http://localhost:8080`.

## Conta de demonstração

Preencha `DEMO_EMAIL` e `DEMO_PASSWORD` no `.env` antes de subir o Compose. A senha deve ter de 12 a 128 bytes. Na inicialização, Goose aplica as migrações e a aplicação cria a conta se o e-mail ainda não existir. Esses valores provisionam a conta inicial; mudar a variável de senha não altera uma conta já cadastrada. Sem as duas variáveis, a aplicação sobe sem criar uma conta.

Na vitrine, use **Entrar** no cabeçalho ou entre ao iniciar uma compra. Depois do login, **Minha conta** mostra o histórico e oferece a opção de sair. No Swagger, use `POST /api/auth/session` com `email` e `password`, `GET /api/auth/session` para consultar a conta e `DELETE /api/auth/session` para revogar a sessão. O navegador guarda o cookie `HttpOnly`, e a sessão expira em 12 horas. Abra a aplicação pela origem definida em `PUBLIC_ORIGIN` (por padrão `http://localhost:8080`); no deploy, configure a origem pública HTTPS para ativar o cookie `Secure`.

## Criar um checkout Pix

Na vitrine, clique **Comprar** em um dos zines e entre com a conta de demonstração. No modo `local`, escolha um cenário e clique **Simular pagamento Pix** para ver o resultado. No modo `pagsmile`, clique **Iniciar pagamento Pix**; a tela mostra o link hospedado e oferece **Atualizar status** enquanto necessário. A vitrine consulta o modo ativo em `GET /api/payments/config`, que não expõe credenciais.

Se o navegador perder a resposta ou a aba for recarregada, volte ao mesmo zine e use **Recuperar tentativa**. A aba guarda a chave e o cenário por conta e zine, para que a solicitação recupere o mesmo pedido. A sessão permanece no cookie `HttpOnly`.

No modo Pagsmile, a loja mostra o **valor do pedido**. O checkout hospedado informa eventuais taxas e o total a pagar. O Riso Clube mantém o valor do pedido em centavos e confere esse valor na consulta; pedidos existentes conservam o preço registrado na criação.

No Swagger, faça login e envie `POST /api/payments` com `Idempotency-Key: compra-01`. A API define o preço pelo catálogo e salva o valor em centavos.

- **Local, padrão (`PAYMENT_GATEWAY=local`):** envie `{"productId":"ruido-de-papel","scenario":"approved"}`. Uma tentativa concluída retorna `201`, inclusive se recusada. O código Pix é fictício.
- **Pagsmile (`PAYMENT_GATEWAY=pagsmile`):** defina `PAGSMILE_APP_ID`, `PAGSMILE_SECURITY_KEY` e `PAGSMILE_NOTIFY_URL` no `.env`. Use credenciais autorizadas do sandbox. Envie `{"productId":"ruido-de-papel"}`; `201` retorna `checkoutUrl` e status `pending`. Abra a URL para acessar o checkout hospedado. O Riso Clube não coleta CPF e abrir o link não confirma o pagamento.

Use a mesma chave para repetir a tentativa: `200` devolve o resultado salvo, `202` indica processamento ou resultado sem confirmação, e `409` indica uso da chave com outros dados. Em caso de `502`, repita com a mesma chave para recuperar a tentativa local e seu `id`, sem disparar outra criação.

`PAGSMILE_NOTIFY_URL` é um campo HTTPS exigido pela Pagsmile. No teste avulso de criação e consulta, `https://example.invalid/pagsmile/notify` foi aceito como placeholder; ele não recebe notificações. A aplicação atualiza o status pela consulta explícita. Se a criação perdeu a resposta, a consulta pode recuperar o estado e o `providerId`, mas a Pagsmile não devolve o link de checkout em `/trade/query`.

### O que foi verificado no sandbox

O candidato iniciou o Pix pelo Riso Clube, abriu o checkout hospedado e consultou o mesmo pedido pela aplicação. Nenhum Pix real foi pago.

| Verificação | Resultado observado |
| --- | --- |
| Criação (`/trade/create`) | O sandbox devolveu a referência do provedor e o link hospedado. |
| Consulta (`/trade/query`) | A consulta confirmou a referência, a moeda e o valor do pedido. A aplicação exibiu `pending`. |
| Total exibido | Em um pedido de R$ 19,00, a seção **Detalhes** informou R$ 0,10 de taxa Pix, totalizando R$ 19,10. A porcentagem exibida naquele teste não é usada no código. |

A liquidação e a entrega de webhooks não foram validadas. Os testes automatizados verificam a transição a partir de uma resposta `SUCCESS` simulada.

## Histórico de pagamentos

Abra **Minha conta** para ver zine, data, valor registrado e status, do pedido mais recente ao mais antigo. A lista é consultada ao abrir e mostra o último status salvo. Pela API, `GET /api/payments` lista os pagamentos da conta autenticada e `GET /api/payments/{id}` consulta um pedido específico; ambas leem o PostgreSQL sem chamar a Pagsmile. Um ID inexistente ou de outra conta retorna `404`; sem sessão válida, ambas retornam `401`.

Use `POST /api/payments/{id}/refresh` (sem corpo) para atualizar um Pix Pagsmile pendente ou sem confirmação. A API consulta `/trade/query` pela referência salva, verifica a identidade e o valor do pedido e persiste o status: `INITIAL` e `PROCESSING` continuam como `pending`, `SUCCESS` vira `approved`, `REFUSED` vira `declined` e `CANCEL` ou `EXPIRED` vira `failed`. Se o gateway falhar, a rota responde `502` e preserva o estado salvo. Pagamentos do simulador e registros legados (`source: sandbox`) continuam disponíveis no histórico.

## Verificação

Na pasta `backend/`, rode `go test ./...` e `go vet ./...`. Os testes do cliente Pagsmile usam um servidor HTTP local com dados fictícios.

Para regenerar as consultas do sqlc, rode `sqlc generate` em `backend/` com sqlc `1.31.1`.

Para executar também o teste de concorrência, persistência e acesso por conta, aponte `TEST_POSTGRES_DSN` para um PostgreSQL de teste com permissão de criar schemas e rode `go test ./tests/internal/adapters/httpapi -run TestPaymentsWithPostgres`. O teste aplica as migrações em um schema temporário e usa respostas simuladas do gateway.

## Uso de IA

- **OpenCode:** apoiou o planejamento, a implementação da API e da integração Pix, a criação da vitrine e das capas, o fluxo de compra e histórico, a configuração de Orval e Docker e a escrita dos testes. A finalidade foi acelerar a implementação e verificar cenários de erro, segurança e idempotência.
- **Revisão do candidato:** definiu as escolhas de arquitetura, revisou os diffs por etapa e testou pessoalmente a Pagsmile, primeiro em um script avulso e depois na aplicação. Conferiu a consulta de um pedido `pending` e identificou a taxa Pix ao abrir **Detalhes** no checkout hospedado.
