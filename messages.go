package zend

// Channel is a delivery channel for a message.
type Channel string

const (
	ChannelSMS      Channel = "sms"
	ChannelWhatsApp Channel = "whatsapp"
)

// MessageStatus is the lifecycle status of a message.
type MessageStatus string

const (
	MessageStatusPending    MessageStatus = "pending"
	MessageStatusQueued     MessageStatus = "queued"
	MessageStatusProcessing MessageStatus = "processing"
	MessageStatusSent       MessageStatus = "sent"
	MessageStatusDelivered  MessageStatus = "delivered"
	MessageStatusFailed     MessageStatus = "failed"
	MessageStatusCancelled  MessageStatus = "cancelled"
)

// SendMessageParams are the options for MessagesService.Send.
type SendMessageParams struct {
	To                string         `json:"to"`
	Body              string         `json:"body,omitempty"`
	PreferredChannels []Channel      `json:"preferred_channels,omitempty"`
	TemplateID        string         `json:"template_id,omitempty"`
	TemplateParams    map[string]any `json:"template_params,omitempty"`
	SenderID          string         `json:"sender_id,omitempty"`
	ScheduledFor      string         `json:"scheduled_for,omitempty"`
	FallbackEnabled   *bool          `json:"fallback_enabled,omitempty"`
	WebhookURL        string         `json:"webhook_url,omitempty"`
	Priority          string         `json:"priority,omitempty"`          // low|normal|high|urgent
	DeliveryPriority  string         `json:"delivery_priority,omitempty"` // cost|speed|reliability
}

// BulkMessageItem is a single recipient within a bulk send.
type BulkMessageItem struct {
	To             string         `json:"to"`
	Body           string         `json:"body"`
	TemplateParams map[string]any `json:"template_params,omitempty"`
	CampaignID     string         `json:"campaign_id,omitempty"`
}

// BulkMessageParams are the options for MessagesService.SendBulk.
type BulkMessageParams struct {
	Messages          []BulkMessageItem `json:"messages"`
	PreferredChannels []Channel         `json:"preferred_channels,omitempty"`
	TemplateID        string            `json:"template_id,omitempty"`
	FallbackEnabled   *bool             `json:"fallback_enabled,omitempty"`
	DeliveryPriority  string            `json:"delivery_priority,omitempty"`
	WebhookURL        string            `json:"webhook_url,omitempty"`
	SenderID          string            `json:"sender_id,omitempty"`
}

// SendMessageResult is the acknowledgement returned by Send.
type SendMessageResult struct {
	ID            string        `json:"id"`
	Status        MessageStatus `json:"status"`
	EstimatedCost float64       `json:"estimated_cost,omitempty"`
	Message       string        `json:"message,omitempty"`
}

// DeliveryAttempt records one channel attempt for a message.
type DeliveryAttempt struct {
	Channel      Channel `json:"channel"`
	Status       string  `json:"status"`
	AttemptedAt  string  `json:"attempted_at,omitempty"`
	Cost         float64 `json:"cost,omitempty"`
	ErrorMessage string  `json:"error_message,omitempty"`
}

// Message is the full message record returned by Get and within List.
type Message struct {
	ID               string            `json:"id"`
	Status           MessageStatus     `json:"status"`
	ChannelUsed      Channel           `json:"channel_used,omitempty"`
	To               string            `json:"to,omitempty"`
	Body             string            `json:"body,omitempty"`
	TotalCost        float64           `json:"total_cost,omitempty"`
	DeliveryAttempts []DeliveryAttempt `json:"delivery_attempts,omitempty"`
	CreatedAt        string            `json:"created_at,omitempty"`
	SentAt           string            `json:"sent_at,omitempty"`
	ErrorMessage     string            `json:"error_message,omitempty"`
}

// MessageList is a page of messages.
type MessageList struct {
	Messages []Message `json:"messages"`
	Total    int       `json:"total"`
	Page     int       `json:"page,omitempty"`
	Pages    int       `json:"pages,omitempty"`
}

// BulkMessageResult is the acknowledgement returned by SendBulk.
type BulkMessageResult struct {
	Total    int                 `json:"total,omitempty"`
	Queued   int                 `json:"queued,omitempty"`
	Messages []SendMessageResult `json:"messages,omitempty"`
}

// MessagesService sends and manages SMS/WhatsApp messages.
type MessagesService struct {
	client *Client
}

// Send queues a single SMS or WhatsApp message.
func (s *MessagesService) Send(params SendMessageParams) (*SendMessageResult, error) {
	return do[SendMessageResult](s.client, "POST", "/messages", requestOptions{body: params})
}

// SendBulk queues many messages in one call.
func (s *MessagesService) SendBulk(params BulkMessageParams) (*BulkMessageResult, error) {
	return do[BulkMessageResult](s.client, "POST", "/messages/bulk", requestOptions{body: params})
}

// Get fetches a message by ID.
func (s *MessagesService) Get(id string) (*Message, error) {
	return do[Message](s.client, "GET", "/messages/"+id, requestOptions{})
}

// List returns a page of messages.
func (s *MessagesService) List(params ListParams) (*MessageList, error) {
	return do[MessageList](s.client, "GET", "/messages", requestOptions{query: params.values()})
}

// Cancel cancels a pending message.
func (s *MessagesService) Cancel(id string) (*Message, error) {
	return do[Message](s.client, "PUT", "/messages/"+id+"/cancel", requestOptions{})
}

// Retry retries a failed message.
func (s *MessagesService) Retry(id string) (*Message, error) {
	return do[Message](s.client, "PUT", "/messages/"+id+"/retry", requestOptions{})
}
