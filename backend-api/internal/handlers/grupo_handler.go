package handlers

import (
"dashboard-api/internal/errors"
"dashboard-api/internal/models"
"dashboard-api/internal/repositories"
"net/http"
"strconv"

"github.com/gin-gonic/gin"
)

// GrupoHandler gerencia endpoints de grupos
type GrupoHandler struct {
grupoRepo *repositories.GrupoRepository
}

// NewGrupoHandler cria novo handler
func NewGrupoHandler(grupoRepo *repositories.GrupoRepository) *GrupoHandler {
return &GrupoHandler{grupoRepo: grupoRepo}
}

// CreateGrupoRequest estrutura de request
type CreateGrupoRequest struct {
Nome       string `json:"nome" binding:"required"`
TagWintour string `json:"tag_wintour" binding:"required"`
Descricao  string `json:"descricao"`
}

// CreateGrupo POST /api/admin/grupos
func (h *GrupoHandler) CreateGrupo(c *gin.Context) {
var req CreateGrupoRequest

if err := c.ShouldBindJSON(&req); err != nil {
RespondError(c, errors.NewBadRequest("Dados inválidos", err))
return
}

// Verificar se tag já existe
exists, err := h.grupoRepo.TagWintourExists(req.TagWintour)
if err != nil {
RespondError(c, errors.NewInternalServer("Erro ao verificar tag", err))
return
}

if exists {
RespondError(c, errors.NewBadRequest("Tag Wintour já cadastrada", nil))
return
}

grupo := &models.GrupoCliente{
Nome:       req.Nome,
TagWintour: req.TagWintour,
Descricao:  req.Descricao,
Ativo:      true,
}

if err := h.grupoRepo.Create(grupo); err != nil {
RespondError(c, errors.NewInternalServer("Erro ao criar grupo", err))
return
}

RespondData(c, http.StatusCreated, grupo)
}

// ListGrupos GET /api/admin/grupos
func (h *GrupoHandler) ListGrupos(c *gin.Context) {
grupos, err := h.grupoRepo.FindAll()
if err != nil {
RespondError(c, errors.NewInternalServer("Erro ao listar grupos", err))
return
}

c.JSON(http.StatusOK, gin.H{
"total":  len(grupos),
"grupos": grupos,
})
}

// GetGrupo GET /api/admin/grupos/:id
func (h *GrupoHandler) GetGrupo(c *gin.Context) {
id, _ := strconv.Atoi(c.Param("id"))

grupo, err := h.grupoRepo.FindByID(uint(id))
if err != nil {
RespondError(c, errors.NewNotFound("Grupo não encontrado"))
return
}

RespondData(c, http.StatusOK, grupo)
}

// AssociarClienteRequest estrutura de request
type AssociarClienteRequest struct {
GrupoID uint `json:"grupo_id" binding:"required"`
}

// AssociarCliente POST /api/admin/clientes/:id/grupos
func (h *GrupoHandler) AssociarCliente(c *gin.Context) {
clienteID, _ := strconv.Atoi(c.Param("id"))

var req AssociarClienteRequest
if err := c.ShouldBindJSON(&req); err != nil {
RespondError(c, errors.NewBadRequest("grupo_id é obrigatório", err))
return
}

if err := h.grupoRepo.AssociarCliente(uint(clienteID), req.GrupoID); err != nil {
RespondError(c, errors.NewInternalServer("Erro ao associar cliente", err))
return
}

RespondSuccess(c, http.StatusCreated, "Cliente associado ao grupo com sucesso", nil)
}

// DesassociarCliente DELETE /api/admin/clientes/:id/grupos/:grupoId
func (h *GrupoHandler) DesassociarCliente(c *gin.Context) {
clienteID, _ := strconv.Atoi(c.Param("id"))
grupoID, _ := strconv.Atoi(c.Param("grupoId"))

if err := h.grupoRepo.DesassociarCliente(uint(clienteID), uint(grupoID)); err != nil {
RespondError(c, errors.NewInternalServer("Erro ao desassociar cliente", err))
return
}

RespondSuccess(c, http.StatusOK, "Associação removida com sucesso", nil)
}

// ListGruposCliente GET /api/admin/clientes/:id/grupos
func (h *GrupoHandler) ListGruposCliente(c *gin.Context) {
clienteID, _ := strconv.Atoi(c.Param("id"))

grupos, err := h.grupoRepo.FindByClienteID(uint(clienteID))
if err != nil {
RespondError(c, errors.NewInternalServer("Erro ao listar grupos", err))
return
}

c.JSON(http.StatusOK, gin.H{
"total":  len(grupos),
"grupos": grupos,
})
}
