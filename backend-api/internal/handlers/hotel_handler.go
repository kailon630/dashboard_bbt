package handlers

import (
	"dashboard-api/internal/models"
	"dashboard-api/internal/services"
	"dashboard-api/pkg/wintour"
	"time"

	"github.com/gin-gonic/gin"
)

// HotelHandler gerencia endpoints HTTP de hotel
type HotelHandler struct {
	hotelService *services.HotelService
}

// NewHotelHandler cria novo handler
func NewHotelHandler(hotelService *services.HotelService) *HotelHandler {
	return &HotelHandler{
		hotelService: hotelService,
	}
}

// GetDashboard GET /api/hotel
//
// Query params:
//   - data: DD/MM/YYYY (opcional, default: hoje) - busca dados de uma data específica
//   - data_inicio: DD/MM/YYYY (opcional) - início do período
//   - data_fim: DD/MM/YYYY (opcional) - fim do período
//   - tipo: DT_INPUT ou DATA_LCT (opcional, default: DT_INPUT)
//
// Comportamento:
//   - Se data_inicio E data_fim presentes: retorna dados agregados do período
//   - Se apenas data presente: retorna dados daquela data específica
//   - Se nenhum parâmetro: retorna dados de hoje
//
// Exemplos:
//   GET /api/hotel                                                    → Hoje
//   GET /api/hotel?data=16/01/2026                                   → Data específica
//   GET /api/hotel?data_inicio=01/01/2026&data_fim=15/01/2026       → Período
func (h *HotelHandler) GetDashboard(c *gin.Context) {
    clienteID := c.GetUint("cliente_id")

    dataInicio := c.Query("data_inicio")
    dataFim := c.Query("data_fim")
    dataParam := c.Query("data")
    tipoParam := c.DefaultQuery("tipo", "DT_INPUT")

	// Caso 1: Período (data_inicio E data_fim presentes)
	if dataInicio != "" && dataFim != "" {
		params := &models.ParametrosPeriodo{
			DataInicio: dataInicio,
			DataFim:    dataFim,
			TipoData:   tipoParam,
		}

		dados, err := h.hotelService.GetDashboardPeriodo(clienteID, params)
		if err != nil {
			if isWintourCredentialsError(err) {
				RespondSuccess(c, 200, "Nenhum dado disponível. Configure as credenciais Wintour para sincronizar dados.", emptyDashboard("hotel"))
				return
			}
			RespondError(c, err)
			return
		}

		RespondData(c, 200, dados)
		return
	}

	// Caso 2: Data específica ou hoje
	if dataParam == "" {
		dataParam = time.Now().AddDate(0, 0, -1).Format("02/01/2006")
	}

	params := &wintour.ParametrosExportacao{
		TipoData: tipoParam,
		Dia:      dataParam,
	}

	dados, err := h.hotelService.GetDashboard(clienteID, params)
	if err != nil {
		if isWintourCredentialsError(err) {
			RespondSuccess(c, 200, "Nenhum dado disponível. Configure as credenciais Wintour para sincronizar dados.", emptyDashboard("hotel"))
			return
		}
		RespondError(c, err)
		return
	}

	RespondData(c, 200, dados)
}
