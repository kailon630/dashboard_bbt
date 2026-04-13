package services

import (
	"dashboard-api/internal/models"
	"dashboard-api/internal/repositories"
	"dashboard-api/pkg/wintour"
	"fmt"
	"log"
	"time"
)

// RodoviarioService gerencia lógica específica de rodoviário
type RodoviarioService struct {
	wintourService *WintourService
	dataProcessor  *DataProcessor
	dadosRepo      *repositories.DadosRepository
}

// NewRodoviarioService cria novo service
func NewRodoviarioService(
	wintourService *WintourService,
	dataProcessor *DataProcessor,
	dadosRepo *repositories.DadosRepository,
) *RodoviarioService {
	return &RodoviarioService{
		wintourService: wintourService,
		dataProcessor:  dataProcessor,
		dadosRepo:      dadosRepo,
	}
}

// GetDashboard retorna dashboard de rodoviário para um dia específico.
// Dias passados (finalizados): PostgreSQL → Wintour → salva no PostgreSQL.
// Dia atual (não finalizado):  Redis       → Wintour → salva no Redis.
func (s *RodoviarioService) GetDashboard(clienteID uint, params *wintour.ParametrosExportacao) (*models.DashboardData, error) {
	log.Printf("🚌 Iniciando busca de dados de RODOVIÁRIO - Cliente: %d, Data: %s", clienteID, params.Dia)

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
// Batch-skip: 1 query ao Postgres para saber quais dias já existem;
// Wintour chamado APENAS para os dias ausentes (sequencialmente).
func (s *RodoviarioService) GetDashboardPeriodo(clienteID uint, params *models.ParametrosPeriodo) (*models.DashboardData, error) {
	log.Printf("🚌 Iniciando RODOVIÁRIO por PERÍODO - Cliente: %d, De: %s Até: %s",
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
		diasExistentes, err := s.dadosRepo.GetDiasComDados(clienteID, "rodoviario", diasFinalizados)
		if err != nil {
			log.Printf("⚠️ Erro ao verificar dias existentes: %v", err)
			diasExistentes = make(map[string]bool)
		}

		existentes, ausentes := 0, 0
		for _, dia := range diasFinalizados {
			dataStr := models.FormatDataBR(dia)
			if diasExistentes[dataStr] {
				existentes++
				dadosSalvos, err := s.dadosRepo.FindByClienteCategoriaDia(clienteID, "rodoviario", dia)
				if err != nil || dadosSalvos == nil {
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
					if saveErr := s.dadosRepo.SaveFromDashboard(clienteID, "rodoviario", dia, dashboard); saveErr != nil {
						log.Printf("⚠️ Erro ao salvar %s no Postgres: %v", dataStr, saveErr)
					} else {
						log.Printf("✅ %s (rodoviario) salvo no Postgres", dataStr)
					}
				}
			}
		}
		log.Printf("📦 Finalizados — Postgres: %d | Wintour: %d", existentes, ausentes)
	}

	// --- Dia atual: Redis / Wintour ---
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

	log.Printf("🔄 Agregando %d dashboards de rodoviário...", len(todosDashboards))
	result := s.agregarDashboards(todosDashboards)
	result.Categoria = "rodoviario"
	result.Periodo = models.Periodo{
		Inicio: models.FormatDataISO(inicio),
		Fim:    models.FormatDataISO(fim),
	}
	log.Printf("✅ Período rodoviário — Transações: %d, Custo Total: %.2f",
		result.TotalTransacoes, result.KPIs.CustoTotal)
	return result, nil
}

func (s *RodoviarioService) buscarDadosComCache(clienteID uint, params *wintour.ParametrosExportacao) (*models.DashboardData, error) {
	tags, err := s.wintourService.grupoRepo.GetTagsWintourByClienteID(clienteID)
	if err != nil {
		return nil, err
	}
	cacheKey := s.wintourService.GerarChaveCache(clienteID, tags, "rodoviario", params.Dia)
	if cachedData, err := s.wintourService.ObterDoCache(cacheKey); err == nil && cachedData != nil {
		log.Printf("✅ Redis HIT (rodoviario %s)", params.Dia)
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

func (s *RodoviarioService) getDadosDiaFinalizado(clienteID uint, data time.Time, params *wintour.ParametrosExportacao) (*models.DashboardData, error) {
	if s.dadosRepo != nil {
		if dadosSalvos, err := s.dadosRepo.FindByClienteCategoriaDia(clienteID, "rodoviario", data); err == nil && dadosSalvos != nil {
			log.Printf("✅ PostgreSQL HIT (rodoviario %s)", models.FormatDataBR(data))
			return s.dadosRepo.GetDashboardFromDados(dadosSalvos)
		}
	}
	dashboard, err := s.buscarDoWintourSemCache(clienteID, params)
	if err != nil {
		return nil, err
	}
	if s.dadosRepo != nil && dashboard != nil && dashboard.TotalTransacoes > 0 {
		if err := s.dadosRepo.SaveFromDashboard(clienteID, "rodoviario", data, dashboard); err != nil {
			log.Printf("⚠️ Erro ao salvar no PostgreSQL: %v", err)
		} else {
			log.Printf("✅ rodoviario %s salvo no PostgreSQL", models.FormatDataBR(data))
		}
	}
	return dashboard, nil
}

func (s *RodoviarioService) buscarDoWintourSemCache(clienteID uint, params *wintour.ParametrosExportacao) (*models.DashboardData, error) {
	dadosCombinados, tags, err := s.wintourService.BuscarDadosBrutos(clienteID, params)
	if err != nil {
		return nil, err
	}
	registros := s.wintourService.FiltrarPorCategoria(dadosCombinados.Registros, tags, "rodoviario")
	return s.dataProcessor.ProcessarDashboard(registros, "rodoviario"), nil
}

func (s *RodoviarioService) agregarDashboards(dashboards []*models.DashboardData) *models.DashboardData {
	if len(dashboards) == 0 {
		return &models.DashboardData{Categoria: "rodoviario", KPIs: models.KPIs{}}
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
		Categoria:       "rodoviario",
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
