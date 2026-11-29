# Riso Clube — instruções do repositório

Riso Clube é uma loja de zines com checkout Pix hospedado no sandbox da Pagsmile e um simulador local para demonstração sem credenciais.

## Estrutura

- `backend/` contém a API Go e as regras de negócio. A organização hexagonal está em [`backend/AGENTS.md`](backend/AGENTS.md).
- `frontend/` é o local do cliente React/Vite. O backend é a fonte do contrato OpenAPI usado para gerar o cliente HTTP.
- O `Dockerfile` e o `compose.yaml` ficam na raiz. O Go serve a API e os arquivos do Vite na mesma origem; o PostgreSQL roda em um serviço separado.

## Convenções compartilhadas

- Preserve os contratos entre backend e frontend e reaproveite as ferramentas do projeto. Adicione dependências e abstrações quando resolverem uma necessidade concreta.
- Use `/api/v1` para os endpoints da aplicação. Siga as [regras de rate limiting do backend](backend/AGENTS.md#rate-limiting).
- A vitrine consome `GET /api/v1/products` pelo contrato OpenAPI, sem duplicar produtos ou preços. Use `id` como `productId` no checkout, formate `priceCents` para exibição em reais e carregue a capa pelo `coverUrl` quando disponível. Mantenha os arquivos das capas em `frontend/public/covers/`, sem mapear IDs para imagens no React.
- Estilize o frontend com Tailwind CSS e mantenha a paleta e a tipografia em `frontend/src/app/styles.css`. Preserve a identidade editorial da loja, com cores sólidas, sem gradientes ou kits de componentes.
- Injete a configuração pelo ambiente. Use `.env.example` para documentar variáveis sem segredos. Mantenha credenciais fora do Git, dos logs e dos arquivos servidos ao navegador.

## Consumo da Pagsmile

- A Pagsmile é o único gateway externo. `PAYMENT_GATEWAY=local` é o padrão e não acessa o provedor. Use `PAYMENT_GATEWAY=pagsmile` apenas com credenciais autorizadas do sandbox; este projeto não opera em produção.
- Durante o desenvolvimento, qualquer chamada real ao gateway ou abertura de link de checkout exige autorização explícita do candidato, inclusive por scripts, ferramentas ou rotas locais que disparam chamadas externas. Ler a documentação não autoriza executar seus exemplos nem testar o sandbox.
- Use dados fictícios nos testes. O frontend consome somente a API do Riso Clube pelo cliente gerado do OpenAPI; `checkoutUrl` serve para abrir o checkout hospedado. App ID e Security Key ficam no backend.
