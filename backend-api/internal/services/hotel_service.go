package services

import (
	"dashboard-api/internal/models"
	"dashboard-api/internal/repositories"
	"dashboard-api/pkg/wintour"
	"encoding/json"
	"fmt"
	"log"
	"sort"
	"time"
)

// HotelService gerencia lógica específica de hotel
type HotelService struct {
	wintourService *WintourService
	dataProcessor  *DataProcessor
	dadosRepo      *repositories.DadosRepository // ✅ NOVO: Repository para dados históricos
}

// NewHotelService cria novo service
// ✅ ATUALIZADO: Agora recebe DadosRepository
func NewHotelService(
	wintourService *WintourService,
	dataProcessor *DataProcessor,
	dadosRepo *repositories.DadosRepository,
) *HotelService {
	return &HotelService{
		wintourService: wintourService,
		dataProcessor:  dataProcessor,
		dadosRepo:      dadosRepo,
	}
}

// =============================================================================
// MÉTODO ORIGINAL - GetDashboard (mantido igual, com adição de persistência)
// =============================================================================

// GetDashboard retorna dashboard de hotel para uma data específica
func (s *HotelService) GetDashboard(clienteID uint, params *wintour.ParametrosExportacao) (*models.DashboardData, error) {
	log.Printf("🏨 Iniciando busca de dados de HOTEL - Cliente: %d, Data: %s", clienteID, params.Dia)

	// ✅ NOVO: Verificar se dia já finalizou (para salvar no PostgreSQL)
	data, err := models.ParseDataBR(params.Dia)
	if err != nil {
		// Se não conseguir parsear, continua com fluxo normal
		log.Printf("⚠️ Não foi possível parsear data: %v", err)
		return s.buscarDadosComCache(clienteID, params)
	}

	// Se dia já finalizou, usar PostgreSQL
	if models.IsDiaFinalizado(data) {
		return s.getDadosDiaFinalizado(clienteID, data, params)
	}

	// Dia atual - usar cache Redis (fluxo original)
	return s.buscarDadosComCache(clienteID, params)
}

// buscarDadosComCache - LÓGICA ORIGINAL do GetDashboard
func (s *HotelService) buscarDadosComCache(clienteID uint, params *wintour.ParametrosExportacao) (*models.DashboardData, error) {
	// 1. Gerar chave de cache
	tags, err := s.wintourService.grupoRepo.GetTagsWintourByClienteID(clienteID)
	if err != nil {
		return nil, err
	}

	cacheKey := s.wintourService.GerarChaveCache(clienteID, tags, "hotel", params.Dia)
	log.Printf("🔑 Chave de cache: %s", cacheKey)

	// 2. Tentar buscar do cache
	if cachedData, err := s.wintourService.ObterDoCache(cacheKey); err == nil && cachedData != nil {
		log.Printf("✅ Cache HIT! Retornando dados do cache")
		return cachedData, nil
	}
	log.Printf("⚠️  Cache MISS - Buscando do Wintour")

	// 3. Buscar dados brutos do Wintour
	dadosCombinados, tags, err := s.wintourService.BuscarDadosBrutos(clienteID, params)
	if err != nil {
		return nil, err
	}

	// 4. Filtrar por hotel
	registrosFiltrados := s.wintourService.FiltrarPorCategoria(
		dadosCombinados.Registros,
		tags,
		"hotel",
	)

	// 5. Processar KPIs
	log.Printf("📊 Processando KPIs de hotel...")
	dashboardData := s.dataProcessor.ProcessarDashboard(registrosFiltrados, "hotel")
	log.Printf("✅ KPIs processados - Transações: %d, Custo Total: %.2f",
		dashboardData.TotalTransacoes, dashboardData.KPIs.CustoTotal)

	// 6. Salvar no cache (TTL 1 hora)
	if err := s.wintourService.SalvarNoCache(cacheKey, dashboardData, 1*time.Hour); err != nil {
		log.Printf("⚠️  Aviso: erro ao salvar cache: %v", err)
	} else {
		log.Printf("✅ Dados salvos no cache")
	}

	return dashboardData, nil
}

