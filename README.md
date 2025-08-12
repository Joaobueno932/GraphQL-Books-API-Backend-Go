# GraphQL Books API – Backend (Go)

## Visão Geral
API GraphQL simples para listar livros com interface GraphiQL embutida.

## Funcionalidades
- Tipo Book (id, title, author)
- Query `books`
- GraphiQL habilitado

## Tecnologias Utilizadas
- github.com/graphql-go/graphql
- github.com/graphql-go/handler

## Pré-requisitos
- Go 1.22+

## Como Executar
Clone o repositório:
```bash
git clone https://github.com/seu-usuario/graphql-books-api.git
cd graphql-books-api
```

Instale dependências e rode em dev:
```bash
go mod tidy
go run ./...
```

Acesse no navegador/cliente:
```text
http://localhost:8086/graphql
```

## Scripts Disponíveis
- `go run ./...` – executa em modo de desenvolvimento
- `go build` – gera binário de produção
- `go test ./...` – executa testes (se houver)

## Estrutura do Projeto
```
main.go
go.mod
```

## Habilidades Demonstradas
Modelagem GraphQL, schema e resolvers, servidor HTTP.
