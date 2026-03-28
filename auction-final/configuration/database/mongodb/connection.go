package mongodb

import (
	"context"
	"fullcycle-auction_go/configuration/logger"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"os"
	"time"
)

const (
	MONGODB_URL = "MONGODB_URL"
	MONGODB_DB  = "MONGODB_DB"
)

func NewMongoDBConnection(ctx context.Context) (*mongo.Database, error) {
	mongoURL := os.Getenv(MONGODB_URL)
	mongoDatabase := os.Getenv(MONGODB_DB)

	// Retry até 10x com intervalo de 3s para dar tempo ao MongoDB inicializar
	var client *mongo.Client
	var err error

	for i := 0; i < 10; i++ {
		client, err = mongo.Connect(ctx, options.Client().ApplyURI(mongoURL))
		if err != nil {
			logger.Error("Error trying to connect to mongodb", err)
			time.Sleep(3 * time.Second)
			continue
		}

		pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
		err = client.Ping(pingCtx, nil)
		cancel()

		if err == nil {
			break
		}

		logger.Error("Error trying to ping mongodb, retrying...", err)
		time.Sleep(3 * time.Second)
	}

	if err != nil {
		logger.Error("Could not connect to MongoDB after retries", err)
		return nil, err
	}

	return client.Database(mongoDatabase), nil
}