// =============================================================================
// ✅ NOVOS MÉTODOS - Suporte a Período e PostgreSQL
// =============================================================================

// GetDashboardPeriodo retorna dashboard agregado de um período
func (s *HotelService) GetDashboardPeriodo(clienteID uint, params *models.ParametrosPeriodo) (*models.DashboardData, error) {
	log.Printf("🏨 Iniciando busca de HOTEL por PERÍODO - Cliente: %d, De: %s Até: %s",
		clienteID, params.DataInicio, params.DataFim)

	// Converter datas
	inicio, err := models.ParseDataBR(params.DataInicio)
	if err != nil {
		return nil, fmt.Errorf("data_inicio inválida: %w", err)
	}

	fim, err := models.ParseDataBR(params.DataFim)
	if err != nil {
		return nil, fmt.Errorf("data_fim inválida: %w", err)
	}

	// Validar período
	if fim.Before(inicio) {
		return nil, fmt.Errorf("data_fim não pode ser anterior a data_inicio")
	}

	// Limitar período máximo (ex: 365 dias)
	maxDias := 365
	dias := models.GetDiasNoPeriodo(inicio, fim)
	if len(dias) > maxDias {
		return nil, fmt.Errorf("período máximo permitido: %d dias", maxDias)
	}

	log.Printf("📅 Período contém %d dias", len(dias))

	// Separar dias finalizados (PostgreSQL) e atuais (Redis/Wintour)
	diasFinalizados, diasAtuais := models.SepararDiasPorStatus(dias)
	log.Printf("📊 Dias finalizados: %d | Dias atuais: %d", len(diasFinalizados), len(diasAtuais))

	var todosDashboards []*models.DashboardData

	// 1. Dias finalizados: batch-skip via Postgres (1 query para checar todos de uma vez)
	if len(diasFinalizados) > 0 && s.dadosRepo != nil {
		diasExistentes, err := s.dadosRepo.GetDiasComDados(clienteID, "hotel", diasFinalizados)
		if err != nil {
			log.Printf("⚠️ Erro ao verificar dias existentes: %v", err)
			diasExistentes = make(map[string]bool)
		}

		existentes, ausentes := 0, 0
		for _, dia := range diasFinalizados {
			dataStr := models.FormatDataBR(dia)
			if diasExistentes[dataStr] {
				// Dia já no Postgres — busca direta, zero Wintour
				existentes++
				dadosSalvos, err := s.dadosRepo.FindByClienteCategoriaDia(clienteID, "hotel", dia)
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
					if saveErr := s.dadosRepo.SaveFromDashboard(clienteID, "hotel", dia, dashboard); saveErr != nil {
						log.Printf("⚠️ Erro ao salvar %s no Postgres: %v", dataStr, saveErr)
					} else {
						log.Printf("✅ %s (hotel) salvo no Postgres", dataStr)
					}
				}
			}
		}
		log.Printf("📦 Finalizados — Postgres: %d | Wintour: %d", existentes, ausentes)
	}

	// 2. Dia atual: Redis / Wintour (nunca salva no Postgres)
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

	// 3. Agregar todos os dashboards
	log.Printf("🔄 Agregando %d dashboards...", len(todosDashboards))
	dashboardAgregado := s.agregarDashboards(todosDashboards)
	dashboardAgregado.Categoria = "hotel"
	dashboardAgregado.Periodo = models.Periodo{
		Inicio: models.FormatDataISO(inicio),
		Fim:    models.FormatDataISO(fim),
	}

	log.Printf("✅ Dashboard agregado - Transações: %d, Custo Total: %.2f",
		dashboardAgregado.TotalTransacoes, dashboardAgregado.KPIs.CustoTotal)

	return dashboardAgregado, nil
}

