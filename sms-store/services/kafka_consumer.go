package services

import (
	"context"
	"encoding/json"
	"log"

	"github.com/IBM/sarama"
	"github.com/PrajjawalAgrahari/sms-store/models"
)

type KafkaConsumer struct {
	consumer      sarama.ConsumerGroup
	mongoService  *MongoDBService
	topic         string
	consumerGroup string
}

func NewKafkaConsumer(brokers []string, topic, consumerGroup string, mongoService *MongoDBService) (*KafkaConsumer, error) {
	config := sarama.NewConfig()
	config.Consumer.Return.Errors = true
	config.Consumer.Offsets.Initial = sarama.OffsetOldest

	consumer, err := sarama.NewConsumerGroup(brokers, consumerGroup, config)
	if err != nil {
		return nil, err
	}

	return &KafkaConsumer{
		consumer:      consumer,
		mongoService:  mongoService,
		topic:         topic,
		consumerGroup: consumerGroup,
	}, nil
}

func (k *KafkaConsumer) Start() {
	go func() {
		for {
			handler := &ConsumerGroupHandler{mongoService: k.mongoService}
			ctx := context.Background()
			err := k.consumer.Consume(ctx, []string{k.topic}, handler)
			if err != nil {
				log.Printf("Error consuming: %v", err)
			}
		}
	}()

	go func() {
		for err := range k.consumer.Errors() {
			log.Printf("Kafka consumer error: %v", err)
		}
	}()

	log.Printf("Kafka consumer started for topic: %s", k.topic)
}

func (k *KafkaConsumer) Close() error {
	return k.consumer.Close()
}

type ConsumerGroupHandler struct {
	mongoService *MongoDBService
}

func (h *ConsumerGroupHandler) Setup(_ sarama.ConsumerGroupSession) error   { return nil }
func (h *ConsumerGroupHandler) Cleanup(_ sarama.ConsumerGroupSession) error { return nil }

func (h *ConsumerGroupHandler) ConsumeClaim(session sarama.ConsumerGroupSession, claim sarama.ConsumerGroupClaim) error {
	for message := range claim.Messages() {
		var event models.SmsEvent
		err := json.Unmarshal(message.Value, &event)
		if err != nil {
			log.Printf("Error unmarshaling message: %v", err)
			session.MarkMessage(message, "")
			continue
		}

		log.Printf("Received SMS event: MessageID=%s, Status=%s", event.MessageID, event.Status)

		err = h.mongoService.InsertSmsEvent(&event)
		if err != nil {
			log.Printf("Error storing SMS event: %v", err)
		} else {
			log.Printf("SMS event stored successfully: %s", event.MessageID)
		}

		session.MarkMessage(message, "")
	}

	return nil
}
