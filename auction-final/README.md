# 🔨 Labs Auction — Go Expert Challenge

Sistema de leilões com **fechamento automático via Goroutines**.

---

## ✅ O que foi implementado (desafio)

Arquivo modificado: `internal/infra/database/auction/create_auction.go`

Ao criar um leilão, uma goroutine é disparada em background. Ela aguarda o tempo definido em `AUCTION_INTERVAL` e fecha o leilão automaticamente no MongoDB:

```go
// Em CreateAuction — não bloqueia a requisição
go ar.closeAuctionAfter(auctionEntity.Id, getAuctionInterval())

func (ar *AuctionRepository) closeAuctionAfter(id string, d time.Duration) {
    time.Sleep(d)
    ar.Collection.UpdateOne(ctx, bson.M{"_id": id},
        bson.M{"$set": bson.M{"status": auction_entity.Completed}})
}
```

---

## 🐛 Bugs corrigidos no código original

| Arquivo | Bug | Correção |
|---|---|---|
| `cmd/auction/.env` | Variáveis Mongo com syntax YAML (`:`) | Corrigido para `=` |
| `cmd/auction/main.go` | Rota `/auction/winner/:id` registrada depois de `/auction/:id` — Gin capturava "winner" como auctionId | Rota winner registrada **antes** |
| `internal/infra/database/auction/find_auction.go` | `ErrNoDocuments` retornava 500 em vez de 404 | Trata `mongo.ErrNoDocuments` → 404 |
| `internal/infra/database/auction/find_auction.go` | `FindAuctions` filtrava por `"productName"` (campo JS) | Corrigido para `"product_name"` (bson tag) |
| `internal/infra/database/bid/find_bid.go` | `FindBidByAuctionId` filtrava por `"auctionId"` (campo JS) | Corrigido para `"auction_id"` (bson tag) |
| `internal/infra/database/bid/find_bid.go` | `FindWinningBidByAuctionId` não tratava not found | Adicionado tratamento de `ErrNoDocuments` |
| `internal/infra/database/user/find_user.go` | `%d` (int) usado para formatar `userId` (string) | Corrigido para `%s` |

---

## ⚙️ Variáveis de Ambiente (`cmd/auction/.env`)

| Variável | Descrição | Padrão |
|---|---|---|
| `AUCTION_INTERVAL` | Tempo até o leilão fechar (`20s`, `5m`, `1h`) | `5m` |
| `BATCH_INSERT_INTERVAL` | Intervalo do batch de bids | `20s` |
| `MAX_BATCH_SIZE` | Tamanho máximo do lote de bids | `4` |
| `MONGODB_URL` | URI de conexão MongoDB | — |
| `MONGODB_DB` | Nome do banco | — |

---

## 🚀 Rodando o projeto

```bash
# Sobe MongoDB + API (aguarda MongoDB ficar healthy antes de iniciar a app)
docker compose up --build

# Parar tudo
docker compose down -v
```

API disponível em `http://localhost:8080`

---

## 🧪 Testes

```bash
# Com Docker (MongoDB incluído, sem dependências locais)
docker compose -f docker-compose.test.yml up --build --abort-on-container-exit

# Localmente (requer MongoDB em localhost:27017)
MONGODB_URL=mongodb://localhost:27017 \
AUCTION_INTERVAL=3s \
go test -v -timeout 60s ./internal/infra/database/auction/...
```

### Cobertura dos testes

| Teste | Cenário |
|---|---|
| `TestAuctionAutoClose` | Cria → verifica Active → aguarda 5s → verifica Completed |
| `TestAuctionAutoClose_ViaRepository` | Mesmo via `FindAuctionById` do repositório |
| `TestAuctionStaysActiveBeforeInterval` | Confirma que NÃO fecha antes do tempo |
| `TestGetAuctionInterval_Default` | Sem env var → padrão 5 minutos |
| `TestGetAuctionInterval_FromEnv` | Lê corretamente da variável de ambiente |

---

## 🌐 Endpoints

| Método | Rota | Descrição |
|---|---|---|
| `POST` | `/auction` | Criar leilão |
| `GET` | `/auction?status=0&category=X&productName=Y` | Listar leilões |
| `GET` | `/auction/:auctionId` | Buscar leilão por ID |
| `GET` | `/auction/winner/:auctionId` | Lance vencedor |
| `POST` | `/bid` | Criar lance |
| `GET` | `/bid/:auctionId` | Listar lances do leilão |
| `GET` | `/user/:userId` | Buscar usuário |

### Exemplo rápido

```bash
# Criar leilão (fecha em AUCTION_INTERVAL)
curl -X POST http://localhost:8080/auction \
  -H "Content-Type: application/json" \
  -d '{"product_name":"PS5","category":"Games","description":"PlayStation 5 novo lacrado","condition":1}'

# Dar um lance
curl -X POST http://localhost:8080/bid \
  -H "Content-Type: application/json" \
  -d '{"user_id":"<userId>","auction_id":"<auctionId>","amount":3500}'

# Ver status (após AUCTION_INTERVAL: status=1 Completed)
curl http://localhost:8080/auction/<auctionId>
```
