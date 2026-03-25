# go_pay

Projeto de estudo com **Golang + microsservicos + gRPC**.

Este repositorio contem dois servicos que se comunicam entre si:

- `order-service`: recebe pedidos via HTTP e dispara a criacao de entrega via gRPC.
- `delivery-service`: expoe servidor gRPC para criar entregas e tambem algumas rotas HTTP.

## Objetivo

Praticar conceitos de:

- arquitetura em microsservicos;
- comunicacao sincrona entre servicos via gRPC;
- persistencia com PostgreSQL usando GORM;
- exposicao de APIs HTTP com Gin.

## Arquitetura atual

Fluxo principal:

1. Cliente faz `POST /pedidos` no `order-service`.
2. `order-service` salva o pedido no banco `order`.
3. `order-service` chama `CreateDelivery` no `delivery-service` via gRPC (em goroutine).
4. `delivery-service` salva a entrega no banco `delivery` e retorna `delivery_id`.

Portas usadas:

- `order-service` HTTP: `:6969`
- `delivery-service` HTTP: `:6060`
- `delivery-service` gRPC: `:50051`

## Estrutura do repositorio

```text
go_pay/
  order-service/
    main.go
    internal/entity/order.go
    proto/delivery.proto
    proto/pb/*
  delivery-service/
    main.go
    internal/entity/delivery.go
    proto/delivery.proto
    proto/pb/*
```

## Tecnologias

- Go `1.25.4` (conforme `go.mod` de cada servico)
- Gin
- gRPC + Protocol Buffers
- GORM
- PostgreSQL

## Pre-requisitos

- Go instalado
- PostgreSQL rodando localmente na porta `5432`
- Usuario e senha conforme codigo atual:
  - user: `postgres`
  - password: `admin`

As strings de conexao estao hardcoded:

- `order-service`: banco `order`
- `delivery-service`: banco `delivery`

## Banco de dados

Crie os dois bancos:

```sql
CREATE DATABASE "order";
CREATE DATABASE "delivery";
```

As tabelas sao criadas automaticamente por `AutoMigrate` ao subir cada servico.

## Como executar

Abra 2 terminais.

### Terminal 1 - delivery-service

```bash
cd delivery-service
go mod tidy
go run main.go
```

### Terminal 2 - order-service

```bash
cd order-service
go mod tidy
go run main.go
```

## Endpoints HTTP

### order-service (`http://localhost:6969`)

- `GET /pedido`: lista pedidos.
- `POST /pedidos`: cria pedido e dispara criacao de entrega via gRPC.

Exemplo de payload:

```json
{
  "item": "Abacate",
  "quantidade": 3,
  "preco": 19.9
}
```

### delivery-service (`http://localhost:6060`)

- `GET /ping`: healthcheck simples (`pong do delivery`).
- `POST /delivery`: retorna lista de entregas salvas.

## Contrato gRPC

Arquivo: `proto/delivery.proto` (em ambos os servicos).

Servico:

- `DeliveryService.CreateDelivery(DeliveryRequest) returns (DeliveryResponse)`

Campos:

- `DeliveryRequest`
  - `item` (string)
  - `endereco` (string)
  - `tempo_entrega_em_minutos` (int32)
- `DeliveryResponse`
  - `delivery_id` (uint32)

## Teste rapido da integracao

1. Crie um pedido:

```bash
curl -X POST http://localhost:6969/pedidos ^
  -H "Content-Type: application/json" ^
  -d "{\"item\":\"Abacate\",\"quantidade\":2,\"preco\":14.5}"
```

2. Liste pedidos:

```bash
curl http://localhost:6969/pedido
```

3. Liste entregas:

```bash
curl -X POST http://localhost:6060/delivery
```

## Observacoes

- A chamada gRPC no `order-service` e assincrona (goroutine), entao falha na entrega nao bloqueia resposta do pedido.
- O `endereco` enviado na rota `POST /pedidos` esta fixo como `"xxx"` no codigo atual.
- Pastas `internal/handler` e `internal/repository` existem como base para evolucao de camadas.

## Proximos passos sugeridos

- mover configuracoes de banco/porta para variaveis de ambiente;
- adicionar Docker Compose (PostgreSQL + 2 servicos);
- melhorar rotas e validacoes (ex.: `GET /deliveries`);
- incluir logs estruturados, retries e observabilidade;
- adicionar testes unitarios e de integracao.

