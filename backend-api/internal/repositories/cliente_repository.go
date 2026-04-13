package repositories

import (
"dashboard-api/internal/models"
"errors"

"gorm.io/gorm"
)

// ClienteRepository gerencia operações de clientes no banco
type ClienteRepository struct {
db *gorm.DB
}

// NewClienteRepository cria nova instância do repository
func NewClienteRepository(db *gorm.DB) *ClienteRepository {
return &ClienteRepository{db: db}
}

// FindByID busca cliente por ID
func (r *ClienteRepository) FindByID(id uint) (*models.Cliente, error) {
var cliente models.Cliente

result := r.db.Where("id = ? AND ativo = ?", id, true).First(&cliente)

if result.Error != nil {
if errors.Is(result.Error, gorm.ErrRecordNotFound) {
return nil, errors.New("cliente não encontrado")
}
return nil, result.Error
}

return &cliente, nil
}

// FindByEmail busca cliente por email
func (r *ClienteRepository) FindByEmail(email string) (*models.Cliente, error) {
var cliente models.Cliente

result := r.db.Where("email = ? AND ativo = ?", email, true).First(&cliente)

if result.Error != nil {
if errors.Is(result.Error, gorm.ErrRecordNotFound) {
return nil, errors.New("cliente não encontrado")
}
return nil, result.Error
}

return &cliente, nil
}

// Create cria novo cliente
func (r *ClienteRepository) Create(cliente *models.Cliente) error {
result := r.db.Create(cliente)
return result.Error
}

// Update atualiza cliente existente
func (r *ClienteRepository) Update(cliente *models.Cliente) error {
result := r.db.Save(cliente)
return result.Error
}

// Delete faz soft delete do cliente (marca deleted_at)
func (r *ClienteRepository) Delete(id uint) error {
result := r.db.Delete(&models.Cliente{}, id)
return result.Error
}

// FindAllAtivos retorna todos os clientes ativos
func (r *ClienteRepository) FindAllAtivos() ([]models.Cliente, error) {
var clientes []models.Cliente

result := r.db.Where("ativo = ?", true).Find(&clientes)

if result.Error != nil {
return nil, result.Error
}

return clientes, nil
}

// EmailExists verifica se email já está cadastrado
func (r *ClienteRepository) EmailExists(email string) (bool, error) {
var count int64

result := r.db.Model(&models.Cliente{}).Where("email = ?", email).Count(&count)

if result.Error != nil {
return false, result.Error
}

return count > 0, nil
}

// Desativar desativa um cliente (soft delete alternativo)
func (r *ClienteRepository) Desativar(id uint) error {
result := r.db.Model(&models.Cliente{}).Where("id = ?", id).Update("ativo", false)
return result.Error
}

// Ativar ativa um cliente desativado
func (r *ClienteRepository) Ativar(id uint) error {
result := r.db.Model(&models.Cliente{}).Where("id = ?", id).Update("ativo", true)
return result.Error
}
