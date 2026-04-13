package repositories

import (
	"dashboard-api/internal/models"
	"encoding/json"
	"fmt"
	"sort"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// DadosRepository gerencia persistência de dados históricos no PostgreSQL
type DadosRepository struct {
	db *gorm.DB
}

// NewDadosRepository cria novo repository
func NewDadosRepository(db *gorm.DB) *DadosRepository {
	return &DadosRepository{db: db}
}

// =============================================================================
// CRUD BÁSICO
// =============================================================================

// Save salva ou atualiza dados diários (upsert)
func (r *DadosRepository) Save(dados *models.DadosDiarios) error {
	return r.db.Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "cliente_id"}, {Name: "categoria"}, {Name: "data"}},
		DoUpdates: clause.AssignmentColumns([]string{
			"custo_total", "custo_medio", "transacoes", "passageiros",
			"total_taxas", "tarifa_media", "economia", "economia_media",
			"total_diarias", "dados_json", "atualizado_em",
		}),
	}).Create(dados).Error
}

// SaveFromDashboard converte DashboardData para DadosDiarios e salva
func (r *DadosRepository) SaveFromDashboard(clienteID uint, categoria string, data time.Time, dashboard *models.DashboardData) error {
	// Serializar DashboardData para JSON
	dadosJSON, err := json.Marshal(dashboard)
	if err != nil {
		return err
	}

	dados := &models.DadosDiarios{
		ClienteID:     clienteID,
		Categoria:     categoria,
		Data:          data.Truncate(24 * time.Hour),
		CustoTotal:    dashboard.KPIs.CustoTotal,
		CustoMedio:    dashboard.KPIs.CustoMedio,
		Transacoes:    dashboard.KPIs.Transacoes,
		Passageiros:   dashboard.KPIs.Passageiros,
		TotalTaxas:    dashboard.KPIs.TotalTaxas,
		TarifaMedia:   dashboard.KPIs.TarifaMedia,
		Economia:      dashboard.KPIs.Economia,
		EconomiaMedia: dashboard.KPIs.EconomiaMedia,
		TotalDiarias:  dashboard.KPIs.TotalDiarias,
		DadosJSON:     dadosJSON,
	}

	return r.Save(dados)
}

// =============================================================================
// CONSULTAS
// =============================================================================

// FindByClienteCategoriaDia busca dados de um dia específico
func (r *DadosRepository) FindByClienteCategoriaDia(clienteID uint, categoria string, data time.Time) (*models.DadosDiarios, error) {
	var dados models.DadosDiarios
	err := r.db.Where(
		"cliente_id = ? AND categoria = ? AND data = ?",
		clienteID, categoria, data.Truncate(24*time.Hour),
	).First(&dados).Error

	if err != nil {
		return nil, err
	}
	return &dados, nil
}

// FindByClienteCategoriaPeriodo busca dados de um período
func (r *DadosRepository) FindByClienteCategoriaPeriodo(clienteID uint, categoria string, inicio, fim time.Time) ([]models.DadosDiarios, error) {
	var dados []models.DadosDiarios
	err := r.db.Where(
		"cliente_id = ? AND categoria = ? AND data >= ? AND data <= ?",
		clienteID, categoria, inicio.Truncate(24*time.Hour), fim.Truncate(24*time.Hour),
	).Order("data ASC").Find(&dados).Error

	return dados, err
}

// ExistsByClienteCategoriaDia verifica se dados existem para um dia
func (r *DadosRepository) ExistsByClienteCategoriaDia(clienteID uint, categoria string, data time.Time) bool {
	var count int64
	r.db.Model(&models.DadosDiarios{}).Where(
		"cliente_id = ? AND categoria = ? AND data = ?",
		clienteID, categoria, data.Truncate(24*time.Hour),
	).Count(&count)
	return count > 0
}

// GetDiasComDados retorna lista de datas que já têm dados salvos no período
func (r *DadosRepository) GetDiasComDados(clienteID uint, categoria string, dias []time.Time) (map[string]bool, error) {
	if len(dias) == 0 {
		return make(map[string]bool), nil
	}

	// Normalizar datas
	datas := make([]time.Time, len(dias))
	for i, d := range dias {
		datas[i] = d.Truncate(24 * time.Hour)
	}

	var results []struct {
		Data time.Time
	}

	err := r.db.Model(&models.DadosDiarios{}).
		Select("data").
		Where("cliente_id = ? AND categoria = ? AND data IN ?", clienteID, categoria, datas).
		Find(&results).Error

	if err != nil {
		return nil, err
	}

	// Mapear datas encontradas
	diasComDados := make(map[string]bool)
	for _, r := range results {
		diasComDados[models.FormatDataBR(r.Data)] = true
	}

	return diasComDados, nil
}

// =============================================================================
// CONVERSÃO
// =============================================================================

// GetDashboardFromDados converte DadosDiarios para DashboardData
func (r *DadosRepository) GetDashboardFromDados(dados *models.DadosDiarios) (*models.DashboardData, error) {
	var dashboard models.DashboardData
	if err := json.Unmarshal(dados.DadosJSON, &dashboard); err != nil {
		return nil, err
	}
	return &dashboard, nil
}

// =============================================================================
// AGREGAÇÃO
// =============================================================================

