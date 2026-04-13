package handlers

import (
"dashboard-api/internal/errors"
"dashboard-api/internal/services"
"net/http"
"strconv"

"github.com/gin-gonic/gin"
)

// CacheHandler gerencia endpoints de cache
type CacheHandler struct {
cacheService *services.CacheService
}

// NewCacheHandler cria novo handler
func NewCacheHandler(cacheService *services.CacheService) *CacheHandler {
return &CacheHandler{cacheService: cacheService}
}

// InvalidarCacheCliente POST /api/admin/cache/clientes/:id/invalidar
func (h *CacheHandler) InvalidarCacheCliente(c *gin.Context) {
clienteID, _ := strconv.Atoi(c.Param("id"))

if err := h.cacheService.InvalidarCacheCliente(uint(clienteID)); err != nil {
RespondError(c, errors.NewInternalServer("Erro ao invalidar cache", err))
return
}

RespondSuccess(c, http.StatusOK, "Cache do cliente invalidado com sucesso", nil)
}

// InvalidarCacheClienteCategoria POST /api/admin/cache/clientes/:id/:categoria/invalidar
func (h *CacheHandler) InvalidarCacheClienteCategoria(c *gin.Context) {
clienteID, _ := strconv.Atoi(c.Param("id"))
categoria := c.Param("categoria")

if err := h.cacheService.InvalidarCacheClienteCategoria(uint(clienteID), categoria); err != nil {
RespondError(c, errors.NewInternalServer("Erro ao invalidar cache", err))
return
}

c.JSON(http.StatusOK, gin.H{
"message":   "Cache da categoria invalidado com sucesso",
"categoria": categoria,
})
}

// ListarChaves GET /api/admin/cache/keys
func (h *CacheHandler) ListarChaves(c *gin.Context) {
pattern := c.DefaultQuery("pattern", "*")
limit, _ := strconv.Atoi(c.DefaultQuery("limit", "100"))

keys, err := h.cacheService.ListKeys(pattern, limit)
if err != nil {
RespondError(c, errors.NewInternalServer("Erro ao listar chaves", err))
return
}

c.JSON(http.StatusOK, gin.H{
"total": len(keys),
"keys":  keys,
})
}

// GetCacheInfo GET /api/admin/cache/info/:key
func (h *CacheHandler) GetCacheInfo(c *gin.Context) {
key := c.Param("key")

exists, err := h.cacheService.Exists(key)
if err != nil {
RespondError(c, errors.NewInternalServer("Erro ao verificar chave", err))
return
}

if !exists {
RespondError(c, errors.NewNotFound("Chave não encontrada"))
return
}

ttl, err := h.cacheService.GetTTL(key)
if err != nil {
RespondError(c, errors.NewInternalServer("Erro ao obter TTL", err))
return
}

c.JSON(http.StatusOK, gin.H{
"key":         key,
"exists":      true,
"ttl":         ttl.String(),
"ttl_seconds": int(ttl.Seconds()),
})
}

// GetStats GET /api/admin/cache/stats
func (h *CacheHandler) GetStats(c *gin.Context) {
stats, err := h.cacheService.GetCacheStats()
if err != nil {
RespondError(c, errors.NewInternalServer("Erro ao obter estatísticas", err))
return
}

c.JSON(http.StatusOK, stats)
}
