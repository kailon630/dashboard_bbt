package models

import (
	"time"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// Roles disponíveis no sistema
const (
	RoleSuperAdmin = "super_admin" // Acesso total: criar admins, gerenciar tudo
	RoleAdmin      = "admin"      // Gerenciar grupos, cache, credenciais
	RoleUser       = "user"       // Acesso apenas ao dashboard
)

// Cliente representa um usuário do sistema
type Cliente struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	Nome      string         `gorm:"size:255;not null" json:"nome"`
	Email     string         `gorm:"size:255;not null;uniqueIndex" json:"email"`
	SenhaHash string         `gorm:"size:255;not null" json:"-"` // Não expor no JSON
	Role      string         `gorm:"size:50;default:'user';index" json:"role"`

	// Credenciais Wintour
	WintourUsuario        string `gorm:"column:wintour_usuario;size:100" json:"wintour_usuario"`
	WintourSenhaEncrypted string `gorm:"column:wintour_senha_encrypted;type:text" json:"-"`
	WintourIDE            string `gorm:"column:wintour_ide;size:50" json:"wintour_ide"`
	WintourPINEncrypted   string `gorm:"column:wintour_pin_encrypted;type:text" json:"-"`

	Ativo     bool           `gorm:"default:true" json:"ativo"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

// TableName especifica o nome da tabela
func (Cliente) TableName() string {
return "clientes"
}

// BeforeCreate hook GORM - validações antes de criar
func (c *Cliente) BeforeCreate(tx *gorm.DB) error {
// Validar email
if c.Email == "" {
return gorm.ErrInvalidData
}

// Validar senha hash
if c.SenhaHash == "" {
return gorm.ErrInvalidData
}

return nil
}

// BeforeUpdate hook GORM - atualizar timestamp
func (c *Cliente) BeforeUpdate(tx *gorm.DB) error {
c.UpdatedAt = time.Now()
return nil
}

// CompararSenha verifica se senha corresponde ao hash
func (c *Cliente) CompararSenha(senha string) error {
return bcrypt.CompareHashAndPassword([]byte(c.SenhaHash), []byte(senha))
}
