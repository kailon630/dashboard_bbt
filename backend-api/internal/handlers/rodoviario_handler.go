package handlers

import (
	"dashboard-api/internal/models"
	"dashboard-api/internal/services"
	"dashboard-api/pkg/wintour"
	"time"

	"github.com/gin-gonic/gin"
)

// RodoviarioHandler gerencia endpoints HTTP de rodoviário
type RodoviarioHandler struct {
	rodoviarioService *services.RodoviarioService
}

// NewRodoviarioHandler cria novo handler
func NewRodoviarioHandler(rodoviarioService *services.RodoviarioService) *RodoviarioHandler {
	return &RodoviarioHandler{rodoviarioService: rodoviarioService}
}

// GetDashboard GET /api/rodoviario
//
// Query params:
//   - data_inicio + data_fim: DD/MM/YYYY — retorna período agregado
//   - data: DD/MM/YYYY — retorna dia específico
//   - (nenhum) — retorna ontem
//   - tipo: DT_INPUT (padrão) ou DATA_LCT
func (h *RodoviarioHandler) GetDashboard(c *gin.Context) {
	clienteID := c.GetUint("cliente_id")
	tipoParam := c.DefaultQuery("tipo", "DT_INPUT")

	dataInicio := c.Query("data_inicio")
	dataFim := c.Query("data_fim")

	// Caso 1: período
	if dataInicio != "" && dataFim != "" {
		params := &models.ParametrosPeriodo{
			DataInicio: dataInicio,
			DataFim:    dataFim,
			TipoData:   tipoParam,
		}
		dados, err := h.rodoviarioService.GetDashboardPeriodo(clienteID, params)
		if err != nil {
			if isWintourCredentialsError(err) {
				RespondSuccess(c, 200, "Nenhum dado disponível. Configure as credenciais Wintour para sincronizar dados.", emptyDashboard("rodoviario"))
				return
			}
			RespondError(c, err)
			return
		}
		RespondData(c, 200, dados)
		return
	}

	// Caso 2: dia específico ou ontem (padrão)
	dataParam := c.DefaultQuery("data", time.Now().AddDate(0, 0, -1).Format("02/01/2006"))
	params := &wintour.ParametrosExportacao{
		TipoData: tipoParam,
		Dia:      dataParam,
	}
	dados, err := h.rodoviarioService.GetDashboard(clienteID, params)
	if err != nil {
		if isWintourCredentialsError(err) {
			RespondSuccess(c, 200, "Nenhum dado disponível. Configure as credenciais Wintour para sincronizar dados.", emptyDashboard("rodoviario"))
			return
		}
		RespondError(c, err)
		return
	}
	RespondData(c, 200, dados)
}
