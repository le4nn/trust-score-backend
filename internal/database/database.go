package database

import (
	"context"
	"log"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"go.mongodb.org/mongo-driver/bson"
)

const (
	DatabaseName = "trust_score_db"
	UsersCollection = "users"
	RefreshTokensCollection = "refresh_tokens"
	CardsCollection = "cards"
)

// InitMongoDB инициализирует подключение к MongoDB Atlas
func InitMongoDB(mongoURI string) (*mongo.Database, error) {
	// Настройки клиента
	clientOptions := options.Client().ApplyURI(mongoURI)
	
	// Создание контекста с таймаутом
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Подключение к MongoDB
	client, err := mongo.Connect(ctx, clientOptions)
	if err != nil {
		return nil, err
	}

	// Проверка подключения
	err = client.Ping(ctx, nil)
	if err != nil {
		return nil, err
	}

	db := client.Database(DatabaseName)

	// Создание индексов
	if err := createIndexes(ctx, db); err != nil {
		return nil, err
	}

	log.Println("MongoDB connection established and indexes created")
	return db, nil
}

// createIndexes создает необходимые индексы для коллекций
func createIndexes(ctx context.Context, db *mongo.Database) error {
	// Индекс для уникального email в коллекции users
	usersCollection := db.Collection(UsersCollection)
	emailIndex := mongo.IndexModel{
		Keys: bson.D{{Key: "email", Value: 1}},
		Options: options.Index().SetUnique(true),
	}
	
	_, err := usersCollection.Indexes().CreateOne(ctx, emailIndex)
	if err != nil {
		return err
	}

	// Индекс для refresh tokens
	tokensCollection := db.Collection(RefreshTokensCollection)
	
	// Уникальный индекс для токена
	tokenIndex := mongo.IndexModel{
		Keys: bson.D{{Key: "token", Value: 1}},
		Options: options.Index().SetUnique(true),
	}
	
	_, err = tokensCollection.Indexes().CreateOne(ctx, tokenIndex)
	if err != nil {
		return err
	}

	// Индекс для user_id в refresh tokens
	userIdIndex := mongo.IndexModel{
		Keys: bson.D{{Key: "user_id", Value: 1}},
	}
	
	_, err = tokensCollection.Indexes().CreateOne(ctx, userIdIndex)
	if err != nil {
		return err
	}

	// TTL индекс для автоматического удаления истекших токенов
	ttlIndex := mongo.IndexModel{
		Keys: bson.D{{Key: "expires_at", Value: 1}},
		Options: options.Index().SetExpireAfterSeconds(0), // Удаляет документы когда expires_at < now
	}
	
	_, err = tokensCollection.Indexes().CreateOne(ctx, ttlIndex)
	if err != nil {
		return err
	}

	// Индекс для карт (по user_id)
	cardsCollection := db.Collection(CardsCollection)
	cardUserIndex := mongo.IndexModel{
		Keys: bson.D{{Key: "user_id", Value: 1}},
	}
	_, err = cardsCollection.Indexes().CreateOne(ctx, cardUserIndex)
	return err
}

// GetCollection возвращает коллекцию по имени
func GetCollection(db *mongo.Database, collectionName string) *mongo.Collection {
	return db.Collection(collectionName)
}