// getDadosDiaFinalizado busca dados de dia finalizado (PostgreSQL primeiro, depois Wintour)
func (s *HotelService) getDadosDiaFinalizado(clienteID uint, data time.Time, params *wintour.ParametrosExportacao) (*models.DashboardData, error) {
	log.Printf("📦 Buscando dados finalizados de %s", models.FormatDataBR(data))

	// 1. Tentar buscar do PostgreSQL
	if s.dadosRepo != nil {
		dadosSalvos, err := s.dadosRepo.FindByClienteCategoriaDia(clienteID, "hotel", data)
		if err == nil && dadosSalvos != nil {
			log.Printf("✅ PostgreSQL HIT! Retornando dados salvos")
			return s.dadosRepo.GetDashboardFromDados(dadosSalvos)
		}
		log.Printf("⚠️ PostgreSQL MISS - Buscando do Wintour e salvando...")
	}

	// 2. Buscar do Wintour (usando lógica original)
	dashboard, err := s.buscarDoWintourSemCache(clienteID, params)
	if err != nil {
		return nil, err
	}

	// 3. Salvar no PostgreSQL para futuras consultas
	if s.dadosRepo != nil && dashboard != nil && dashboard.TotalTransacoes > 0 {
		if err := s.dadosRepo.SaveFromDashboard(clienteID, "hotel", data, dashboard); err != nil {
			log.Printf("⚠️ Erro ao salvar no PostgreSQL: %v", err)
		} else {
			log.Printf("✅ Dados salvos no PostgreSQL para %s", models.FormatDataBR(data))
		}
	}

	return dashboard, nil
}

// buscarDoWintourSemCache busca dados brutos do Wintour e processa (sem usar cache)
func (s *HotelService) buscarDoWintourSemCache(clienteID uint, params *wintour.ParametrosExportacao) (*models.DashboardData, error) {
	// Buscar dados brutos do Wintour
	dadosCombinados, tags, err := s.wintourService.BuscarDadosBrutos(clienteID, params)
	if err != nil {
		return nil, err
	}

	// Filtrar por hotel
	registrosFiltrados := s.wintourService.FiltrarPorCategoria(
		dadosCombinados.Registros,
		tags,
		"hotel",
	)

	// Processar KPIs
	log.Printf("📊 Processando KPIs de hotel...")
	dashboard := s.dataProcessor.ProcessarDashboard(registrosFiltrados, "hotel")
	log.Printf("✅ KPIs processados - Transações: %d, Custo Total: %.2f",
		dashboard.TotalTransacoes, dashboard.KPIs.CustoTotal)

	return dashboard, nil
}

// =============================================================================
// MÉTODOS DE AGREGAÇÃO
// =============================================================================

// agregarDashboards combina múltiplos dashboards em um único
func (s *HotelService) agregarDashboards(dashboards []*models.DashboardData) *models.DashboardData {
	if len(dashboards) == 0 {
		return &models.DashboardData{
			Categoria: "hotel",
			KPIs:      models.KPIs{},
		}
	}

	if len(dashboards) == 1 {
		return dashboards[0]
	}

	// Agregar KPIs
	var kpis models.KPIs
	for _, d := range dashboards {
		kpis.CustoTotal += d.KPIs.CustoTotal
		kpis.Transacoes += d.KPIs.Transacoes
		kpis.Passageiros += d.KPIs.Passageiros
		kpis.TotalTaxas += d.KPIs.TotalTaxas
		kpis.Economia += d.KPIs.Economia
		kpis.TotalDiarias += d.KPIs.TotalDiarias
	}

	// Calcular médias
	if kpis.Transacoes > 0 {
		kpis.CustoMedio = kpis.CustoTotal / float64(kpis.Transacoes)
		kpis.TarifaMedia = (kpis.CustoTotal - kpis.TotalTaxas) / float64(kpis.Transacoes)
		kpis.EconomiaMedia = kpis.Economia / float64(kpis.Transacoes)
	}
	if kpis.TotalDiarias > 0 {
		kpis.DiariaMeida = kpis.CustoTotal / float64(kpis.TotalDiarias)
	}

	// Agregar Top Itens
	topEmpresas := s.agregarTopItens(dashboards, func(d *models.DashboardData) []models.TopItem { return d.TopEmpresas })
	topCidades := s.agregarTopItens(dashboards, func(d *models.DashboardData) []models.TopItem { return d.TopCidades })
	topCentroCustos := s.agregarTopItens(dashboards, func(d *models.DashboardData) []models.TopItem { return d.TopCentroCustos })
	topPassageiros := s.agregarTopItens(dashboards, func(d *models.DashboardData) []models.TopItem { return d.TopPassageiros })
	topClientes := s.agregarTopItens(dashboards, func(d *models.DashboardData) []models.TopItem { return d.TopClientes })

	// Agregar Evolução Mensal
	evolucaoMensal := s.agregarEvolucaoMensal(dashboards)

	// Agregar Dados por UF
	dadosPorUF := s.agregarDadosPorUF(dashboards)

	return &models.DashboardData{
		Categoria:       "hotel",
		KPIs:            kpis,
		EvolucaoMensal:  evolucaoMensal,
		TopEmpresas:     topEmpresas,
		TopCidades:      topCidades,
		TopCentroCustos: topCentroCustos,
		TopPassageiros:  topPassageiros,
		TopClientes:     topClientes,
		DadosPorUF:      dadosPorUF,
		TotalTransacoes: kpis.Transacoes,
	}
}

