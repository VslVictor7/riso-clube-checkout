# Backend — arquitetura hexagonal

## Estrutura

Use esta divisão ao organizar o backend. Mude os caminhos existentes apenas na etapa de reorganização aprovada pelo candidato.

| Papel | Local | Responsabilidade |
|---|---|---|
| Domínio e casos de uso | `internal/domain/auth/` e `internal/domain/payments/` | Modelos, regras e operações de cada área. Os casos de uso coordenam as regras por meio das portas de saída. |
| Portas de entrada | Métodos dos casos de uso, no próprio módulo | Operações como `Login` e `Create` que o adaptador HTTP chama. A assinatura do método já define a entrada; use uma interface se houver necessidade concreta. |
| Portas de saída | No módulo que usa o contrato, em `ports.go` quando a separação ajudar | O domínio declara o que precisa, como `Store` ou uma função para criar Pix. Os adaptadores satisfazem esses contratos. |
| Adaptadores de entrada | `internal/adapters/httpapi/` | Huma e `net/http`: ler e validar requisições, obter a identidade da sessão, chamar casos de uso e traduzir resultados para HTTP e OpenAPI. |
| Adaptadores de saída | `internal/adapters/` | PostgreSQL: migrações Goose, SQL e código gerado pelo sqlc. Gateway: cliente do Juntos Se Faz e tradução entre o contrato do provedor e o do domínio. O simulador local ocupa a mesma fronteira. |
| Composição | `cmd/api/` | Ler configuração, criar dependências, conectá-las e iniciar o servidor. |

## Dependências

- Os adaptadores apontam para dentro: HTTP chama os casos de uso; PostgreSQL e o gateway implementam os contratos declarados pelos módulos que os usam. O domínio não importa Huma, pgx, código gerado pelo sqlc nem tipos do provedor.
- Mantenha os contratos junto de quem os consome. Evite uma pasta central `ports/`, interfaces que só repetem um tipo concreto ou wrappers que só repassam chamadas. Um método ou uma função já pode ser uma porta.
- Deixe formatos de requisição, tags de documentação do Huma e mapeamento de erros HTTP no adaptador de entrada. Traduza entre formatos quando a fronteira exigir; reaproveite tipos quando os contratos coincidirem.
- Preserve as regras no caso de uso e as garantias de integridade no banco. Por exemplo: o caso de uso determina o preço pelo catálogo e reserva a tentativa antes do gateway; a restrição única por usuário e chave garante a idempotência sob concorrência.

## Segurança e verificação

- Identifique a conta pela sessão, filtre o acesso a pagamentos pelo dono no SQL e preserve o contrato de erros RFC 9457 no OpenAPI. Use `X-Request-ID` para correlacionar logs de HTTP, banco e gateway sem gravar credenciais, corpos nem parâmetros SQL.
- Preserve contratos HTTP, dados e migrações já aplicadas em reorganizações. Ao mudar os caminhos de SQL ou migrações, ajuste `sqlc.yaml`, a inclusão de arquivos no binário e os testes correspondentes. Regenere as consultas com `sqlc generate` (sqlc `1.31.1`); edite a fonte SQL, não o código gerado.
- Mantenha os testes sob `backend/tests/`, espelhando os pacotes testados. Rode `go test ./...` e `go vet ./...` a partir de `backend/` ao mudar código Go. Ao mexer na persistência de pagamentos, execute também o teste com PostgreSQL local conforme o `README.md`.
