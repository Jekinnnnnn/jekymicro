package model

// Mail is the MongoDB document structure for a mail message.
type Mail struct {
	ID         string `bson:"_id"`
	Owner      string `bson:"owner"`
	From       string `bson:"from"`
	CreateTime int64  `bson:"ct"`
	TemplateID string `bson:"tid"`
	Reward     []byte `bson:"r"`    // JSON string
	Args       []byte `bson:"args"` // JSON string
	Title      string `bson:"title"`
	MainText   string `bson:"main_text"`
	ReadFlag   bool   `bson:"read_flag"`
	RewardFlag bool   `bson:"reward_flag"`
}

// RewardClaimed returns true if the reward has been claimed.
func (m *Mail) RewardClaimed() bool {
	return m.RewardFlag
}

// IsUnread returns true if the mail has not been read.
func (m *Mail) IsUnread() bool {
	return !m.ReadFlag
}
