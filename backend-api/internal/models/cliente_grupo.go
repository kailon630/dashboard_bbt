package models

import "time"

// ClienteGrupo representa o relacionamento Many-to-Many
type ClienteGrupo struct {
ID        uint      `gorm:"primaryKey" json:"id"`
ClienteID uint      `gorm:"not null;index" json:"cliente_id"`
GrupoID   uint      `gorm:"not null;index" json:"grupo_id"`
CreatedAt time.Time `json:"created_at"`

// Relacionamentos
Cliente Cliente      `gorm:"foreignKey:ClienteID" json:"cliente,omitempty"`
Grupo   GrupoCliente `gorm:"foreignKey:GrupoID" json:"grupo,omitempty"`
}

// TableName especifica o nome da tabela
func (ClienteGrupo) TableName() string {
return "cliente_grupos"
}
