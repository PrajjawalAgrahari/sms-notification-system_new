package com.sms.sender.service;

import com.sms.sender.model.SmsEvent;
import com.sms.sender.model.SmsRequest;
import com.sms.sender.model.SmsResponse;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.stereotype.Service;
import java.util.UUID;

@Service
public class SmsService {
    
    @Autowired
    private BlockListService blockListService;
    
    @Autowired
    private ThirdPartySmsService thirdPartySmsService;
    
    @Autowired
    private KafkaProducerService kafkaProducerService;
    
    public SmsResponse sendSms(SmsRequest request) {
        // Validate request
        if (request.getPhoneNumber() == null || request.getMessage() == null) {
            return new SmsResponse("FAIL", "Invalid request", null);
        }
        
        // Check if number is blocked
        if (blockListService.isBlocked(request.getPhoneNumber())) {
            return new SmsResponse("BLOCKED", 
                "Phone number is blocked", null);
        }
        
        // Generate message ID
        String messageId = UUID.randomUUID().toString();
        
        // Call 3rd party SMS API (mocked)
        String status = thirdPartySmsService.sendSms(
            request.getPhoneNumber(), 
            request.getMessage()
        );
        
        // Create and send event to Kafka
        SmsEvent event = new SmsEvent(
            messageId,
            request.getPhoneNumber(),
            request.getMessage(),
            status
        );
        
        try {
            kafkaProducerService.sendSmsEvent(event);
        } catch (Exception e) {
            // Log error but don't fail the request
            System.err.println("Failed to send event to Kafka: " + e.getMessage());
        }
        
        return new SmsResponse(status, "SMS processed", messageId);
    }
}