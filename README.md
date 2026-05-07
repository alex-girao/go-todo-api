# todo-api

API REST de tarefas construída com Go puro (sem frameworks externos), ideal para aprender os fundamentos da linguagem.

## Pré-requisitos

- [Go 1.21+](https://golang.org/dl/)
- [VS Code](https://code.visualstudio.com/) com as extensões:
  - **Go** (`golang.Go`) — intellisense, formatação, debug
  - **Go Test Explorer** (`premparihar.gotestexplorer`) — painel visual de testes

## Instalação e execução

```bash
# Clone o repositório
git clone https://github.com/alex-girao/go-todo-api.git
cd todo-api

# Inicialize o módulo (caso ainda não exista o go.mod)
go mod init todo-api

# Rode o servidor
go run main.go
```

O servidor sobe em `http://localhost:8080`.

## Estrutura do projeto

```
todo-api/
├── main.go           # Ponto de entrada, configuração do servidor
├── handlers/
│   └── todo.go       # Lógica HTTP dos endpoints
├── models/
│   └── todo.go       # Struct Todo
└── README.md
```

## Endpoints

| Método   | Rota           | Descrição                        |
|----------|----------------|----------------------------------|
| `GET`    | `/todos`       | Lista todas as tarefas           |
| `POST`   | `/todos`       | Cria uma nova tarefa             |
| `PATCH`  | `/todos/{id}`  | Marca uma tarefa como concluída  |

### Exemplos com curl

**Listar tarefas**
```bash
curl http://localhost:8080/todos
```

**Criar tarefa**
```bash
curl -X POST http://localhost:8080/todos \
  -H "Content-Type: application/json" \
  -d '{"title": "Aprender Go"}'
```

**Concluir tarefa**
```bash
curl -X PATCH http://localhost:8080/todos/1
```

### Exemplo de resposta

```json
{
  "id": 1,
  "title": "Aprender Go",
  "done": false,
  "created_at": "2026-05-06T10:00:00Z"
}
```

## Conceitos de Go abordados

- **`struct`** — modelagem de dados sem classes
- **`sync.Mutex`** — controle de concorrência explícito
- **Múltiplos retornos** — tratamento de erros com `if err != nil`
- **`defer`** — garantia de execução ao fim de uma função (similar ao `try-with-resources` do Java)
- **`net/http`** — servidor HTTP nativo, sem frameworks externos
- **`encoding/json`** — serialização/desserialização JSON da stdlib

## Licença

MIT