// agregarTopItens combina listas de TopItem de múltiplos dashboards
func (s *HotelService) agregarTopItens(dashboards []*models.DashboardData, getter func(*models.DashboardData) []models.TopItem) []models.TopItem {
	totais := make(map[string]float64)

	for _, d := range dashboards {
		for _, item := range getter(d) {
			totais[item.Nome] += item.Valor
		}
	}

	// Converter mapa para slice
	var items []models.TopItem
	var valorTotal float64
	for nome, valor := range totais {
		items = append(items, models.TopItem{Nome: nome, Valor: valor})
		valorTotal += valor
	}

	// Ordenar por valor decrescente
	sort.Slice(items, func(i, j int) bool {
		return items[i].Valor > items[j].Valor
	})

	// Calcular percentuais e limitar a 10 itens
	limite := 10
	if len(items) < limite {
		limite = len(items)
	}

	result := items[:limite]
	for i := range result {
		if valorTotal > 0 {
			result[i].Percentual = (result[i].Valor / valorTotal) * 100
		}
	}

	return result
}

// agregarEvolucaoMensal combina evolução mensal de múltiplos dashboards
func (s *HotelService) agregarEvolucaoMensal(dashboards []*models.DashboardData) []models.EvolucaoMensal {
	totais := make(map[string]float64)

	for _, d := range dashboards {
		for _, item := range d.EvolucaoMensal {
			totais[item.Mes] += item.Valor
		}
	}

	// Converter para slice ordenado
	var result []models.EvolucaoMensal
	for mes, valor := range totais {
		result = append(result, models.EvolucaoMensal{Mes: mes, Valor: valor})
	}

	// Ordenar por mês
	sort.Slice(result, func(i, j int) bool {
		return result[i].Mes < result[j].Mes
	})

	return result
}

// agregarDadosPorUF combina dados por UF de múltiplos dashboards
func (s *HotelService) agregarDadosPorUF(dashboards []*models.DashboardData) map[string]models.DadosUF {
	result := make(map[string]models.DadosUF)

	for _, d := range dashboards {
		for uf, dados := range d.DadosPorUF {
			existing := result[uf]
			existing.Valor += dados.Valor
			existing.Transacoes += dados.Transacoes
			result[uf] = existing
		}
	}

	return result
}

// =============================================================================
// HELPERS DO REPOSITORY (usados internamente)
// =============================================================================

// GetDashboardFromDados converte DadosDiarios para DashboardData
// Este método está no DadosRepository mas replicado aqui para referência
func getDashboardFromJSON(dadosJSON json.RawMessage) (*models.DashboardData, error) {
	var dashboard models.DashboardData
	if err := json.Unmarshal(dadosJSON, &dashboard); err != nil {
		return nil, err
	}
	return &dashboard, nil
}
