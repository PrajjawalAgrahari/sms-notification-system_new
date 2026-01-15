package com.sms.sender.service;

import org.springframework.stereotype.Service;
import java.util.Random;

@Service
public class ThirdPartySmsService {
    
    private final Random random = new Random();
    
    public String sendSms(String phoneNumber, String message) {
        // Mock 3rd party API call
        // Simulate network delay
        try {
            Thread.sleep(100 + random.nextInt(200));
        } catch (InterruptedException e) {
            Thread.currentThread().interrupt();
        }
        
        // Randomly return SUCCESS or FAIL (80% success rate)
        return random.nextInt(100) < 80 ? "SUCCESS" : "FAIL";
    }
}