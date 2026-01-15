package com.sms.sender.service;

import com.fasterxml.jackson.databind.ObjectMapper;
import com.fasterxml.jackson.datatype.jsr310.JavaTimeModule;
import com.sms.sender.model.SmsEvent;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.beans.factory.annotation.Value;
import org.springframework.kafka.core.KafkaTemplate;
import org.springframework.stereotype.Service;

@Service
public class KafkaProducerService {
    
    @Autowired
    private KafkaTemplate<String, String> kafkaTemplate;
    
    @Value("${sms.kafka.topic}")
    private String topic;
    
    private final ObjectMapper objectMapper;
    
    public KafkaProducerService() {
        this.objectMapper = new ObjectMapper();
        this.objectMapper.registerModule(new JavaTimeModule());
    }
    
    public void sendSmsEvent(SmsEvent event) {
        try {
            String jsonEvent = objectMapper.writeValueAsString(event);
            kafkaTemplate.send(topic, event.getMessageId(), jsonEvent);
        } catch (Exception e) {
            throw new RuntimeException("Failed to send event to Kafka", e);
        }
    }
} 