# CRUD de Usuários

API RESTful em Go para gerenciar usuários, com armazenamento em memória.
Projeto prático para iniciantes praticarem HTTP, métodos, status codes e JSON.

## Requisitos

- Go 1.27+

## Como rodar

```bash
go mod tidy
go run .
```

Servidor em `http://localhost:8080`.

## Endpoints

| Método | Rota              | Descrição               |
|--------|-------------------|-------------------------|
| POST   | /api/users        | Cria um usuário         |
| GET    | /api/users        | Lista todos os usuários |
| GET    | /api/users/{id}   | Busca usuário por ID    |
| PUT    | /api/users/{id}   | Atualiza usuário        |
| DELETE | /api/users/{id}   | Remove usuário          |

## Schema

```json
{
  "id": "uuid",
  "first_name": "Jane",
  "last_name": "Doe",
  "biography": "Tendo diversão aprendendo Go"
}
```

- `first_name` / `last_name`: 2 a 20 caracteres
- `biography`: 20 a 450 caracteres

## Exemplo

```bash
curl -X POST http://localhost:8080/api/users \
  -H "Content-Type: application/json" \
  -d '{"first_name":"Jane","last_name":"Doe","biography":"Tendo diversão aprendendo Go com APIs REST"}'
```