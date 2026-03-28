package auction

import (
	"context"
	"os"
	"testing"
	"time"

	"fullcycle-auction_go/internal/entity/auction_entity"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func setupTestDB(t *testing.T) (*mongo.Database, func()) {
	t.Helper()

	mongoURL := os.Getenv("MONGODB_URL")
	if mongoURL == "" {
		mongoURL = "mongodb://localhost:27017"
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	client, err := mongo.Connect(ctx, options.Client().ApplyURI(mongoURL))
	require.NoError(t, err, "falha ao conectar ao MongoDB")
	require.NoError(t, client.Ping(ctx, nil), "MongoDB não está acessível")

	db := client.Database("auction_test")

	cleanup := func() {
		cleanCtx, cleanCancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cleanCancel()
		_ = db.Drop(cleanCtx)
		_ = client.Disconnect(cleanCtx)
	}

	return db, cleanup
}

// TestAuctionAutoClose verifica que o leilão fecha automaticamente após AUCTION_INTERVAL
func TestAuctionAutoClose(t *testing.T) {
	os.Setenv("AUCTION_INTERVAL", "3s")
	defer os.Unsetenv("AUCTION_INTERVAL")

	db, cleanup := setupTestDB(t)
	defer cleanup()

	repo := NewAuctionRepository(db)
	ctx := context.Background()

	auctionEntity, internalErr := auction_entity.CreateAuction(
		"Produto Teste",
		"Eletronicos",
		"Descricao do produto de teste para fechamento automatico",
		auction_entity.New,
	)
	require.Nil(t, internalErr)

	internalErr = repo.CreateAuction(ctx, auctionEntity)
	require.Nil(t, internalErr)

	// Imediatamente após criar: Active (0)
	var before struct {
		Status auction_entity.AuctionStatus `bson:"status"`
	}
	err := db.Collection("auctions").FindOne(ctx, bson.M{"_id": auctionEntity.Id}).Decode(&before)
	require.NoError(t, err)
	assert.Equal(t, auction_entity.Active, before.Status, "deve estar Active logo após criação")

	// Aguarda a goroutine agir (3s + margem)
	time.Sleep(5 * time.Second)

	// Após o intervalo: Completed (1)
	var after struct {
		Status auction_entity.AuctionStatus `bson:"status"`
	}
	err = db.Collection("auctions").FindOne(ctx, bson.M{"_id": auctionEntity.Id}).Decode(&after)
	require.NoError(t, err)
	assert.Equal(t, auction_entity.Completed, after.Status, "deve estar Completed após expirar")
}

// TestAuctionAutoClose_ViaRepository usa FindAuctionById do próprio repositório
func TestAuctionAutoClose_ViaRepository(t *testing.T) {
	os.Setenv("AUCTION_INTERVAL", "2s")
	defer os.Unsetenv("AUCTION_INTERVAL")

	db, cleanup := setupTestDB(t)
	defer cleanup()

	repo := NewAuctionRepository(db)
	ctx := context.Background()

	auctionEntity, internalErr := auction_entity.CreateAuction(
		"Notebook Gamer",
		"Computadores",
		"Notebook para jogos com alto desempenho grafico",
		auction_entity.Used,
	)
	require.Nil(t, internalErr)

	internalErr = repo.CreateAuction(ctx, auctionEntity)
	require.Nil(t, internalErr)

	fetched, internalErr := repo.FindAuctionById(ctx, auctionEntity.Id)
	require.Nil(t, internalErr)
	assert.Equal(t, auction_entity.Active, fetched.Status, "deve estar Active")

	time.Sleep(4 * time.Second)

	fetched, internalErr = repo.FindAuctionById(ctx, auctionEntity.Id)
	require.Nil(t, internalErr)
	assert.Equal(t, auction_entity.Completed, fetched.Status, "deve estar Completed via FindAuctionById")
}

// TestAuctionStaysActiveBeforeInterval confirma que NÃO fecha antes do tempo
func TestAuctionStaysActiveBeforeInterval(t *testing.T) {
	os.Setenv("AUCTION_INTERVAL", "30s")
	defer os.Unsetenv("AUCTION_INTERVAL")

	db, cleanup := setupTestDB(t)
	defer cleanup()

	repo := NewAuctionRepository(db)
	ctx := context.Background()

	auctionEntity, internalErr := auction_entity.CreateAuction(
		"Moto Esportiva",
		"Veiculos",
		"Motocicleta esportiva em otimo estado de conservacao",
		auction_entity.Refurbished,
	)
	require.Nil(t, internalErr)

	internalErr = repo.CreateAuction(ctx, auctionEntity)
	require.Nil(t, internalErr)

	time.Sleep(1 * time.Second)

	fetched, internalErr := repo.FindAuctionById(ctx, auctionEntity.Id)
	require.Nil(t, internalErr)
	assert.Equal(t, auction_entity.Active, fetched.Status, "NÃO deve fechar antes do intervalo")
}

// TestGetAuctionInterval_Default verifica o fallback de 5 minutos
func TestGetAuctionInterval_Default(t *testing.T) {
	os.Unsetenv("AUCTION_INTERVAL")
	assert.Equal(t, 5*time.Minute, getAuctionInterval())
}

// TestGetAuctionInterval_FromEnv verifica leitura da variável de ambiente
func TestGetAuctionInterval_FromEnv(t *testing.T) {
	os.Setenv("AUCTION_INTERVAL", "10s")
	defer os.Unsetenv("AUCTION_INTERVAL")
	assert.Equal(t, 10*time.Second, getAuctionInterval())
}
