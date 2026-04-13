package services

import (
	"dashboard-api/internal/models"
	"dashboard-api/internal/repositories"
	"dashboard-api/pkg/wintour"
	"fmt"
	"log"
	"sort"
	"time"
)

// AereoService gerencia lógica específica de aéreo
type AereoService struct {
	wintourService *WintourService
	dataProcessor  *DataProcessor
	dadosRepo      *repositories.DadosRepository
}

// NewAereoService cria novo service
func NewAereoService(
	wintourService *WintourService,
	dataProcessor *DataProcessor,
	dadosRepo *repositories.DadosRepository,
) *AereoService {
	return &AereoService{
		wintourService: wintourService,
		dataProcessor:  dataProcessor,
		dadosRepo:      dadosRepo,
	}
}

// GetDashboard retorna dashboard de aéreo para um dia específico.
// Dias passados (finalizados): PostgreSQL → Wintour → salva no PostgreSQL.
// Dia atual (não finalizado):  Redis       → Wintour → salva no Redis.
func (s *AereoService) GetDashboard(clienteID uint, params *wintour.ParametrosExportacao) (*models.DashboardData, error) {
	log.Printf("✈️  Iniciando busca de dados de AÉREO - Cliente: %d, Data: %s", clienteID, params.Dia)

	data, err := models.ParseDataBR(params.Dia)
	if err != nil {
		log.Printf("⚠️ Não foi possível parsear data '%s': %v — usando Redis", params.Dia, err)
		return s.buscarDadosComCache(clienteID, params)
	}

	if models.IsDiaFinalizado(data) {
		return s.getDadosDiaFinalizado(clienteID, data, params)
	}
	return s.buscarDadosComCache(clienteID, params)
}

// GetDashboardPeriodo retorna dashboard agregado de um mês/período completo.
// Lógica de batch-skip: verifica de uma só vez quais dias já existem no Postgres,
// e chama o Wintour APENAS para os dias que ainda não estão salvos localmente.
func (s *AereoService) GetDashboardPeriodo(clienteID uint, params *models.ParametrosPeriodo) (*models.DashboardData, error) {
	log.Printf("✈️  Iniciando AÉREO por PERÍODO - Cliente: %d, De: %s Até: %s",
		clienteID, params.DataInicio, params.DataFim)

	inicio, err := models.ParseDataBR(params.DataInicio)
	if err != nil {
		return nil, fmt.Errorf("data_inicio inválida: %w", err)
	}
	fim, err := models.ParseDataBR(params.DataFim)
	if err != nil {
		return nil, fmt.Errorf("data_fim inválida: %w", err)
	}
	if fim.Before(inicio) {
		return nil, fmt.Errorf("data_fim não pode ser anterior a data_inicio")
	}

	dias := models.GetDiasNoPeriodo(inicio, fim)
	if len(dias) > 365 {
		return nil, fmt.Errorf("período máximo: 365 dias")
	}

	diasFinalizados, diasAtuais := models.SepararDiasPorStatus(dias)
	log.Printf("📅 %d dias no período — finalizados: %d, atuais: %d",
		len(dias), len(diasFinalizados), len(diasAtuais))

	var todosDashboards []*models.DashboardData

	// --- Dias finalizados: batch-skip via Postgres ---
	if len(diasFinalizados) > 0 && s.dadosRepo != nil {
		// 1 query para saber quais dias já existem no Postgres
		diasExistentes, err := s.dadosRepo.GetDiasComDados(clienteID, "aereo", diasFinalizados)
		if err != nil {
			log.Printf("⚠️ Erro ao verificar dias existentes: %v", err)
			diasExistentes = make(map[string]bool)
		}

		existentes := 0
		ausentes := 0
		for _, dia := range diasFinalizados {
			dataStr := models.FormatDataBR(dia)

			if diasExistentes[dataStr] {
				// Dia já no Postgres — busca direta, zero Wintour
				existentes++
				dadosSalvos, err := s.dadosRepo.FindByClienteCategoriaDia(clienteID, "aereo", dia)
				if err != nil || dadosSalvos == nil {
					log.Printf("⚠️ Erro ao ler %s do Postgres: %v", dataStr, err)
					continue
				}
				dashboard, err := s.dadosRepo.GetDashboardFromDados(dadosSalvos)
				if err != nil {
					continue
				}
				if dashboard.TotalTransacoes > 0 {
					todosDashboards = append(todosDashboards, dashboard)
				}
			} else {
				// Dia ausente — busca no Wintour e salva no Postgres
				ausentes++
				dashboard, err := s.buscarDoWintourSemCache(clienteID, &wintour.ParametrosExportacao{
					TipoData: params.TipoData,
					Dia:      dataStr,
				})
				if err != nil {
					log.Printf("⚠️ Erro ao buscar %s no Wintour: %v", dataStr, err)
					continue
				}
				if dashboard != nil && dashboard.TotalTransacoes > 0 {
					todosDashboards = append(todosDashboards, dashboard)
					if saveErr := s.dadosRepo.SaveFromDashboard(clienteID, "aereo", dia, dashboard); saveErr != nil {
						log.Printf("⚠️ Erro ao salvar %s no Postgres: %v", dataStr, saveErr)
					} else {
						log.Printf("✅ %s (aereo) salvo no Postgres", dataStr)
					}
				}
			}
		}
		log.Printf("📦 Finalizados — Postgres: %d | Wintour: %d", existentes, ausentes)
	}

	// --- Dia atual: Redis / Wintour (nunca salva no Postgres) ---
	for _, dia := range diasAtuais {
		dashboard, err := s.buscarDadosComCache(clienteID, &wintour.ParametrosExportacao{
			TipoData: params.TipoData,
			Dia:      models.FormatDataBR(dia),
		})
		if err != nil {
			log.Printf("⚠️ Erro ao buscar dia atual %s: %v", models.FormatDataBR(dia), err)
			continue
		}
		if dashboard != nil && dashboard.TotalTransacoes > 0 {
			todosDashboards = append(todosDashboards, dashboard)
		}
	}

	log.Printf("🔄 Agregando %d dashboards de aéreo...", len(todosDashboards))
	result := s.agregarDashboards(todosDashboards)
	result.Categoria = "aereo"
	result.Periodo = models.Periodo{
		Inicio: models.FormatDataISO(inicio),
		Fim:    models.FormatDataISO(fim),
	}
	log.Printf("✅ Período aereo — Transações: %d, Custo Total: %.2f",
		result.TotalTransacoes, result.KPIs.CustoTotal)
	return result, nil
}

