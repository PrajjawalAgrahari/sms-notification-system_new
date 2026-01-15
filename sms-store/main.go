package main

import (
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/PrajjawalAgrahari/sms-store/handlers"
	"github.com/PrajjawalAgrahari/sms-store/services"
)

func main() {
	// Configuration
	mongoURI := getEnv("MONGO_URI", "mongodb://localhost:27017")
	mongoDatabase := getEnv("MONGO_DATABASE", "smsdb")
	mongoCollection := getEnv("MONGO_COLLECTION", "messages")
	kafkaBrokers := []string{getEnv("KAFKA_BROKER", "localhost:9092")}
	kafkaTopic := getEnv("KAFKA_TOPIC", "sms-events")
	kafkaGroup := getEnv("KAFKA_GROUP", "sms-store-group")
	serverPort := getEnv("SERVER_PORT", ":8081")

	log.Println("Starting SMS Store Service...")
	log.Printf("MongoDB URI: %s", mongoURI)
	log.Printf("Kafka Broker: %s", kafkaBrokers[0])
	log.Printf("Kafka Topic: %s", kafkaTopic)
	log.Printf("Server Port: %s", serverPort)

	// Initialize MongoDB
	mongoService, err := services.NewMongoDBService(mongoURI, mongoDatabase, mongoCollection)
	if err != nil {
		log.Fatalf("Failed to connect to MongoDB: %v", err)
	}
	defer mongoService.Close()
	log.Println("✓ MongoDB connected successfully")

	// Initialize Kafka Consumer
	kafkaConsumer, err := services.NewKafkaConsumer(kafkaBrokers, kafkaTopic, kafkaGroup, mongoService)
	if err != nil {
		log.Fatalf("Failed to create Kafka consumer: %v", err)
	}
	defer kafkaConsumer.Close()

	// Start Kafka consumer
	kafkaConsumer.Start()
	log.Println("✓ Kafka consumer started successfully")

	// Initialize HTTP handlers
	smsHandler := handlers.NewSmsHandler(mongoService)

	// Setup HTTP routes
	http.HandleFunc("/v1/user/", smsHandler.GetUserMessages)
	http.HandleFunc("/health", smsHandler.Health)

	// Start HTTP server in a goroutine
	log.Printf("✓ Starting HTTP server on %s", serverPort)
	go func() {
		if err := http.ListenAndServe(serverPort, nil); err != nil {
			log.Fatalf("HTTP server error: %v", err)
		}
	}()

	log.Println("=================================")
	log.Println("SMS Store Service is running!")
	log.Println("Press Ctrl+C to shutdown")
	log.Println("=================================")

	// Wait for interrupt signal to gracefully shutdown
	sigterm := make(chan os.Signal, 1)
	signal.Notify(sigterm, syscall.SIGINT, syscall.SIGTERM)
	<-sigterm

	log.Println("\nReceived shutdown signal...")
	log.Println("Shutting down gracefully...")
	log.Println("Service stopped")
}

// getEnv retrieves environment variable or returns default value
func getEnv(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}