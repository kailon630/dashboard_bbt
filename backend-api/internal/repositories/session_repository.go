package repositories

import (
"dashboard-api/internal/models"
"errors"
"time"

"gorm.io/gorm"
)

// SessionRepository gerencia operações de sessões no banco
type SessionRepository struct {
db *gorm.DB
}

// NewSessionRepository cria nova instância do repository
func NewSessionRepository(db *gorm.DB) *SessionRepository {
return &SessionRepository{db: db}
}

// Create cria nova sessão
func (r *SessionRepository) Create(session *models.Session) error {
result := r.db.Create(session)
return result.Error
}

// FindByTokenHash busca sessão por hash do token
func (r *SessionRepository) FindByTokenHash(tokenHash string) (*models.Session, error) {
var session models.Session

result := r.db.Where("token_hash = ? AND expires_at > ?", tokenHash, time.Now()).First(&session)

if result.Error != nil {
if errors.Is(result.Error, gorm.ErrRecordNotFound) {
return nil, errors.New("sessão não encontrada ou expirada")
}
return nil, result.Error
}

return &session, nil
}

// FindByClienteID busca todas as sessões ativas de um cliente
func (r *SessionRepository) FindByClienteID(clienteID uint) ([]models.Session, error) {
var sessions []models.Session

result := r.db.Where("cliente_id = ? AND expires_at > ?", clienteID, time.Now()).Find(&sessions)

if result.Error != nil {
return nil, result.Error
}

return sessions, nil
}

// DeleteExpired remove todas as sessões expiradas
func (r *SessionRepository) DeleteExpired() error {
result := r.db.Where("expires_at < ?", time.Now()).Delete(&models.Session{})
return result.Error
}

// DeleteByClienteID remove todas as sessões de um cliente
func (r *SessionRepository) DeleteByClienteID(clienteID uint) error {
result := r.db.Where("cliente_id = ?", clienteID).Delete(&models.Session{})
return result.Error
}

// DeleteByTokenHash remove sessão específica (logout)
func (r *SessionRepository) DeleteByTokenHash(tokenHash string) error {
result := r.db.Where("token_hash = ?", tokenHash).Delete(&models.Session{})
return result.Error
}

// CountActiveByClienteID conta sessões ativas de um cliente
func (r *SessionRepository) CountActiveByClienteID(clienteID uint) (int64, error) {
var count int64

result := r.db.Model(&models.Session{}).
Where("cliente_id = ? AND expires_at > ?", clienteID, time.Now()).
Count(&count)

if result.Error != nil {
return 0, result.Error
}

return count, nil
}