// buscarDadosComCache: fluxo para o dia atual — Redis → Wintour → salva no Redis.
func (s *AereoService) buscarDadosComCache(clienteID uint, params *wintour.ParametrosExportacao) (*models.DashboardData, error) {
	tags, err := s.wintourService.grupoRepo.GetTagsWintourByClienteID(clienteID)
	if err != nil {
		return nil, err
	}

	cacheKey := s.wintourService.GerarChaveCache(clienteID, tags, "aereo", params.Dia)
	if cachedData, err := s.wintourService.ObterDoCache(cacheKey); err == nil && cachedData != nil {
		log.Printf("✅ Redis HIT (aereo %s)", params.Dia)
		return cachedData, nil
	}

	dashboardData, err := s.buscarDoWintourSemCache(clienteID, params)
	if err != nil {
		return nil, err
	}

	if err := s.wintourService.SalvarNoCache(cacheKey, dashboardData, 1*time.Hour); err != nil {
		log.Printf("⚠️  Erro ao salvar no Redis: %v", err)
	}
	return dashboardData, nil
}

// getDadosDiaFinalizado: PostgreSQL → Wintour → salva no PostgreSQL.
func (s *AereoService) getDadosDiaFinalizado(clienteID uint, data time.Time, params *wintour.ParametrosExportacao) (*models.DashboardData, error) {
	if s.dadosRepo != nil {
		if dadosSalvos, err := s.dadosRepo.FindByClienteCategoriaDia(clienteID, "aereo", data); err == nil && dadosSalvos != nil {
			log.Printf("✅ PostgreSQL HIT (aereo %s)", models.FormatDataBR(data))
			return s.dadosRepo.GetDashboardFromDados(dadosSalvos)
		}
	}

	dashboard, err := s.buscarDoWintourSemCache(clienteID, params)
	if err != nil {
		return nil, err
	}
	if s.dadosRepo != nil && dashboard != nil && dashboard.TotalTransacoes > 0 {
		if err := s.dadosRepo.SaveFromDashboard(clienteID, "aereo", data, dashboard); err != nil {
			log.Printf("⚠️ Erro ao salvar no PostgreSQL: %v", err)
		} else {
			log.Printf("✅ aereo %s salvo no PostgreSQL", models.FormatDataBR(data))
		}
	}
	return dashboard, nil
}

