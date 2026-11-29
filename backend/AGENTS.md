# Backend — arquitetura hexagonal

## Estrutura

Use esta divisão ao organizar o backend. Mude os caminhos existentes apenas na etapa de reorganização aprovada pelo candidato.

| Papel | Local | Responsabilidade |
|---|---|---|
| Domínio e casos de uso | `internal/domain/auth/`, `internal/domain/catalog/` e `internal/domain/payments/` | Modelos, regras e operações de cada área. Os casos de uso coordenam as regras por meio das portas de saída. |
| Portas de entrada | Métodos dos casos de uso, no próprio módulo | Operações como `Login` e `Create` que o adaptador HTTP chama. A assinatura do método já define a entrada; use uma interface se houver necessidade concreta. |
| Portas de saída | No módulo que usa o contrato, em `ports.go` quando a separação ajudar | O domínio declara o que precisa, como `Store` ou uma função para criar Pix. Os adaptadores satisfazem esses contratos. |
| Adaptadores de entrada | `internal/adapters/httpapi/` | Huma e `net/http`: ler e validar requisições, obter a identidade da sessão, chamar casos de uso e traduzir resultados para HTTP e OpenAPI. |
| Adaptadores de saída | `internal/adapters/` | PostgreSQL: migrações Goose, SQL e código gerado pelo sqlc. Gateway: cliente da Pagsmile e tradução entre o contrato do provedor e o do domínio. O simulador local ocupa a mesma fronteira. |
| Composição | `cmd/api/` | Ler configuração, criar dependências, conectá-las e iniciar o servidor. |

## Dependências

- Os adaptadores apontam para dentro: HTTP chama os casos de uso; PostgreSQL e o gateway implementam os contratos declarados pelos módulos que os usam. O domínio não importa Huma, pgx, código gerado pelo sqlc nem tipos do provedor.
- Mantenha os contratos junto de quem os consome. Evite uma pasta central `ports/`, interfaces que só repetem um tipo concreto ou wrappers que só repassam chamadas. Um método ou uma função já pode ser uma porta.
- Deixe formatos de requisição, tags de documentação do Huma e mapeamento de erros HTTP no adaptador de entrada. Traduza entre formatos quando a fronteira exigir; reaproveite tipos quando os contratos coincidirem.
- Preserve as regras no caso de uso e as garantias de integridade no banco. Por exemplo: o caso de uso determina o preço pelo catálogo e reserva a tentativa antes do gateway; a restrição única por usuário e chave garante a idempotência sob concorrência.

## Catálogo

- Mantenha o catálogo fixo em `internal/domain/catalog/` como fonte dos dados da vitrine e do preço do checkout. `GET /api/v1/products` é público e mantém a ordem definida no catálogo, sem consultar banco ou gateway.
- Para associar uma capa a um zine, use `coverUrl` com o caminho `/covers/<arquivo>` na mesma origem. Deixe o campo ausente quando não houver capa.
- Use IDs estáveis e únicos e preços inteiros positivos em centavos de real. O checkout determina o preço no servidor e salva o valor na criação; alterações na vitrine não recalculam pagamentos já registrados. Gere os IDs aceitos no schema OpenAPI de criação a partir do mesmo catálogo.

## Regras de consumo do gateway

- Crie o checkout hospedado com `POST /trade/create`, `method: PIX` e `trade_type: WEB`. Use o ID local como `out_trade_no` e o preço salvo em centavos como valor de referência. Omita `scenario` no modo Pagsmile e não envie CPF do comprador. `PAGSMILE_NOTIFY_URL` é um parâmetro da criação; um placeholder de sandbox não comprova entrega de webhook.
- Reserve a tentativa antes de chamar o provedor. Em falha ou timeout, preserve a tentativa e não reenvie a criação automaticamente. Repetir a mesma chave com os mesmos dados recupera o registro local; registros com `source: sandbox` mantêm sua origem legada.
- Consulte `POST /trade/query` apenas pela atualização explícita de um pagamento Pagsmile pendente ou sem confirmação da própria conta. As rotas `GET` de histórico e detalhe leem só o banco. O retorno do navegador ou a existência de `checkoutUrl` não confirma pagamento.
- Valide HTTP e o código de negócio `10000`. Antes de atualizar o status, confira `out_trade_no`, o `trade_no` quando já estiver salvo, moeda e valor. Aceite `order_amount` como número ou texto decimal sem converter para ponto flutuante. Só `SUCCESS` confirma aprovação; preserve o estado salvo se a resposta for inválida e não deixe uma consulta atrasada sobrescrever um estado final.
- Teste o cliente com `httptest` e respostas fictícias. Mantenha timeout, bloqueio de redirecionamentos HTTP e limite de tamanho da resposta. Nos logs, use `X-Request-ID` e motivos de falha predefinidos, sem gravar credenciais, corpos, referências do pedido ou URLs de checkout.

## Segurança e verificação

- Identifique a conta pela sessão, filtre o acesso a pagamentos pelo dono no SQL e preserve o contrato de erros RFC 9457 no OpenAPI. Use `X-Request-ID` para correlacionar logs de HTTP, banco e gateway sem gravar credenciais, corpos nem parâmetros SQL.
- Preserve contratos HTTP, dados e migrações já aplicadas em reorganizações. Ao mudar os caminhos de SQL ou migrações, ajuste `sqlc.yaml`, a inclusão de arquivos no binário e os testes correspondentes. Regenere as consultas com `sqlc generate` (sqlc `1.31.1`); edite a fonte SQL, não o código gerado.
- Mantenha os testes sob `backend/tests/`, espelhando os pacotes testados. Rode `go test ./...` e `go vet ./...` a partir de `backend/` ao mudar código Go. Ao mexer na persistência de pagamentos, execute também o teste com PostgreSQL local conforme o `README.md`.

## Rate limiting

- Registre os endpoints da aplicação no grupo `/api/v1`. A cota geral é compartilhada por IP entre todos os endpoints do grupo: rajada de 30 requisições e reposição de 2 por segundo. A vitrine, os arquivos estáticos, `/health`, `/docs` e `/openapi.json` ficam fora da cota.
- Mantenha as cotas adicionais por IP e operação: login, 5 requisições com reposição de 1 a cada 10 segundos; criação de Pix, 4 com reposição de 1 a cada 10 segundos; atualização de status, 5 com reposição de 1 a cada 5 segundos, somando todos os pedidos do mesmo IP.
- Use `clientIP`, a mesma função dos logs. Aceite `CF-Connecting-IP` apenas quando o IP da conexão for o `TRUSTED_PROXY_IP` configurado; em acesso direto, use o endereço da conexão.
- Preserve o limite em memória por instância, com capacidade máxima e expiração de entradas inativas. Ao exceder uma cota, retorne `429` em Problem Details com `Retry-After` em segundos antes de executar a operação. Documente esse contrato no OpenAPI.
