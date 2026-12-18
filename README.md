# Library MVC

API REST para gerenciamento de uma biblioteca, desenvolvida em Go com Gin e organizada no padrão MVC em camadas.

O projeto permite cadastrar usuários e livros, realizar empréstimos e registrar devoluções. Os dados são mantidos em memória durante a execução da API.

## Funcionalidades

- CRUD de usuários
- CRUD de livros
- Criação e consulta de empréstimos
- Devolução de livros
- Consulta dos empréstimos ativos de um usuário
- Controle de disponibilidade por quantidade de exemplares
- Restrição de um empréstimo ativo por usuário

## Tecnologias

- Go
- Gin
- MongoDB Go Driver (dependência instalada, mas sem integração ativa neste projeto)

## Pré-requisitos

- Go 1.27 ou superior

## Como executar

Na raiz do projeto, execute:

```bash
go run ./cmd/api
```

O servidor será iniciado em `http://localhost:8080`.

Para executar a API em uma porta diferente, altere o valor em `router.Run(":8080")` no arquivo `cmd/api/main.go`.

## Testes

Execute todos os testes:

```bash
go test ./...
```

## Estrutura do projeto

```text
.
├── cmd/
│   └── api/
│       └── main.go
└── internal/
    ├── books/
    │   ├── controllers/
    │   ├── models/
    │   ├── repositories/
    │   └── services/
    ├── loans/
    │   ├── controllers/
    │   ├── models/
    │   ├── repositories/
    │   └── services/
    └── users/
        ├── controllers/
        ├── models/
        ├── repositories/
        └── services/
```

- **Models:** representam as entidades e definem os contratos das interfaces.
- **Repositories:** armazenam e manipulam os dados em mapas protegidos por mutex.
- **Services:** concentram as regras de negócio.
- **Controllers:** recebem as requisições HTTP e registram as rotas.

## Persistência

Atualmente, usuários, livros e empréstimos são armazenados exclusivamente em memória. Todos os dados são perdidos quando a API é encerrada.

## Endpoints

### Usuários

| Método | Rota | Descrição |
|---|---|---|
| `POST` | `/users` | Criar um usuário |
| `GET` | `/users` | Listar usuários |
| `GET` | `/users/:id` | Buscar usuário por ID |
| `PUT` | `/users/:id` | Atualizar usuário |
| `DELETE` | `/users/:id` | Excluir usuário |

Exemplo de criação:

```json
{
  "name": "Ana Silva",
  "email": "ana@email.com"
}
```

### Livros

| Método | Rota | Descrição |
|---|---|---|
| `POST` | `/books` | Criar um livro |
| `GET` | `/books` | Listar livros |
| `GET` | `/books/:id` | Buscar livro por ID |
| `PUT` | `/books/:id` | Atualizar livro |
| `DELETE` | `/books/:id` | Excluir livro |

Exemplo de criação:

```json
{
  "title": "Clean Code",
  "author": "Robert C. Martin",
  "quantity": 3
}
```

### Empréstimos

| Método | Rota | Descrição |
|---|---|---|
| `POST` | `/loans` | Criar um empréstimo |
| `GET` | `/loans` | Listar empréstimos |
| `GET` | `/loans/:id` | Buscar empréstimo por ID |
| `PUT` | `/loans/:id/return` | Registrar a devolução |
| `GET` | `/loans/users/:userId/loans` | Listar empréstimos ativos de um usuário |

Exemplo de criação:

```json
{
  "book_id": 1,
  "user_id": 1
}
```

## Regras de empréstimo

- O livro precisa existir e ter `quantity` maior que zero.
- O usuário precisa existir.
- Um usuário não pode possuir mais de um empréstimo com status `active`.
- Ao criar um empréstimo, a quantidade disponível do livro é reduzida.
- Ao devolver o livro, o status muda para `returned`, a data de devolução é preenchida e a quantidade disponível é incrementada.
- Uma devolução não pode ser realizada duas vezes para o mesmo empréstimo.

## Modelos

### User

| Campo | Tipo | Validação |
|---|---|---|
| `id` | integer | Gerado pela aplicação |
| `name` | string | Obrigatório |
| `email` | string | Obrigatório e válido |
| `createdAt` | datetime | Gerado pela aplicação |
| `updatedAt` | datetime | Atualizado pela aplicação |

### Book

| Campo | Tipo | Validação |
|---|---|---|
| `id` | integer | Gerado pela aplicação |
| `title` | string | Obrigatório, mínimo 5 caracteres |
| `author` | string | Obrigatório, mínimo 5 caracteres |
| `quantity` | integer | Obrigatório, mínimo 1 |
| `createdAt` | datetime | Gerado pela aplicação |
| `updatedAt` | datetime | Atualizado pela aplicação |

### Loan

| Campo | Tipo |
|---|---|
| `id` | integer |
| `userId` | integer |
| `bookId` | integer |
| `status` | string |
| `borrowedAt` | datetime |
| `returnedAt` | datetime |
| `createdAt` | datetime |
| `updatedAt` | datetime |
