package handlers

import (
	"encoding/json"
	"log"
	"net/http"
	"strings"

	"github.com/PrajjawalAgrahari/sms-store/services"
)

type SmsHandler struct {
    mongoService *services.MongoDBService
}

func NewSmsHandler(mongoService *services.MongoDBService) *SmsHandler {
    return &SmsHandler{mongoService: mongoService}
}

func (h *SmsHandler) GetUserMessages(w http.ResponseWriter, r *http.Request) {
    // Extract phoneNumber from path: /v1/user/{phoneNumber}/messages
    path := r.URL.Path
    // Simple parsing (you can use gorilla/mux for better routing)
    phoneNumber := extractPhoneNumber(path)

	log.Printf("Fetching messages for phoneNumber: %s", phoneNumber)

    if phoneNumber == "" {
        http.Error(w, "Invalid phone number", http.StatusBadRequest)
        return
    }

    messages, err := h.mongoService.GetUserMessages(phoneNumber)
    if err != nil {
        log.Printf("Error fetching messages: %v", err)
        http.Error(w, "Internal server error", http.StatusInternalServerError)
        return
    }

    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(messages)
}

func (h *SmsHandler) Health(w http.ResponseWriter, r *http.Request) {
    w.WriteHeader(http.StatusOK)
    w.Write([]byte("SMS Store Service is running"))
}

// Simple helper to extract phoneNumber from path
func extractPhoneNumber(path string) string {
    parts := strings.Split(path, "/")
    // Path parts: ["", "v1", "user", "{phoneNumber}", "messages"]
    if len(parts) >= 5 && parts[1] == "v1" && parts[2] == "user" && parts[4] == "messages" {
        return parts[3]
    }
    return ""
}