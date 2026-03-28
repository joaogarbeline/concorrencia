package auction

import (
	"context"
	"fmt"
	"fullcycle-auction_go/configuration/logger"
	"fullcycle-auction_go/internal/entity/auction_entity"
	"fullcycle-auction_go/internal/internal_error"
	"os"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

type AuctionEntityMongo struct {
	Id          string                          `bson:"_id"`
	ProductName string                          `bson:"product_name"`
	Category    string                          `bson:"category"`
	Description string                          `bson:"description"`
	Condition   auction_entity.ProductCondition `bson:"condition"`
	Status      auction_entity.AuctionStatus    `bson:"status"`
	Timestamp   int64                           `bson:"timestamp"`
}

type AuctionRepository struct {
	Collection *mongo.Collection
}

func NewAuctionRepository(database *mongo.Database) *AuctionRepository {
	return &AuctionRepository{
		Collection: database.Collection("auctions"),
	}
}

func (ar *AuctionRepository) CreateAuction(
	ctx context.Context,
	auctionEntity *auction_entity.Auction) *internal_error.InternalError {

	auctionEntityMongo := &AuctionEntityMongo{
		Id:          auctionEntity.Id,
		ProductName: auctionEntity.ProductName,
		Category:    auctionEntity.Category,
		Description: auctionEntity.Description,
		Condition:   auctionEntity.Condition,
		Status:      auctionEntity.Status,
		Timestamp:   auctionEntity.Timestamp.Unix(),
	}

	_, err := ar.Collection.InsertOne(ctx, auctionEntityMongo)
	if err != nil {
		logger.Error("Error trying to insert auction", err)
		return internal_error.NewInternalServerError("Error trying to insert auction")
	}

	// Goroutine que fecha o leilão automaticamente após o tempo configurado em AUCTION_INTERVAL
	go ar.closeAuctionAfter(auctionEntity.Id, getAuctionInterval())

	return nil
}

// closeAuctionAfter aguarda a duração e atualiza o status para Completed no MongoDB.
func (ar *AuctionRepository) closeAuctionAfter(auctionId string, duration time.Duration) {
	time.Sleep(duration)

	filter := bson.M{"_id": auctionId}
	update := bson.M{"$set": bson.M{"status": auction_entity.Completed}}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if _, err := ar.Collection.UpdateOne(ctx, filter, update); err != nil {
		logger.Error(fmt.Sprintf("Error trying to close auction %s", auctionId), err)
		return
	}

	logger.Info(fmt.Sprintf("Auction %s closed automatically after %s", auctionId, duration))
}

// getAuctionInterval lê AUCTION_INTERVAL (ex: "20s", "5m", "1h"). Padrão: 5 minutos.
func getAuctionInterval() time.Duration {
	duration, err := time.ParseDuration(os.Getenv("AUCTION_INTERVAL"))
	if err != nil {
		return 5 * time.Minute
	}
	return duration
}
