package zend

import "io"

// VoiceFallback configures SMS fallback for a voice call.
type VoiceFallback struct {
	SMS      bool   `json:"sms"`
	SMSText  string `json:"sms_text,omitempty"`
	SenderID string `json:"sender_id,omitempty"`
}

// SendVoiceParams are the options for VoiceService.Send.
type SendVoiceParams struct {
	Recipients  []string       `json:"recipients"`
	Text        string         `json:"text,omitempty"`
	VoiceURL    string         `json:"voice_url,omitempty"`
	Voice       string         `json:"voice,omitempty"` // "female" | "male"
	Retry       *bool          `json:"retry,omitempty"`
	CallbackURL string         `json:"callback_url,omitempty"`
	Fallback    *VoiceFallback `json:"fallback,omitempty"`
}

// VoiceSendResult is the acknowledgement returned by Send.
type VoiceSendResult struct {
	BatchID         string   `json:"batch_id"`
	Recipients      int      `json:"recipients"`
	MessageIDs      []string `json:"message_ids"`
	Status          string   `json:"status"`
	CreditsReserved int      `json:"credits_reserved,omitempty"`
}

// VoiceCounts summarizes per-outcome counts for a batch.
type VoiceCounts struct {
	Total        int `json:"total"`
	Answered     int `json:"answered"`
	NoAnswer     int `json:"no_answer"`
	Busy         int `json:"busy"`
	Failed       int `json:"failed"`
	FallbackSent int `json:"fallback_sent"`
}

// VoiceBatch is a voice batch record.
type VoiceBatch struct {
	BatchID         string       `json:"batch_id"`
	Source          string       `json:"source,omitempty"`
	Text            string       `json:"text,omitempty"`
	Voice           string       `json:"voice,omitempty"`
	AudioURL        string       `json:"audio_url,omitempty"`
	Status          string       `json:"status"`
	Counts          *VoiceCounts `json:"counts,omitempty"`
	UnitCost        float64      `json:"unit_cost,omitempty"`
	CreditsReserved int          `json:"credits_reserved,omitempty"`
	ErrorMessage    string       `json:"error_message,omitempty"`
	CreatedAt       string       `json:"created_at,omitempty"`
}

// VoiceRecipient is a per-recipient result within a batch.
type VoiceRecipient struct {
	ID              string `json:"id"`
	To              string `json:"to"`
	Status          string `json:"status"`
	ErrorMessage    string `json:"error_message,omitempty"`
	VoiceRefunded   bool   `json:"voice_refunded,omitempty"`
	FallbackSMSSent bool   `json:"fallback_sms_sent,omitempty"`
}

// VoiceBatchDetail is a batch plus its per-recipient results (Get).
type VoiceBatchDetail struct {
	Batch      VoiceBatch       `json:"batch"`
	Recipients []VoiceRecipient `json:"recipients"`
}

// VoiceBatchList is a page of voice batches.
type VoiceBatchList struct {
	Batches []VoiceBatch `json:"batches"`
	Total   int          `json:"total"`
	Page    int          `json:"page,omitempty"`
	Limit   int          `json:"limit,omitempty"`
}

// VoiceUpload is the result of Upload.
type VoiceUpload struct {
	URL string `json:"url"`
}

// VoiceService sends voice calls and manages voice batches.
type VoiceService struct {
	client *Client
}

// Send submits a voice batch (text-to-speech or a hosted audio URL).
func (s *VoiceService) Send(params SendVoiceParams) (*VoiceSendResult, error) {
	return do[VoiceSendResult](s.client, "POST", "/voice/send", requestOptions{body: params})
}

// Get fetches a voice batch and its per-recipient results.
func (s *VoiceService) Get(batchID string) (*VoiceBatchDetail, error) {
	return do[VoiceBatchDetail](s.client, "GET", "/voice/"+batchID, requestOptions{})
}

// List returns a page of voice batches.
func (s *VoiceService) List(params ListParams) (*VoiceBatchList, error) {
	return do[VoiceBatchList](s.client, "GET", "/voice", requestOptions{query: params.values()})
}

// Upload uploads an audio file and returns its hosted URL for use as VoiceURL.
func (s *VoiceService) Upload(file io.Reader, filename string) (*VoiceUpload, error) {
	return do[VoiceUpload](s.client, "POST", "/voice/upload", requestOptions{
		multipart: &multipartBody{fieldName: "file", filename: filename, reader: file},
	})
}
