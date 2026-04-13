package models

import (
	"encoding/json"
	"time"
)

// =============================================================================
// ARQUIVO NOVO - ADICIONAR AO LADO DO dashboard.go
// =============================================================================

// DadosDiarios representa dados agregados de um dia específico
// Usado para persistir dados de dias finalizados no PostgreSQL
type DadosDiarios struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	ClienteID uint      `json:"cliente_id" gorm:"not null;uniqueIndex:idx_cliente_categoria_data"`
	Categoria string    `json:"categoria" gorm:"size:20;not null;uniqueIndex:idx_cliente_categoria_data"` // hotel, aereo, carro, rodoviario
	Data      time.Time `json:"data" gorm:"type:date;not null;uniqueIndex:idx_cliente_categoria_data"`

	// KPIs agregados (para consultas rápidas sem deserializar JSON)
	CustoTotal    float64 `json:"custo_total" gorm:"type:decimal(15,2);default:0"`
	CustoMedio    float64 `json:"custo_medio" gorm:"type:decimal(15,2);default:0"`
	Transacoes    int     `json:"transacoes" gorm:"default:0"`
	Passageiros   int     `json:"passageiros" gorm:"default:0"`
	TotalTaxas    float64 `json:"total_taxas" gorm:"type:decimal(15,2);default:0"`
	TarifaMedia   float64 `json:"tarifa_media" gorm:"type:decimal(15,2);default:0"`
	Economia      float64 `json:"economia" gorm:"type:decimal(15,2);default:0"`
	EconomiaMedia float64 `json:"economia_media" gorm:"type:decimal(15,2);default:0"`
	TotalDiarias  int     `json:"total_diarias" gorm:"default:0"` // específico para carro

	// Dados completos em JSON (DashboardData serializado)
	DadosJSON json.RawMessage `json:"dados_json" gorm:"type:jsonb;not null"`

	// Controle
	CriadoEm     time.Time `json:"criado_em" gorm:"autoCreateTime"`
	AtualizadoEm time.Time `json:"atualizado_em" gorm:"autoUpdateTime"`
}

func (DadosDiarios) TableName() string {
	return "dados_diarios"
}

// ParametrosPeriodo para filtros de data no handler
type ParametrosPeriodo struct {
	DataInicio string `json:"data_inicio" form:"data_inicio"` // formato: DD/MM/YYYY
	DataFim    string `json:"data_fim" form:"data_fim"`       // formato: DD/MM/YYYY
	TipoData   string `json:"tipo" form:"tipo"`               // DATA_LCT ou DATA_EMI
}

// =============================================================================
// FUNÇÕES AUXILIARES DE DATA
// =============================================================================

// IsDiaFinalizado verifica se uma data já passou (dia anterior ou mais antigo)
func IsDiaFinalizado(data time.Time) bool {
	hoje := time.Now().Truncate(24 * time.Hour)
	dataCheck := data.Truncate(24 * time.Hour)
	return dataCheck.Before(hoje)
}

// ParseDataBR converte string DD/MM/YYYY para time.Time
func ParseDataBR(dataStr string) (time.Time, error) {
	return time.Parse("02/01/2006", dataStr)
}

// FormatDataBR converte time.Time para string DD/MM/YYYY
func FormatDataBR(data time.Time) string {
	return data.Format("02/01/2006")
}

// FormatDataISO converte time.Time para string YYYY-MM-DD
func FormatDataISO(data time.Time) string {
	return data.Format("2006-01-02")
}

// GetDiasNoPeriodo retorna lista de datas entre inicio e fim (inclusive)
func GetDiasNoPeriodo(inicio, fim time.Time) []time.Time {
	var dias []time.Time

	// Normalizar para início do dia
	inicio = inicio.Truncate(24 * time.Hour)
	fim = fim.Truncate(24 * time.Hour)

	for d := inicio; !d.After(fim); d = d.AddDate(0, 0, 1) {
		dias = append(dias, d)
	}

	return dias
}

// SepararDiasPorStatus separa dias em finalizados (PostgreSQL) e atuais (Redis/Wintour)
func SepararDiasPorStatus(dias []time.Time) (finalizados, atuais []time.Time) {
	for _, d := range dias {
		if IsDiaFinalizado(d) {
			finalizados = append(finalizados, d)
		} else {
			atuais = append(atuais, d)
		}
	}
	return
}