// GetKPIsAgregados retorna KPIs somados de um período
func (r *DadosRepository) GetKPIsAgregados(clienteID uint, categoria string, inicio, fim time.Time) (*models.KPIs, error) {
	var result struct {
		CustoTotal   float64
		Transacoes   int
		Passageiros  int
		TotalTaxas   float64
		Economia     float64
		TotalDiarias int
	}

	err := r.db.Model(&models.DadosDiarios{}).
		Select(`
			COALESCE(SUM(custo_total), 0) as custo_total,
			COALESCE(SUM(transacoes), 0) as transacoes,
			COALESCE(SUM(passageiros), 0) as passageiros,
			COALESCE(SUM(total_taxas), 0) as total_taxas,
			COALESCE(SUM(economia), 0) as economia,
			COALESCE(SUM(total_diarias), 0) as total_diarias
		`).
		Where("cliente_id = ? AND categoria = ? AND data >= ? AND data <= ?",
			clienteID, categoria, inicio.Truncate(24*time.Hour), fim.Truncate(24*time.Hour)).
		Scan(&result).Error

	if err != nil {
		return nil, err
	}

	// Calcular médias
	kpis := &models.KPIs{
		CustoTotal:   result.CustoTotal,
		Transacoes:   result.Transacoes,
		Passageiros:  result.Passageiros,
		TotalTaxas:   result.TotalTaxas,
		Economia:     result.Economia,
		TotalDiarias: result.TotalDiarias,
	}

	if result.Transacoes > 0 {
		kpis.CustoMedio = result.CustoTotal / float64(result.Transacoes)
		kpis.TarifaMedia = (result.CustoTotal - result.TotalTaxas) / float64(result.Transacoes)
		kpis.EconomiaMedia = result.Economia / float64(result.Transacoes)
	}

	if result.TotalDiarias > 0 {
		kpis.DiariaMeida = result.CustoTotal / float64(result.TotalDiarias)
	}

	return kpis, nil
}

// =============================================================================
// LIMPEZA
// =============================================================================

// DeleteByClienteCategoria remove todos os dados de um cliente/categoria
func (r *DadosRepository) DeleteByClienteCategoria(clienteID uint, categoria string) error {
	return r.db.Where("cliente_id = ? AND categoria = ?", clienteID, categoria).
		Delete(&models.DadosDiarios{}).Error
}

// DeleteByClienteCategoriaPeriodo remove dados de um período específico
func (r *DadosRepository) DeleteByClienteCategoriaPeriodo(clienteID uint, categoria string, inicio, fim time.Time) error {
	return r.db.Where(
		"cliente_id = ? AND categoria = ? AND data >= ? AND data <= ?",
		clienteID, categoria, inicio.Truncate(24*time.Hour), fim.Truncate(24*time.Hour),
	).Delete(&models.DadosDiarios{}).Error
}

// =============================================================================
// RESUMO (usado pelo endpoint /api/summary — lê só PostgreSQL, zero Wintour)
// =============================================================================

// GetSummaryCategoria retorna KPIs agregados e evolução mensal de uma categoria num período.
// Usa apenas as colunas diretas da tabela (sem deserializar dados_json), tornando a query eficiente.
func (r *DadosRepository) GetSummaryCategoria(clienteID uint, categoria string, inicio, fim time.Time) (*models.KPIs, []models.EvolucaoMensal, error) {
	inicio = inicio.Truncate(24 * time.Hour)
	fim = fim.Truncate(24 * time.Hour)

	// 1. KPIs agregados via SQL (soma nas colunas diretas)
	kpis, err := r.GetKPIsAgregados(clienteID, categoria, inicio, fim)
	if err != nil {
		return nil, nil, err
	}

	// 2. Evolução mensal: carrega data + custo_total por dia e agrupa em Go por mês/ano
	type dailyRow struct {
		Data       time.Time `gorm:"column:data"`
		CustoTotal float64   `gorm:"column:custo_total"`
	}
	var rows []dailyRow
	err = r.db.Model(&models.DadosDiarios{}).
		Select("data, custo_total").
		Where("cliente_id = ? AND categoria = ? AND data >= ? AND data <= ?",
			clienteID, categoria, inicio, fim).
		Order("data ASC").
		Find(&rows).Error
	if err != nil {
		return kpis, nil, err
	}

	mesesNomes := []string{"", "janeiro", "fevereiro", "março", "abril", "maio", "junho",
		"julho", "agosto", "setembro", "outubro", "novembro", "dezembro"}

	type mesKey struct{ ano, mes int }
	totais := make(map[mesKey]float64)
	var ordem []mesKey
	seen := make(map[mesKey]bool)

	for _, row := range rows {
		k := mesKey{ano: row.Data.Year(), mes: int(row.Data.Month())}
		totais[k] += row.CustoTotal
		if !seen[k] {
			seen[k] = true
			ordem = append(ordem, k)
		}
	}

	// Garantir ordenação cronológica
	sort.Slice(ordem, func(i, j int) bool {
		if ordem[i].ano != ordem[j].ano {
			return ordem[i].ano < ordem[j].ano
		}
		return ordem[i].mes < ordem[j].mes
	})

	evolucao := make([]models.EvolucaoMensal, 0, len(ordem))
	for _, k := range ordem {
		label := fmt.Sprintf("%s %d", mesesNomes[k.mes], k.ano)
		evolucao = append(evolucao, models.EvolucaoMensal{Mes: label, Valor: totais[k]})
	}

	return kpis, evolucao, nil
}
