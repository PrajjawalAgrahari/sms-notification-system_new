package com.sms.sender.service;

import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.data.redis.core.RedisTemplate;
import org.springframework.stereotype.Service;

@Service
public class BlockListService {
    
    private static final String BLOCK_LIST_KEY = "sms:blocklist";
    
    @Autowired
    private RedisTemplate<String, String> redisTemplate;
    
    public boolean isBlocked(String phoneNumber) {
        return Boolean.TRUE.equals(
            redisTemplate.opsForSet().isMember(BLOCK_LIST_KEY, phoneNumber)
        );
    }
    
    public void addToBlockList(String phoneNumber) {
        redisTemplate.opsForSet().add(BLOCK_LIST_KEY, phoneNumber);
    }
    
    public void removeFromBlockList(String phoneNumber) {
        redisTemplate.opsForSet().remove(BLOCK_LIST_KEY, phoneNumber);
    }
}
