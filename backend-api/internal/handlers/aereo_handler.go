package handlers

import (
	"dashboard-api/internal/models"
	"dashboard-api/internal/services"
	"dashboard-api/pkg/wintour"
	"time"

	"github.com/gin-gonic/gin"
)

// AereoHandler gerencia endpoints HTTP de aéreo
type AereoHandler struct {
	aereoService *services.AereoService
}

// NewAereoHandler cria novo handler
func NewAereoHandler(aereoService *services.AereoService) *AereoHandler {
	return &AereoHandler{aereoService: aereoService}
}

// GetDashboard GET /api/aereo
//
// Query params:
//   - data_inicio + data_fim: DD/MM/YYYY — retorna período agregado (mês completo, etc.)
//   - data: DD/MM/YYYY — retorna dia específico
//   - (nenhum) — retorna ontem (dia finalizado, dados completos)
//   - tipo: DT_INPUT (padrão) ou DATA_LCT
func (h *AereoHandler) GetDashboard(c *gin.Context) {
	clienteID := c.GetUint("cliente_id")
	tipoParam := c.DefaultQuery("tipo", "DT_INPUT")

	dataInicio := c.Query("data_inicio")
	dataFim := c.Query("data_fim")

	// Caso 1: período (mês completo ou range customizado)
	if dataInicio != "" && dataFim != "" {
		params := &models.ParametrosPeriodo{
			DataInicio: dataInicio,
			DataFim:    dataFim,
			TipoData:   tipoParam,
		}
		dados, err := h.aereoService.GetDashboardPeriodo(clienteID, params)
		if err != nil {
			// Se erro for falta de credenciais Wintour, retorna 200 com dados vazios
			if isWintourCredentialsError(err) {
				RespondSuccess(c, 200, "Nenhum dado disponível. Configure as credenciais Wintour para sincronizar dados.", emptyDashboard("aereo"))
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
	dados, err := h.aereoService.GetDashboard(clienteID, params)
	if err != nil {
		// Se erro for falta de credenciais Wintour, retorna 200 com dados vazios
		if isWintourCredentialsError(err) {
			RespondSuccess(c, 200, "Nenhum dado disponível. Configure as credenciais Wintour para sincronizar dados.", emptyDashboard("aereo"))
			return
		}
		RespondError(c, err)
		return
	}
	RespondData(c, 200, dados)
}