// buscarDoWintourSemCache: busca bruta no Wintour sem cache, sem persistência.
func (s *AereoService) buscarDoWintourSemCache(clienteID uint, params *wintour.ParametrosExportacao) (*models.DashboardData, error) {
	dadosCombinados, tags, err := s.wintourService.BuscarDadosBrutos(clienteID, params)
	if err != nil {
		return nil, err
	}
	registros := s.wintourService.FiltrarPorCategoria(dadosCombinados.Registros, tags, "aereo")
	return s.dataProcessor.ProcessarDashboard(registros, "aereo"), nil
}

// agregarDashboards combina múltiplos dashboards em um único resultado.
func (s *AereoService) agregarDashboards(dashboards []*models.DashboardData) *models.DashboardData {
	if len(dashboards) == 0 {
		return &models.DashboardData{Categoria: "aereo", KPIs: models.KPIs{}}
	}
	if len(dashboards) == 1 {
		return dashboards[0]
	}

	var kpis models.KPIs
	for _, d := range dashboards {
		kpis.CustoTotal += d.KPIs.CustoTotal
		kpis.Transacoes += d.KPIs.Transacoes
		kpis.Passageiros += d.KPIs.Passageiros
		kpis.TotalTaxas += d.KPIs.TotalTaxas
		kpis.Economia += d.KPIs.Economia
	}
	if kpis.Transacoes > 0 {
		kpis.CustoMedio = kpis.CustoTotal / float64(kpis.Transacoes)
		kpis.TarifaMedia = (kpis.CustoTotal - kpis.TotalTaxas) / float64(kpis.Transacoes)
		kpis.EconomiaMedia = kpis.Economia / float64(kpis.Transacoes)
	}

	return &models.DashboardData{
		Categoria:       "aereo",
		KPIs:            kpis,
		EvolucaoMensal:  agregarEvolucao(dashboards),
		TopEmpresas:     agregarTopItens(dashboards, func(d *models.DashboardData) []models.TopItem { return d.TopEmpresas }),
		TopCidades:      agregarTopItens(dashboards, func(d *models.DashboardData) []models.TopItem { return d.TopCidades }),
		TopCentroCustos: agregarTopItens(dashboards, func(d *models.DashboardData) []models.TopItem { return d.TopCentroCustos }),
		TopPassageiros:  agregarTopItens(dashboards, func(d *models.DashboardData) []models.TopItem { return d.TopPassageiros }),
		TopClientes:     agregarTopItens(dashboards, func(d *models.DashboardData) []models.TopItem { return d.TopClientes }),
		TotalTransacoes: kpis.Transacoes,
	}
}

// =============================================================================
// Funções de agregação compartilhadas (package-level, usadas pelos 4 services)
// =============================================================================

func agregarTopItens(dashboards []*models.DashboardData, getter func(*models.DashboardData) []models.TopItem) []models.TopItem {
	totais := make(map[string]float64)
	for _, d := range dashboards {
		for _, item := range getter(d) {
			totais[item.Nome] += item.Valor
		}
	}
	var items []models.TopItem
	var total float64
	for nome, valor := range totais {
		items = append(items, models.TopItem{Nome: nome, Valor: valor})
		total += valor
	}
	sort.Slice(items, func(i, j int) bool { return items[i].Valor > items[j].Valor })
	limite := 10
	if len(items) < limite {
		limite = len(items)
	}
	result := items[:limite]
	for i := range result {
		if total > 0 {
			result[i].Percentual = (result[i].Valor / total) * 100
		}
	}
	return result
}

func agregarEvolucao(dashboards []*models.DashboardData) []models.EvolucaoMensal {
	totais := make(map[string]float64)
	for _, d := range dashboards {
		for _, item := range d.EvolucaoMensal {
			totais[item.Mes] += item.Valor
		}
	}
	var result []models.EvolucaoMensal
	for mes, valor := range totais {
		result = append(result, models.EvolucaoMensal{Mes: mes, Valor: valor})
	}
	sort.Slice(result, func(i, j int) bool { return result[i].Mes < result[j].Mes })
	return result
}
