// Package interactions provides reactions, bookmarks, follows
package interactions

type ReactionType string

const (
	ReactionLike      ReactionType = "👍"
	ReactionWow       ReactionType = "😮"
	ReactionCelebrate ReactionType = "🎉"
	ReactionLightbulb ReactionType = "💡"
	ReactionLove      ReactionType = "❤️"
)

type Reaction struct {
	ID        string `gorm:"type:uuid;primary_key"`
	UserID    string `gorm:"type:uuid;not null;index"`
	Type      string `gorm:"size:20;not null"`
	Subject   string `gorm:"size:20;not null"`
	SubjectID string `gorm:"type:uuid;not null"`
}

type Bookmark struct {
	ID        string `gorm:"type:uuid;primary_key"`
	UserID    string `gorm:"type:uuid;not null;index"`
	TopicID   string `gorm:"type:uuid;not null;index"`
	Note      string `gorm:"size:500"`
	CreatedAt time.Time
}

type Follow struct {
	ID         string `gorm:"type:uuid;primary_key"`
	FollowerID string `gorm:"type:uuid;not null;index"`
	FolloweeID string `gorm:"type:uuid;not null;index"`
	CreatedAt  time.Time
}

func (s *Service) ToggleReaction(userID, subject, subjectID, reaction string) (*Reaction, error) {
	// Check if reaction exists
	existing := &Reaction{}
	s.db.Where("user_id = ? AND type = ? AND subject = ? AND subject_id = ?",
		userID, reaction, subject, subjectID).First(existing)

	if existing.ID != "" {
		// Remove reaction
		return existing, s.db.Delete(existing).Error
	}

	// Add reaction
	newReaction := &Reaction{
		UserID:    userID,
		Type:      reaction,
		Subject:   subject,
		SubjectID: subjectID,
	}

	return newReaction, s.db.Create(newReaction).Error
}

func (s *Service) ToggleBookmark(userID, topicID, note string) (*Bookmark, error) {
	bookmark := &Bookmark{UserID: userID, TopicID: topicID, Note: note}

	existing := &Bookmark{}
	s.db.Where("user_id = ? AND topic_id = ?", userID, topicID).First(existing)

	if existing.ID != "" {
		return existing, s.db.Delete(existing).Error
	}

	return bookmark, s.db.Create(bookmark).Error
}

type Service struct {
	db *gorm.DB
}

func NewService(db *gorm.DB) *Service {
	return &Service{db: db}
}
