package message_model

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

const (
	DirectionInbound  = "INBOUND"
	DirectionOutbound = "OUTBOUND"
)

type Message struct {
	Id                string          `json:"id" gorm:"type:uuid;primaryKey"`
	MessageID         string          `json:"message_id" gorm:"unique"`
	InstanceId        string          `json:"instance_id" gorm:"index"`
	Direction         string          `json:"direction" gorm:"index"`
	Timestamp         string          `json:"timestamp"`
	Status            string          `json:"status"`
	Source            string          `json:"source"`
	ChatJID           string          `json:"chat_jid" gorm:"column:chat_jid;index"`
	SenderJID         string          `json:"sender_jid" gorm:"column:sender_jid"`
	MessageType       string          `json:"message_type"`
	IsGroup           bool            `json:"is_group"`
	LatencyMs         int64           `json:"latency_ms"`
	Error             string          `json:"error"`
	Content           string          `json:"content" gorm:"type:text"`
	WebhookStatus     string          `json:"webhook_status" gorm:"index"`
	WebhookUrl        string          `json:"webhook_url"`
	WebhookAttempts   int             `json:"webhook_attempts"`
	WebhookStatusCode int             `json:"webhook_status_code"`
	WebhookError      string          `json:"webhook_error" gorm:"type:text"`
	Referral          json.RawMessage `json:"referral,omitempty" gorm:"type:jsonb"`
	CreatedAt         time.Time       `json:"created_at" gorm:"index"`
	UpdatedAt         time.Time       `json:"updated_at"`
}

func (m *Message) BeforeCreate(tx *gorm.DB) (err error) {
	m.Id = uuid.New().String()
	return
}
