package models

import (
"time"
"gorm.io/gorm"
)

// GrupoCliente representa um grupo de empresas (tag Wintour)
type GrupoCliente struct {
ID         uint      `gorm:"primaryKey" json:"id"`
Nome       string    `gorm:"size:255;not null" json:"nome"`
TagWintour string    `gorm:"size:100;not null;uniqueIndex" json:"tag_wintour"`
Descricao  string    `gorm:"type:text" json:"descricao"`
Ativo      bool      `gorm:"default:true" json:"ativo"`
CreatedAt  time.Time `json:"created_at"`
UpdatedAt  time.Time `json:"updated_at"`
}

// TableName especifica o nome da tabela
func (GrupoCliente) TableName() string {
return "grupos_clientes"
}

// BeforeUpdate hook GORM
func (g *GrupoCliente) BeforeUpdate(tx *gorm.DB) error {
g.UpdatedAt = time.Now()
return nil
}
