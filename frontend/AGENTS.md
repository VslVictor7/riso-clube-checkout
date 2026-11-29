# Frontend — Riso Clube

Siga também as [instruções do repositório](../AGENTS.md). A vitrine usa React, Vite, TypeScript, Tailwind CSS e TanStack Query.

## Organização

- Deixe `src/app/` para rotas, composição de páginas, providers e estilos globais. Quando houver uma rota, mantenha na feature correspondente os componentes, hooks e regras que a sustentam.
- Organize o código por feature em `src/features/`, como `catalog/`, `auth/` e `checkout/`. Use `src/shared/` para código realmente compartilhado, como o cliente HTTP e a formatação de moeda.
- Use TanStack Query para estado remoto, cache e mutações. Derive valores durante a renderização e trate ações em eventos. Use estado local para interações que realmente precisam dele e efeitos apenas para sincronizar com algo externo. Mantenha ativo o lint `react-you-might-not-need-an-effect`.

## API e sessão

- O OpenAPI do backend é a fonte do contrato. Execute `npm run generate:api` com a API local atualizada quando ele mudar. Mantenha um único `src/shared/api/generated.ts` versionado, com tipos, funções `fetch`, hooks e query keys do TanStack Query. Não edite esse arquivo à mão nem adicione Axios ou um cliente HTTP paralelo.
- Use caminhos relativos para a API. Em desenvolvimento, o Vite encaminha `/api` para o Go; para login e checkout, `PUBLIC_ORIGIN` deve corresponder ao endereço aberto no navegador. No Docker, o Go serve a API e o Vite compilado na mesma origem; Node entra apenas no build, em Alpine.
- Use o cookie `HttpOnly` da API para a sessão. Não armazene senha ou token no navegador. Ofereça **Meus pedidos** no cabeçalho, com login e logout na página `/pedidos`. Se a sessão expirar no checkout, permita entrar novamente e recuperar a tentativa.
- Ao receber `429`, informe que o usuário deve aguardar e respeite o `Retry-After` quando fornecido. Não reenvie operações de pagamento automaticamente; se o usuário repetir a mesma criação de Pix, reutilize a chave de idempotência.

## Catálogo e checkout

- Leia produtos, preços e capas de `GET /api/v1/products`. Use `coverUrl` quando disponível, `id` como `productId` e `formatBRL` para exibir valores em reais. O backend define o preço do pedido; o frontend não envia preço nem recalcula pedidos existentes.
- Leia o modo ativo em `GET /api/v1/payments/config`. Envie `scenario` apenas no modo `local`. Preserve a chave de idempotência e os dados da tentativa por conta e produto ao recuperar uma compra após falha ou recarga. Não reenvie a criação automaticamente.
- Abra `checkoutUrl` apenas por ação do usuário. Atualize o status por ação explícita, sem consulta automática ao gateway. Exiba o status devolvido pela API; abrir ou voltar do checkout não confirma o pagamento.
- No modo Pagsmile, trate `amountCents` como **valor do pedido**. Oriente que eventuais taxas são informadas no checkout hospedado. Não fixe percentuais nem apresente o valor do pedido como total cobrado pelo provedor.

## Interface e verificação

- Use utilitários do Tailwind e mantenha a paleta, a tipografia e os estilos compartilhados em `src/app/styles.css`. Preserve a identidade editorial com cores sólidas, sem gradientes, shadcn ou outros kits de componentes.
- Confira celular e desktop, navegação por teclado e foco de diálogos. Use campos com rótulos e ofereça feedback em carregamento, erro, ausência de dados e resultado. No checkout, mantenha valor, status e ações no mesmo painel, sem repetir dados da conta.
- Escreva os testes do frontend em TypeScript (`.test.ts`), usando o `node:test`. Use JavaScript apenas quando a ferramenta ou o ambiente de execução exigir e documente o motivo da exceção.
- Rode `npm test`, `npm run lint` e `npm run build` em `frontend/`. Teste compras com dados fictícios no modo `local` e simule respostas da Pagsmile quando necessário. Chamadas reais ao sandbox ou abertura de links hospedados durante o desenvolvimento exigem autorização explícita do candidato.
