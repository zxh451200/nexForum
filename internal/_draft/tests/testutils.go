// Test utilities and mock data for NexForum
package tests

import (
	"time"

	"github.com/google/uuid"
)

// MockUser creates a test user
func MockUser(id string) map[string]interface{} {
	return map[string]interface{}{
		"id":       id,
		"email":    "test@example.com",
		"nickname": "Test User",
	}
}

// MockTopic creates a test topic
func MockTopic(id, categoryID string) map[string]interface{} {
	now := time.Now()
	return map[string]interface{}{
		"id":          id,
		"title":       map[string]string{"en": "Test Topic Title"},
		"category_id": categoryID,
		"author_id":   "user-123",
		"content":     "This is test content...",
		"status":      "published",
		"created_at":  now,
	}
}

// MockPost creates a test post/reply
func MockPost(id, topicID string) map[string]interface{} {
	return map[string]interface{}{
		"id":        id,
		"topic_id":  topicID,
		"author_id": "user-123",
		"content":   "This is a reply to the topic.",
		"status":    "published",
	}
}

// GenerateUUID generates a new UUID string
func GenerateUUID() string {
	return uuid.New().String()
}
