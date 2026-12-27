package message_repository

import (
	"time"

	message_model "github.com/evolution-foundation/evolution-go/pkg/message/model"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type MessageFilter struct {
	InstanceId    string
	Direction     string
	Status        string
	WebhookStatus string
	From          *time.Time
	To            *time.Time
	Limit         int
	Offset        int
}

type MessageSummary struct {
	Inbound      int64   `json:"inbound"`
	Outbound     int64   `json:"outbound"`
	Received     int64   `json:"received"`
	Sent         int64   `json:"sent"`
	Delivered    int64   `json:"delivered"`
	Read         int64   `json:"read"`
	Failed       int64   `json:"failed"`
	Total        int64   `json:"total"`
	AvgLatencyMs float64 `json:"avg_latency_ms"`
}

type MessageRepository interface {
	InsertMessage(message message_model.Message) error
	GetMessageByID(messageID string) (*message_model.Message, error)
	DeleteAllMessages() (int64, error)
	GetLatestMessageID(source string) (string, string, error)
	ListMessages(filter MessageFilter) ([]message_model.Message, int64, error)
	MessageSummary(filter MessageFilter) (MessageSummary, error)
	UpdateContent(messageID, content string) error
	UpdateWebhookStatus(messageID, status, url string) error
	UpdateWebhookResult(messageID, url, status string, attempts, statusCode int, errText string) error
}

type messageRepository struct {
	db *gorm.DB
}

func messageUpdateColumns(message message_model.Message) []string {
	updates := []string{"timestamp", "status", "source", "updated_at"}
	if len(message.Referral) > 0 {
		updates = append(updates, "referral")
	}

	return updates
}

func (m *messageRepository) InsertMessage(message message_model.Message) error {
	return m.db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "message_id"}},
		DoUpdates: clause.AssignmentColumns(messageUpdateColumns(message)),
	}).Create(&message).Error
}

func (m *messageRepository) GetMessageByID(messageID string) (*message_model.Message, error) {
	var message message_model.Message
	err := m.db.Where("message_id = ?", messageID).First(&message).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}

	return &message, nil
}

func (m *messageRepository) DeleteAllMessages() (int64, error) {
	result := m.db.Exec("DELETE FROM messages")
	return result.RowsAffected, result.Error
}

func (m *messageRepository) GetLatestMessageID(source string) (string, string, error) {
	var message message_model.Message
	err := m.db.Where("source = ?", source).Order("timestamp DESC").First(&message).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return "", "", nil
		}
		return "", "", err
	}

	return message.MessageID, message.Timestamp, nil
}

func (m *messageRepository) buildQuery(filter MessageFilter) *gorm.DB {
	query := m.db.Model(&message_model.Message{})
	if filter.InstanceId != "" {
		query = query.Where("instance_id = ?", filter.InstanceId)
	}
	if filter.Direction != "" {
		query = query.Where("direction = ?", filter.Direction)
	}
	if filter.Status != "" {
		query = query.Where("status = ?", filter.Status)
	}
	if filter.WebhookStatus != "" {
		query = query.Where("webhook_status = ?", filter.WebhookStatus)
	}
	if filter.From != nil {
		query = query.Where("created_at >= ?", *filter.From)
	}
	if filter.To != nil {
		query = query.Where("created_at <= ?", *filter.To)
	}
	return query
}

func (m *messageRepository) ListMessages(filter MessageFilter) ([]message_model.Message, int64, error) {
	query := m.buildQuery(filter)

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if filter.Limit <= 0 || filter.Limit > 500 {
		filter.Limit = 50
	}

	var messages []message_model.Message
	err := query.Order("created_at DESC").Limit(filter.Limit).Offset(filter.Offset).Find(&messages).Error
	if err != nil {
		return nil, 0, err
	}

	return messages, total, nil
}

func (m *messageRepository) MessageSummary(filter MessageFilter) (MessageSummary, error) {
	var summary MessageSummary
	query := m.buildQuery(filter)

	type row struct {
		Direction string
		Status    string
		Total     int64
	}
	var rows []row
	err := query.Select("direction, status, count(*) as total").Group("direction, status").Scan(&rows).Error
	if err != nil {
		return summary, err
	}

	for _, r := range rows {
		summary.Total += r.Total
		switch r.Direction {
		case message_model.DirectionInbound:
			summary.Inbound += r.Total
		case message_model.DirectionOutbound:
			summary.Outbound += r.Total
		}
		switch r.Status {
		case "Received":
			summary.Received += r.Total
		case "Sent":
			summary.Sent += r.Total
		case "Delivered":
			summary.Delivered += r.Total
		case "Read":
			summary.Read += r.Total
		case "Failed":
			summary.Failed += r.Total
		}
	}

	var avg struct {
		Avg float64
	}
	err = m.buildQuery(filter).
		Where("direction = ? AND latency_ms > 0", message_model.DirectionOutbound).
		Select("COALESCE(AVG(latency_ms), 0) as avg").
		Scan(&avg).Error
	if err != nil {
		return summary, err
	}
	summary.AvgLatencyMs = avg.Avg

	return summary, nil
}

func (m *messageRepository) UpdateContent(messageID, content string) error {
	return m.db.Model(&message_model.Message{}).
		Where("message_id = ?", messageID).
		Updates(map[string]interface{}{"content": content}).Error
}

func (m *messageRepository) UpdateWebhookStatus(messageID, status, url string) error {
	return m.db.Model(&message_model.Message{}).
		Where("message_id = ?", messageID).
		Updates(map[string]interface{}{"webhook_status": status, "webhook_url": url}).Error
}

func (m *messageRepository) UpdateWebhookResult(messageID, url, status string, attempts, statusCode int, errText string) error {
	updates := map[string]interface{}{
		"webhook_status":      status,
		"webhook_url":         url,
		"webhook_attempts":    attempts,
		"webhook_status_code": statusCode,
		"webhook_error":       errText,
	}
	for i := 0; i < 10; i++ {
		res := m.db.Model(&message_model.Message{}).
			Where("message_id = ?", messageID).
			Updates(updates)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected > 0 {
			return nil
		}
		time.Sleep(200 * time.Millisecond)
	}

	stub := message_model.Message{
		MessageID:         messageID,
		WebhookStatus:     status,
		WebhookUrl:        url,
		WebhookAttempts:   attempts,
		WebhookStatusCode: statusCode,
		WebhookError:      errText,
	}
	return m.db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "message_id"}},
		DoUpdates: clause.AssignmentColumns([]string{"webhook_status", "webhook_url", "webhook_attempts", "webhook_status_code", "webhook_error"}),
	}).Create(&stub).Error
}

func NewMessageRepository(db *gorm.DB) MessageRepository {
	return &messageRepository{db: db}
}
