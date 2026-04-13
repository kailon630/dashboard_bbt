package handlers

import (
	"dashboard-api/internal/services"
	"strconv"

	"github.com/gin-gonic/gin"
)

// SummaryHandler gerencia o endpoint GET /api/summary
type SummaryHandler struct {
	summaryService *services.SummaryService
}

// NewSummaryHandler cria novo handler
func NewSummaryHandler(summaryService *services.SummaryService) *SummaryHandler {
	return &SummaryHandler{summaryService: summaryService}
}

// GetResumo GET /api/summary?meses=12
// Retorna KPIs e evolução mensal de todas as categorias lidos do PostgreSQL.
// Nunca acessa o WebService Wintour.
func (h *SummaryHandler) GetResumo(c *gin.Context) {
	clienteID := c.GetUint("cliente_id")

	meses, err := strconv.Atoi(c.DefaultQuery("meses", "12"))
	if err != nil || meses <= 0 || meses > 60 {
		meses = 12
	}

	resumo, err := h.summaryService.GetResumo(clienteID, meses)
	if err != nil {
		RespondError(c, err)
		return
	}

	RespondData(c, 200, resumo)
}
