package repositories

import (
"dashboard-api/internal/models"
"errors"

"gorm.io/gorm"
)

// GrupoRepository gerencia operações de grupos
type GrupoRepository struct {
db *gorm.DB
}

// NewGrupoRepository cria nova instância
func NewGrupoRepository(db *gorm.DB) *GrupoRepository {
return &GrupoRepository{db: db}
}

// FindByID busca grupo por ID
func (r *GrupoRepository) FindByID(id uint) (*models.GrupoCliente, error) {
var grupo models.GrupoCliente

result := r.db.Where("id = ? AND ativo = ?", id, true).First(&grupo)

if result.Error != nil {
if errors.Is(result.Error, gorm.ErrRecordNotFound) {
return nil, errors.New("grupo não encontrado")
}
return nil, result.Error
}

return &grupo, nil
}

// FindByTagWintour busca grupo por tag do Wintour
func (r *GrupoRepository) FindByTagWintour(tag string) (*models.GrupoCliente, error) {
var grupo models.GrupoCliente

result := r.db.Where("tag_wintour = ? AND ativo = ?", tag, true).First(&grupo)

if result.Error != nil {
if errors.Is(result.Error, gorm.ErrRecordNotFound) {
return nil, errors.New("grupo não encontrado")
}
return nil, result.Error
}

return &grupo, nil
}

// FindAll retorna todos os grupos ativos
func (r *GrupoRepository) FindAll() ([]models.GrupoCliente, error) {
var grupos []models.GrupoCliente

result := r.db.Where("ativo = ?", true).Find(&grupos)

if result.Error != nil {
return nil, result.Error
}

return grupos, nil
}

// FindByClienteID retorna grupos de um cliente
func (r *GrupoRepository) FindByClienteID(clienteID uint) ([]models.GrupoCliente, error) {
var grupos []models.GrupoCliente

result := r.db.
Joins("JOIN cliente_grupos ON cliente_grupos.grupo_id = grupos_clientes.id").
Where("cliente_grupos.cliente_id = ? AND grupos_clientes.ativo = ?", clienteID, true).
Find(&grupos)

if result.Error != nil {
return nil, result.Error
}

return grupos, nil
}

// GetTagsWintourByClienteID retorna apenas as tags do Wintour de um cliente
func (r *GrupoRepository) GetTagsWintourByClienteID(clienteID uint) ([]string, error) {
grupos, err := r.FindByClienteID(clienteID)
if err != nil {
return nil, err
}

tags := make([]string, len(grupos))
for i, grupo := range grupos {
tags[i] = grupo.TagWintour
}

return tags, nil
}

// Create cria novo grupo
func (r *GrupoRepository) Create(grupo *models.GrupoCliente) error {
result := r.db.Create(grupo)
return result.Error
}

// Update atualiza grupo
func (r *GrupoRepository) Update(grupo *models.GrupoCliente) error {
result := r.db.Save(grupo)
return result.Error
}

// Delete faz soft delete (marca como inativo)
func (r *GrupoRepository) Delete(id uint) error {
result := r.db.Model(&models.GrupoCliente{}).Where("id = ?", id).Update("ativo", false)
return result.Error
}

// AssociarCliente associa cliente a um grupo
func (r *GrupoRepository) AssociarCliente(clienteID, grupoID uint) error {
clienteGrupo := &models.ClienteGrupo{
ClienteID: clienteID,
GrupoID:   grupoID,
}

result := r.db.Create(clienteGrupo)
return result.Error
}

// DesassociarCliente remove associação cliente-grupo
func (r *GrupoRepository) DesassociarCliente(clienteID, grupoID uint) error {
result := r.db.
Where("cliente_id = ? AND grupo_id = ?", clienteID, grupoID).
Delete(&models.ClienteGrupo{})

return result.Error
}

// TagWintourExists verifica se tag já existe
func (r *GrupoRepository) TagWintourExists(tag string) (bool, error) {
var count int64

result := r.db.Model(&models.GrupoCliente{}).Where("tag_wintour = ?", tag).Count(&count)

if result.Error != nil {
return false, result.Error
}

return count > 0, nil
}
