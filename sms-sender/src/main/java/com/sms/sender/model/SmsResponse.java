package com.sms.sender.model;

public class SmsResponse {
    private String status;
    private String message;
    private String messageId;

    public SmsResponse(String status, String message, String messageId) {
        this.status = status;
        this.message = message;
        this.messageId = messageId;
    }

    // Getters and Setters
    public String getStatus() {
        return status;
    }

    public void setStatus(String status) {
        this.status = status;
    }

    public String getMessage() {
        return message;
    }

    public void setMessage(String message) {
        this.message = message;
    }

    public String getMessageId() {
        return messageId;
    }

    public void setMessageId(String messageId) {
        this.messageId = messageId;
    }
}