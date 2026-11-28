# Riso Clube — instruções do repositório

Riso Clube é uma loja de zines com checkout Pix simulado.

## Estrutura

- `backend/` contém a API Go e as regras de negócio. A organização hexagonal está em [`backend/AGENTS.md`](backend/AGENTS.md).
- `frontend/` é o local do cliente React/Vite. O backend é a fonte do contrato OpenAPI usado para gerar o cliente HTTP.
- O `Dockerfile` e o `compose.yaml` ficam na raiz. O Go serve a API e os arquivos do Vite na mesma origem; o PostgreSQL roda em um serviço separado.

## Convenções compartilhadas

- Preserve os contratos entre backend e frontend e reaproveite as ferramentas do projeto. Adicione dependências e abstrações quando resolverem uma necessidade concreta.
- Injete a configuração pelo ambiente. Use `.env.example` para documentar variáveis sem segredos. Mantenha credenciais fora do Git, dos logs e dos arquivos servidos ao navegador.
- Use dados fictícios e simulação local nos testes de pagamento. Qualquer requisição aos links ou endpoints de gateway do enunciado exige autorização explícita. A autorização para ler a documentação não abrange as chamadas de exemplo nem o sandbox.
