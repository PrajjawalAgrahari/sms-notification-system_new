package services

import (
    "context"
    "log"
    "time"

    "github.com/PrajjawalAgrahari/sms-store/models"
    "go.mongodb.org/mongo-driver/bson"
    "go.mongodb.org/mongo-driver/mongo"
    "go.mongodb.org/mongo-driver/mongo/options"
)

type MongoDBService struct {
    client     *mongo.Client
    collection *mongo.Collection
}

func NewMongoDBService(uri, database, collection string) (*MongoDBService, error) {
    ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
    defer cancel()

    client, err := mongo.Connect(ctx, options.Client().ApplyURI(uri))
    if err != nil {
        return nil, err
    }

    // Ping to verify connection
    err = client.Ping(ctx, nil)
    if err != nil {
        return nil, err
    }

    log.Println("Connected to MongoDB")

    coll := client.Database(database).Collection(collection)

    return &MongoDBService{
        client:     client,
        collection: coll,
    }, nil
}

func (m *MongoDBService) InsertSmsEvent(event *models.SmsEvent) error {
    ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
    defer cancel()

    _, err := m.collection.InsertOne(ctx, event)
    return err
}

func (m *MongoDBService) GetUserMessages(phoneNumber string) ([]models.SmsEvent, error) {
    ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
    defer cancel()

    filter := bson.M{"phoneNumber": phoneNumber}
    cursor, err := m.collection.Find(ctx, filter)
    if err != nil {
        return nil, err
    }
    defer cursor.Close(ctx)

    var messages []models.SmsEvent
    if err = cursor.All(ctx, &messages); err != nil {
        return nil, err
    }

	log.Printf("Fetched %d messages for phoneNumber: %s", len(messages), phoneNumber)

    return messages, nil
}

func (m *MongoDBService) Close() error {
    ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
    defer cancel()
    return m.client.Disconnect(ctx)
}