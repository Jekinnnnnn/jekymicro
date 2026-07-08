// Package payload defines the client-facing mail structures and the mapping
// from the internal model. Keeping these types in a dedicated package avoids
// coupling the User service module to the internal model details.
package payload

import "github.com/jekymicro/jekymicro/mail/internal/model"

// MailClient represents the client-visible fields of a mail.
type MailClient struct {
	MailID     string `json:"mail_id"`
	TemplateID string `json:"template_id"`
	Owner      string `json:"owner"`
	From       string `json:"from"`
	CreateTime int64  `json:"create_time"`
	Title      string `json:"title"`
	MainText   string `json:"main_text"`
	Args       string `json:"args"`
	Reward     string `json:"reward"`
	ReadFlag   bool   `json:"read_flag"`
	RewardFlag bool   `json:"reward_flag"`
}

// MarkReadRequest is sent by the client to mark a mail as read.
type MarkReadRequest struct {
	MailID string `json:"mail_id"`
}

// MarkReadResponse is sent back to the client after marking a mail as read.
type MarkReadResponse struct {
	MailID string `json:"mail_id"`
}

// UnreadMailList is the payload pushed to the client.
type UnreadMailList struct {
	Mails []MailClient `json:"mails"`
}

// ModelToClient converts an internal mail model to its client representation.
func ModelToClient(m model.Mail) MailClient {
	return MailClient{
		MailID:     m.ID,
		TemplateID: m.TemplateID,
		Owner:      m.Owner,
		From:       m.From,
		CreateTime: m.CreateTime,
		Title:      m.Title,
		MainText:   m.MainText,
		Args:       string(m.Args),
		Reward:     string(m.Reward),
		ReadFlag:   m.ReadFlag,
		RewardFlag: m.RewardFlag,
	}
}
