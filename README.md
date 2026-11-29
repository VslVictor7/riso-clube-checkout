# Riso Clube

Loja de zines independentes com checkout Pix no sandbox da Pagsmile e um simulador local para demonstração sem credenciais.

- **Aplicação hospedada:** [riso-clube.santoslabs.org](https://riso-clube.santoslabs.org)

O objetivo é demonstrar um fluxo de compra completo, da escolha do zine à consulta de um pedido Pix persistido, em um ambiente de testes sem movimentar dinheiro real.

## Sumário

- [Roteiro de avaliação](#roteiro-de-avaliação)
- [Documentação da API hospedada](#documentação-da-api-hospedada)
- [Capturas de tela](#capturas-de-tela)
- [Execução local com Docker](#execução-local-com-docker)
- [Deploy](#deploy)
- [Variáveis de ambiente](#variáveis-de-ambiente)
- [Tecnologias e arquitetura](#tecnologias-e-arquitetura)
- [Desenvolvimento da vitrine](#desenvolvimento-da-vitrine)
- [Conta de demonstração](#conta-de-demonstração)
- [Checkout Pix e integração com a Pagsmile](#checkout-pix-e-integração-com-a-pagsmile)
  - [O que foi verificado no sandbox](#o-que-foi-verificado-no-sandbox)
- [Histórico de pagamentos](#histórico-de-pagamentos)
- [Verificação](#verificação)
- [Uso de IA](#uso-de-ia)

## Roteiro de avaliação

**Aplicação hospedada · sandbox Pagsmile**

1. Abra **Meus pedidos** na [vitrine hospedada](https://riso-clube.santoslabs.org) e entre com a conta de avaliação enviada por e-mail. Use **Voltar à vitrine** para escolher um zine.
2. Escolha um zine, clique em **Comprar** e depois em **Iniciar pagamento Pix**. Use **Abrir checkout Pix** para ver o pedido e a taxa nos **Detalhes** da Pagsmile. Não pague o Pix.
3. Volte à loja, feche o diálogo de checkout e abra **Meus pedidos**. Use **Atualizar status** no mesmo pedido. Enquanto o Pix estiver pendente, a loja mostra **Aguardando pagamento** e permite reabrir o checkout salvo.

**Docker · simulador local**

1. [Suba a loja com Docker](#execução-local-com-docker), abra a [vitrine local](http://localhost:8080/) e entre em **Meus pedidos** com o e-mail e a senha definidos no `.env`. Use **Voltar à vitrine** para escolher um zine.
2. Clique em **Comprar**, selecione **Aprovado** e simule o Pix. Use **Nova tentativa** para repetir com **Recusado**.
3. Feche o checkout e abra **Meus pedidos** para conferir o zine, o valor e o status de cada pedido. Clique em **Sair da conta** para voltar ao formulário de login.

## Documentação da API hospedada

- [Swagger UI hospedado](https://riso-clube.santoslabs.org/docs) — documentação interativa dos endpoints da aplicação hospedada.
- [Especificação OpenAPI hospedada (JSON)](https://riso-clube.santoslabs.org/openapi.json) — contrato da API no mesmo domínio da vitrine.

Os endpoints da aplicação usam o prefixo `/api/v1`. Cada IP compartilha uma cota de até **30 requisições seguidas**, com reposição de **2 por segundo**. Login, criação de Pix e atualização de status também têm cotas próprias:

| Operação | Rajada por IP | Reposição |
| --- | --- | --- |
| `POST /api/v1/auth/session` | 5 requisições | 1 a cada 10 segundos |
| `POST /api/v1/payments` | 4 requisições | 1 a cada 10 segundos |
| `POST /api/v1/payments/{id}/refresh` | 5 requisições, somando todos os pedidos | 1 a cada 5 segundos |

Ao exceder uma cota, a API retorna `429 Too Many Requests` com `Retry-After` em segundos. Os limites são mantidos em memória por instância e usam o mesmo IP dos logs. A vitrine, os arquivos estáticos, `/health`, `/docs` e `/openapi.json` ficam fora da cota.

## Capturas de tela

### Vitrine

![Vitrine do Riso Clube no desktop, com as capas, os preços e os botões de compra dos três zines](docs/images/vitrine-desktop.png)

### Meus pedidos

Exemplo com dados fictícios: um Pix pendente pode ser retomado ou consultado pelo histórico, e uma compra simulada aparece como aprovada.

![Página Meus pedidos no desktop, com um Pix pendente e os botões Abrir checkout Pix e Atualizar status](docs/images/meus-pedidos-desktop.png)

## Execução local com Docker

Você precisa do Docker com o plugin `docker compose` (incluído no Docker Desktop). Use a **imagem pronta** para rodar a loja sem clonar o projeto ou faça o **build local** para compilar o código do repositório.

### Configuração da demo (para as duas opções)

Salve um arquivo `.env` no mesmo diretório do Compose. Dentro do repositório, você também pode copiar o [`.env.example`](.env.example) e preencher a conta de demonstração (`cp .env.example .env`, ou `Copy-Item .env.example .env` no PowerShell).

```dotenv
POSTGRES_PASSWORD=troque-esta-senha-local
DEMO_EMAIL=avaliador@example.invalid
DEMO_PASSWORD=troque-esta-senha-demo
PUBLIC_ORIGIN=http://localhost:8080
PAYMENT_GATEWAY=local
```

Os valores de senha acima são fictícios e servem apenas para um teste local. Use o e-mail e a senha do seu `.env` para entrar na loja. O modo `local` simula pagamentos sem credenciais da Pagsmile.

### Opção A — Usar a imagem pública `latest` sem clonar

Em um diretório vazio, salve o `.env` de exemplo e o Compose abaixo com o nome `compose.yaml`. A imagem da loja é pública no GHCR e está disponível para `linux/amd64`. Em um host ARM, o Docker precisa oferecer emulação dessa arquitetura.

```yaml
services:
  app:
    image: ghcr.io/vslvictor7/riso-clube-checkout:latest
    platform: linux/amd64
    environment:
      PGHOST: postgres
      PGDATABASE: ${POSTGRES_DB:-riso_clube}
      PGUSER: ${POSTGRES_USER:-riso_clube}
      PGPASSWORD: ${POSTGRES_PASSWORD:?Configure POSTGRES_PASSWORD no arquivo .env}
      PGSSLMODE: disable
      PUBLIC_ORIGIN: ${PUBLIC_ORIGIN:-http://localhost:8080}
      TRUSTED_PROXY_IP: ${TRUSTED_PROXY_IP:-}
      DEMO_EMAIL: ${DEMO_EMAIL:-}
      DEMO_PASSWORD: ${DEMO_PASSWORD:-}
      PAYMENT_GATEWAY: ${PAYMENT_GATEWAY:-local}
      PAGSMILE_APP_ID: ${PAGSMILE_APP_ID:-}
      PAGSMILE_SECURITY_KEY: ${PAGSMILE_SECURITY_KEY:-}
      PAGSMILE_NOTIFY_URL: ${PAGSMILE_NOTIFY_URL:-}
    ports:
      - "127.0.0.1:8080:8080"
    depends_on:
      postgres:
        condition: service_healthy
    logging:
      driver: local

  postgres:
    image: postgres:19-alpine3.24
    command: ["postgres", "-c", "log_timezone=America/Sao_Paulo"]
    environment:
      POSTGRES_DB: ${POSTGRES_DB:-riso_clube}
      POSTGRES_USER: ${POSTGRES_USER:-riso_clube}
      POSTGRES_PASSWORD: ${POSTGRES_PASSWORD:?Configure POSTGRES_PASSWORD no arquivo .env}
    volumes:
      - ./postgres_data:/var/lib/postgresql
    healthcheck:
      test: ["CMD-SHELL", 'pg_isready -h 127.0.0.1 -U "$${POSTGRES_USER}" -d "$${POSTGRES_DB}"']
      interval: 3s
      timeout: 3s
      start_period: 10s
      retries: 10
```

```bash
docker compose up -d --pull always
```

Se você já clonou o projeto, o mesmo arquivo está pronto para uso: `docker compose -f compose.image.yaml up -d --pull always`. Ele inclui o PostgreSQL e pode ser usado sozinho.

### Opção B — Compilar a partir do código-fonte

Clone o repositório e rode o comando na raiz, onde estão o [`Dockerfile`](Dockerfile), o [`compose.yaml`](compose.yaml) abaixo e o seu `.env`:

```bash
docker compose up -d --build
```

<details>
<summary>compose.yaml completo — build local</summary>

```yaml
services:
  app:
    build: .
    container_name: backend
    environment:
      PGHOST: postgres
      PGDATABASE: ${POSTGRES_DB:-riso_clube}
      PGUSER: ${POSTGRES_USER:-riso_clube}
      PGPASSWORD: ${POSTGRES_PASSWORD:?Configure POSTGRES_PASSWORD no arquivo .env}
      PGSSLMODE: disable
      PUBLIC_ORIGIN: ${PUBLIC_ORIGIN:-http://localhost:8080}
      TRUSTED_PROXY_IP: ${TRUSTED_PROXY_IP:-}
      DEMO_EMAIL: ${DEMO_EMAIL:-}
      DEMO_PASSWORD: ${DEMO_PASSWORD:-}
      PAYMENT_GATEWAY: ${PAYMENT_GATEWAY:-local}
      PAGSMILE_APP_ID: ${PAGSMILE_APP_ID:-}
      PAGSMILE_SECURITY_KEY: ${PAGSMILE_SECURITY_KEY:-}
      PAGSMILE_NOTIFY_URL: ${PAGSMILE_NOTIFY_URL:-}
    ports:
      - "127.0.0.1:8080:8080"
    depends_on:
      postgres:
        condition: service_healthy
    logging:
      driver: local

  postgres:
    image: postgres:19-alpine3.24
    command: ["postgres", "-c", "log_timezone=America/Sao_Paulo"]
    container_name: postgres
    environment:
      POSTGRES_DB: ${POSTGRES_DB:-riso_clube}
      POSTGRES_USER: ${POSTGRES_USER:-riso_clube}
      POSTGRES_PASSWORD: ${POSTGRES_PASSWORD:?Configure POSTGRES_PASSWORD no arquivo .env}
    volumes:
      - ./postgres_data:/var/lib/postgresql
    healthcheck:
      test: ["CMD-SHELL", 'pg_isready -h 127.0.0.1 -U "$${POSTGRES_USER}" -d "$${POSTGRES_DB}"']
      interval: 3s
      timeout: 3s
      start_period: 10s
      retries: 10
```

</details>

Na execução local, a documentação da API fica em [Swagger UI](http://localhost:8080/docs) e [OpenAPI (JSON)](http://localhost:8080/openapi.json).

As duas opções usam a porta `8080`; suba uma por vez. Para parar, rode `docker compose down` ou, se usou o arquivo com nome alternativo, `docker compose -f compose.image.yaml down`. Os dados do PostgreSQL ficam em `./postgres_data` e sobrevivem ao encerramento dos containers.

## Deploy

O Riso Clube está hospedado no meu **homelab pessoal**, que mantenho como hobby para aprender e experimentar com infraestrutura. A aplicação e o PostgreSQL rodam com Docker Compose. O [GitHub Actions](.github/workflows/docker-publish.yaml) executa os testes e publica a imagem no GitHub Container Registry (GHCR).

O Cloudflare Tunnel disponibiliza a vitrine e a API em HTTPS no mesmo domínio. A instância hospedada usa o sandbox da Pagsmile; os cenários **Aprovado** e **Recusado** podem ser experimentados no simulador local. As credenciais do gateway e o token do túnel ficam na configuração privada do servidor.

## Variáveis de ambiente

| Variável | Uso |
| --- | --- |
| `POSTGRES_DB`, `POSTGRES_USER` | Banco e usuário usados pelo Compose. O padrão para ambos é `riso_clube`. |
| `POSTGRES_PASSWORD` | Senha do PostgreSQL. Defina uma senha para a sua instância. |
| `DEMO_EMAIL`, `DEMO_PASSWORD` | Credenciais da conta de demonstração. Configure ambas para habilitar o login no primeiro teste. |
| `PUBLIC_ORIGIN` | Origem pública da loja, por padrão `http://localhost:8080`. No deploy, use a origem HTTPS para ativar o cookie `Secure`. |
| `TRUSTED_PROXY_IP` | IP fixo do `cloudflared` na rede pela qual ele conecta ao `app`. Opcional; deixe vazio para acessos diretos. |
| `PAYMENT_GATEWAY` | `local` para simulação sem credenciais (padrão) ou `pagsmile` para o sandbox. |
| `PAGSMILE_APP_ID`, `PAGSMILE_SECURITY_KEY` | Credenciais autorizadas do sandbox; exigidas no modo `pagsmile`. |
| `PAGSMILE_NOTIFY_URL` | URL HTTPS exigida pela criação do checkout no modo `pagsmile`. |

Mantenha as senhas e chaves no `.env` local ou na configuração privada do deploy. O Git ignora o `.env`; o `.env.example` contém apenas valores de exemplo.

## Tecnologias e arquitetura

- **Backend:** Go (Golang), Huma, PostgreSQL, Goose e sqlc. O domínio define preço e idempotência; os adaptadores cuidam de HTTP, banco e gateway.
- **Frontend:** React, TypeScript, Vite e Tailwind. O Orval gera o cliente `fetch` e os hooks do TanStack Query a partir do OpenAPI.
- **Execução:** Docker Compose com a aplicação e o PostgreSQL. O Go serve os arquivos do Vite compilado na mesma origem da API.

`GET /health` responde `200` quando o PostgreSQL está acessível e `503` com Problem Details se a conexão falhar. Em `docker compose logs -f app`, procure o valor de `X-Request-ID` retornado para localizar o registro da chamada.

### Logs

O log `http.request` registra rota, status, duração, `request_id` e `client_ip`. As consultas SQL só geram um log adicional em caso de falha inesperada, com o mesmo `request_id` quando partem de uma requisição. Por padrão, `client_ip` vem da conexão direta; o backend só usa o cabeçalho `CF-Connecting-IP` se a conexão vier do endereço configurado em `TRUSTED_PROXY_IP`. No homelab, passe essa variável ao serviço `app` com o IP de rede do próprio container `cloudflared`.

O Dockerfile configura `America/Sao_Paulo` para o backend, e os arquivos Compose usam `log_timezone` para exibir os logs do PostgreSQL no mesmo fuso. Isso não muda as datas salvas. O prefixo opcional de `docker compose logs --timestamps` é gerado pelo Docker e permanece em UTC.

## Desenvolvimento da vitrine

Com a API rodando em `http://localhost:8080`, use Node.js 24 e rode na pasta `frontend/`:

```bash
npm ci
npm run dev
```

Abra `http://localhost:5173`. O Vite encaminha `/api` para o Go. Rode `npm run generate:api` quando o OpenAPI mudar: o Orval atualiza `src/shared/api/generated.ts` com os tipos, as funções `fetch` e os hooks e chaves do TanStack Query. O arquivo gerado está no Git para que o build funcione sem uma API rodando. `npm test`, `npm run lint` e `npm run build` verificam o frontend.

Para testar login e checkout pelo Vite, configure `PUBLIC_ORIGIN=http://localhost:5173` no `.env` e recrie o serviço `app`. Para usar a vitrine servida pelo Go, volte para `PUBLIC_ORIGIN=http://localhost:8080`.

## Conta de demonstração

Preencha `DEMO_EMAIL` e `DEMO_PASSWORD` no `.env` antes de subir o Compose. A senha deve ter de 12 a 128 caracteres. Na inicialização, Goose aplica as migrações e a aplicação cria a conta se o e-mail ainda não existir. Esses valores provisionam a conta inicial; mudar a variável de senha não altera uma conta já cadastrada. Sem as duas variáveis, a aplicação sobe sem criar uma conta.

Na vitrine, use **Meus pedidos** no cabeçalho ou entre ao iniciar uma compra. A página **Meus pedidos** mostra o login quando não há sessão e o histórico com a opção de sair quando há sessão. No Swagger, use `POST /api/v1/auth/session` com `email` e `password`, `GET /api/v1/auth/session` para consultar a conta e `DELETE /api/v1/auth/session` para revogar a sessão. O navegador guarda o cookie `HttpOnly`, e a sessão expira em 12 horas. Abra a aplicação pela origem definida em `PUBLIC_ORIGIN` (por padrão `http://localhost:8080`); no deploy, configure a origem pública HTTPS para ativar o cookie `Secure`.

## Checkout Pix e integração com a Pagsmile

Na vitrine, clique **Comprar** em um dos zines e entre com a conta de demonstração. No modo `local`, escolha um cenário e clique **Simular pagamento Pix** para ver o resultado. No modo `pagsmile`, clique **Iniciar pagamento Pix**; a tela mostra o link hospedado e oferece **Atualizar status** enquanto necessário. A vitrine consulta o modo ativo em `GET /api/v1/payments/config`, que não expõe credenciais.

Se o navegador perder a resposta ou a aba for recarregada, volte ao mesmo zine e use **Recuperar tentativa**. A aba guarda a chave e o cenário por conta e zine, para que a solicitação recupere o mesmo pedido. A sessão permanece no cookie `HttpOnly`.

No modo Pagsmile, a loja mostra o **valor do pedido**. O checkout hospedado informa eventuais taxas e o total a pagar. O Riso Clube mantém o valor do pedido em centavos e confere esse valor na consulta; pedidos existentes conservam o preço registrado na criação.

No Swagger, faça login e envie `POST /api/v1/payments` com `Idempotency-Key: compra-01`. A API define o preço pelo catálogo e salva o valor em centavos.

- **Local, padrão (`PAYMENT_GATEWAY=local`):** envie `{"productId":"ruido-de-papel","scenario":"approved"}`. Uma tentativa concluída retorna `201`, inclusive se recusada. O código Pix é fictício.
- **Pagsmile (`PAYMENT_GATEWAY=pagsmile`):** defina `PAGSMILE_APP_ID`, `PAGSMILE_SECURITY_KEY` e `PAGSMILE_NOTIFY_URL` no `.env`. Use credenciais autorizadas do sandbox. Envie `{"productId":"ruido-de-papel"}`; `201` retorna `checkoutUrl` e status `pending`. Abra a URL para acessar o checkout hospedado. O Riso Clube não coleta CPF e abrir o link não confirma o pagamento.

Use a mesma chave para repetir a tentativa: `200` devolve o resultado salvo, `202` indica processamento ou resultado sem confirmação, e `409` indica uso da chave com outros dados. Em caso de `502`, repita com a mesma chave para recuperar a tentativa local e seu `id`, sem disparar outra criação.

`PAGSMILE_NOTIFY_URL` é um campo HTTPS exigido pela Pagsmile. No teste avulso de criação e consulta, `https://example.invalid/pagsmile/notify` foi aceito como placeholder; ele não recebe notificações. A aplicação atualiza o status pela consulta explícita. Se a criação perdeu a resposta, a consulta pode recuperar o estado e o `providerId`, mas a Pagsmile não devolve o link de checkout em `/trade/query`.

### O que foi verificado no sandbox

O candidato iniciou o Pix pelo Riso Clube, abriu o checkout hospedado e consultou o mesmo pedido pela aplicação. Nenhum Pix real foi pago.

| Verificação | Resultado observado |
| --- | --- |
| Criação (`POST /trade/create`) | O sandbox devolveu a referência do provedor e o link do checkout hospedado. |
| Consulta (`POST /trade/query`) | A consulta do mesmo pedido confirmou a referência, a moeda `BRL` e o valor registrado. A aplicação manteve o status `pending` (**Aguardando pagamento**). |
| Taxa no checkout | Em um pedido de **R$ 40,00**, a seção **Detalhes** exibiu **Pix (0,5%)**, equivalente a **R$ 0,20** de taxa e **R$ 40,20** no total. |

O percentual de **0,5%** foi observado nesse checkout. A aplicação guarda o valor do pedido, e a Pagsmile calcula e informa a taxa e o total.

**Limites da validação:** não houve liquidação real e a integração não usa webhook. A aprovação foi verificada nos testes automatizados com uma resposta `SUCCESS` simulada; no sandbox, a consulta confirmou o estado `pending`.

## Histórico de pagamentos

Abra **Meus pedidos** (`/pedidos`) para ver a capa, quando disponível, o zine, a data, o valor registrado e o status, do pedido mais recente ao mais antigo. A lista é consultada ao abrir e mostra o último status salvo. Pela API, `GET /api/v1/payments` lista os pagamentos da conta autenticada e `GET /api/v1/payments/{id}` consulta um pedido específico; ambas leem o PostgreSQL sem chamar a Pagsmile. Um ID inexistente ou de outra conta retorna `404`; sem sessão válida, ambas retornam `401`.

Para retomar um Pix Pagsmile, mesmo depois de fechar a aba, entre na mesma conta e procure o pedido no histórico. **Abrir checkout Pix** reaproveita o link salvo de um pedido pendente, quando disponível. **Atualizar status** consulta o provedor para o pedido existente. Nenhuma dessas ações cria outro Pix.

Use `POST /api/v1/payments/{id}/refresh` (sem corpo) para atualizar um Pix Pagsmile pendente ou sem confirmação. A API consulta `/trade/query` pela referência salva, verifica a identidade e o valor do pedido e persiste o status: `INITIAL` e `PROCESSING` continuam como `pending`, `SUCCESS` vira `approved`, `REFUSED` vira `declined` e `CANCEL` ou `EXPIRED` vira `failed`. Se o gateway falhar, a rota responde `502` e preserva o estado salvo. Pagamentos do simulador e registros legados (`source: sandbox`) continuam disponíveis no histórico.

## Verificação

Na pasta `backend/`, rode `go test ./...` e `go vet ./...`. Os testes do cliente Pagsmile usam um servidor HTTP local com dados fictícios.

Para regenerar as consultas do sqlc, rode `sqlc generate` em `backend/` com sqlc `1.31.1`.

Para executar os testes de integração, aponte `TEST_POSTGRES_DSN` para um PostgreSQL de teste com permissão de criar schemas e rode `go test -count=1 ./tests/internal/adapters/httpapi`. Os testes aplicam as migrações em schemas temporários e verificam, entre outros cenários, revogação da sessão, concorrência, isolamento entre contas e recuperação de um pedido após o cancelamento da requisição. O gateway é simulado.

Os testes de navegador cobrem **login → Pix aprovado no simulador → histórico após recarregar → logout** e **retomada de um Pix Pagsmile após fechar a aba**, com falha na primeira consulta e recuperação na segunda, sem criar outro pedido. O cenário Pagsmile simula as respostas da API e não acessa o gateway. Para rodá-los, suba uma instância de teste com `PAYMENT_GATEWAY=local`, exporte no terminal o `DEMO_EMAIL` e o `DEMO_PASSWORD` dessa instância e rode, em `frontend/`:

```bash
npm ci
npx playwright install --only-shell chromium
npm run test:e2e
```

O teste usa `http://localhost:8080` por padrão. Se precisar de outra porta, defina `E2E_BASE_URL` com a origem local da instância.

No GitHub Actions, a publicação no GHCR depende dos testes Go com PostgreSQL temporário, do `go vet`, dos testes, lint e build do frontend e dos testes no Chromium.

## Uso de IA

| Ferramenta | Etapas e finalidade |
| --- | --- |
| **Codex** | Apoiou o planejamento e a divisão em etapas. Sugeriu e implementou trechos da API em Go, migrações e consultas PostgreSQL, autenticação, idempotência e integração com o sandbox. No frontend, auxiliou na vitrine e nas capas, na geração do cliente Orval, no formulário Pix e no histórico. Também ajudou a configurar Docker e GitHub Actions, escrever testes e documentar a execução. O objetivo foi acelerar a implementação e exercitar casos de erro e concorrência. |
| **OpenCode** | Usado em uma conversa separada para comparar o projeto com os critérios do desafio e priorizar melhorias de entrega, como a clareza da demonstração e do README. |


**Instruções para o agente.** Os arquivos [`AGENTS.md`](AGENTS.md), [`backend/AGENTS.md`](backend/AGENTS.md) e [`frontend/AGENTS.md`](frontend/AGENTS.md) deram contexto ao OpenCode durante as alterações. Eles registram decisões e limites do projeto: arquitetura hexagonal no Go, OpenAPI como fonte do cliente React, padrões visuais da vitrine, testes com dados fictícios e necessidade de autorização antes de chamadas reais ao sandbox. Assim, as orientações usadas pelo agente ficaram versionadas e podem ser revisadas junto com o código.

**Revisão do candidato.** O candidato definiu as escolhas de arquitetura e revisou os diffs em etapas antes de incorporá-los. Executou pessoalmente o teste avulso de criação e consulta na Pagsmile, depois repetiu o fluxo pelo Riso Clube. Conferiu que o mesmo pedido voltou como `pending` e verificou em **Detalhes** que a diferença entre o valor do pedido e o total exibido vinha da taxa Pix.

**Verificação automatizada com auxílio do OpenCode.** Os testes exercitam a API com PostgreSQL temporário, incluindo concorrência, repetição da chave de idempotência e isolamento entre contas. O cliente Pagsmile é testado com um servidor HTTP local e respostas fictícias. O fluxo de compra e histórico também foi verificado no navegador com pagamentos simulados. Esses testes são complementares à validação manual no sandbox descrita acima.
