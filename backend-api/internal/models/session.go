package models

import "time"

// Session representa uma sessão de usuário (JWT tracking)
type Session struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	ClienteID  uint      `gorm:"not null;index" json:"cliente_id"`
	TokenHash  string    `gorm:"size:255;not null;index" json:"-"`
	ExpiresAt  time.Time `gorm:"not null;index" json:"expires_at"`
	CreatedAt  time.Time `json:"created_at"`
	IPAddress  string    `gorm:"size:45" json:"ip_address"`
	UserAgent  string    `gorm:"type:text" json:"user_agent"`
	
	// Relacionamento
	Cliente Cliente `gorm:"foreignKey:ClienteID" json:"-"`
}

// TableName especifica o nome da tabela
func (Session) TableName() string {
	return "sessoes"
}
