package services

import (
	"dashboard-api/internal/models"
	"dashboard-api/pkg/wintour"
	"sort"
	"strconv"
	"strings"
	"time"
)

// DataProcessor processa dados Wintour e calcula KPIs
type DataProcessor struct{}

// NewDataProcessor cria novo processador
func NewDataProcessor() *DataProcessor {
	return &DataProcessor{}
}

// ProcessarDashboard processa registros e retorna DashboardData
func (p *DataProcessor) ProcessarDashboard(registros []wintour.RegistroWintour, categoria string) *models.DashboardData {
	// Calcular KPIs base
	kpis := p.calcularKPIs(registros)

	// Evolução mensal
	evolucaoMensal := p.calcularEvolucaoMensal(registros)

	// Top rankings
	topEmpresas := p.calcularTopEmpresas(registros, 10)
	topCidades := p.calcularTopCidades(registros, 10)
	topCentroCustos := p.calcularTopCentroCustos(registros, 10)
	topPassageiros := p.calcularTopPassageiros(registros, 10)
	topClientes := p.calcularTopClientes(registros, 10)

	// Dados por UF
	dadosPorUF := p.calcularDadosPorUF(registros)

	// Período
	periodo := p.calcularPeriodo(registros)

	// Top rotas (apenas para aéreo)
	var topRotas []models.Rota
	if categoria == "aereo" {
		topRotas = p.calcularTopRotas(registros, 10)
	}

	// Análises específicas de carro
	var diariaPorDiaSemana []models.DiariaSemana
	var distribuicaoAntecedencia []models.FaixaAntecedencia
	if categoria == "carro" {
		diariaPorDiaSemana = p.calcularDiariaPorDiaSemana(registros)
		distribuicaoAntecedencia = p.calcularDistribuicaoAntecedencia(registros)

		// Adicionar total de diárias ao KPI
		totalDiarias := p.calcularTotalDiarias(registros)
		kpis.TotalDiarias = totalDiarias
		if kpis.Transacoes > 0 {
			kpis.DiariaMeida = float64(totalDiarias) / float64(kpis.Transacoes)
		}
	}

	return &models.DashboardData{
		Categoria:                categoria,
		KPIs:                     kpis,
		EvolucaoMensal:           evolucaoMensal,
		TopEmpresas:              topEmpresas,
		TopCidades:               topCidades,
		TopCentroCustos:          topCentroCustos,
		TopPassageiros:           topPassageiros,
		TopClientes:              topClientes,
		DadosPorUF:               dadosPorUF,
		TopRotas:                 topRotas,
		DiariaPorDiaSemana:       diariaPorDiaSemana,
		DistribuicaoAntecedencia: distribuicaoAntecedencia,
		TotalTransacoes:          len(registros),
		Periodo:                  periodo,
	}
}

// calcularKPIs calcula métricas principais
func (p *DataProcessor) calcularKPIs(registros []wintour.RegistroWintour) models.KPIs {
	var custoTotal, totalTaxas, totalTarifas, economia float64
	var transacoes int
	passageirosMap := make(map[string]bool)

	for _, reg := range registros {
		// Custo total
		if valor := parseFloat(reg.TotalCliente); valor > 0 {
			custoTotal += valor
			transacoes++
		}

		// Taxas
		totalTaxas += parseFloat(reg.TotalFee)

		// Tarifas
		totalTarifas += parseFloat(reg.BestFareDisp)

		// Economia (Full Fare - Best Fare)
		fullFare := parseFloat(reg.FullFare)
		bestFare := parseFloat(reg.BestFareDisp)
		if fullFare > 0 && bestFare > 0 {
			economia += (fullFare - bestFare)
		}

		// Passageiros únicos
		if reg.PAX12 != "" {
			passageirosMap[reg.PAX12] = true
		} else if reg.Pax != "" {
			passageirosMap[reg.Pax] = true
		}
	}

	passageirosUnicos := len(passageirosMap)

	custoMedio := float64(0)
	if transacoes > 0 {
		custoMedio = custoTotal / float64(transacoes)
	}

	tarifaMedia := float64(0)
	if transacoes > 0 {
		tarifaMedia = totalTarifas / float64(transacoes)
	}

	economiaMedia := float64(0)
	if transacoes > 0 {
		economiaMedia = economia / float64(transacoes)
	}

	return models.KPIs{
		CustoTotal:    custoTotal,
		CustoMedio:    custoMedio,
		Transacoes:    transacoes,
		Passageiros:   passageirosUnicos,
		TotalTaxas:    totalTaxas,
		TarifaMedia:   tarifaMedia,
		Economia:      economia,
		EconomiaMedia: economiaMedia,
	}
}

// calcularEvolucaoMensal calcula gastos por mês
func (p *DataProcessor) calcularEvolucaoMensal(registros []wintour.RegistroWintour) []models.EvolucaoMensal {
	mesesMap := make(map[string]float64)

	for _, reg := range registros {
		// Tentar pegar data
		dataStr := reg.DataLCT
		if dataStr == "" {
			dataStr = reg.DataVenda
		}

		if dataStr == "" {
			continue
		}

		// Parse data (formato DD/MM/YYYY)
		data, err := parseDataBR(dataStr)
		if err != nil {
			continue
		}

		// Gerar chave do mês
		mesAno := formatarMesAno(data)

		valor := parseFloat(reg.TotalCliente)
		mesesMap[mesAno] += valor
	}

	// Converter para slice
	var evolucao []models.EvolucaoMensal
	for mes, valor := range mesesMap {
		evolucao = append(evolucao, models.EvolucaoMensal{
			Mes:   mes,
			Valor: valor,
		})
	}

	return evolucao
}

// calcularTopEmpresas calcula top fornecedores
func (p *DataProcessor) calcularTopEmpresas(registros []wintour.RegistroWintour, limit int) []models.TopItem {
	return p.calcularTopPorCampo(registros, "empresa", limit)
}

// calcularTopCidades calcula top cidades
func (p *DataProcessor) calcularTopCidades(registros []wintour.RegistroWintour, limit int) []models.TopItem {
	return p.calcularTopPorCampo(registros, "cidade", limit)
}

// calcularTopCentroCustos calcula top centros de custo
func (p *DataProcessor) calcularTopCentroCustos(registros []wintour.RegistroWintour, limit int) []models.TopItem {
	return p.calcularTopPorCampo(registros, "ccusto", limit)
}

// calcularTopPassageiros calcula top passageiros
func (p *DataProcessor) calcularTopPassageiros(registros []wintour.RegistroWintour, limit int) []models.TopItem {
	return p.calcularTopPorCampo(registros, "passageiro", limit)
}

// calcularTopClientes calcula top clientes
func (p *DataProcessor) calcularTopClientes(registros []wintour.RegistroWintour, limit int) []models.TopItem {
	return p.calcularTopPorCampo(registros, "cliente", limit)
}

// calcularTopPorCampo calcula ranking genérico
func (p *DataProcessor) calcularTopPorCampo(registros []wintour.RegistroWintour, campo string, limit int) []models.TopItem {
	grupos := make(map[string]float64)
	var totalGeral float64

	for _, reg := range registros {
		var chave string

		switch campo {
		case "empresa":
			chave = reg.NomeFantasiaCia
		case "cidade":
			chave = reg.CidadeCia
		case "ccusto":
			chave = strings.TrimSpace(reg.CodCCustoCliente)
		case "passageiro":
			// Priorizar PAX12
			chave = reg.PAX12
			if chave == "" {
				chave = reg.Pax
			}
		case "cliente":
			// Priorizar CTACliente
			chave = reg.CTACliente
			if chave == "" {
				chave = reg.CodCliente
			}
		default:
			continue
		}

		if chave == "" {
			continue
		}

		valor := parseFloat(reg.TotalCliente)
		grupos[chave] += valor
		totalGeral += valor
	}

	// Converter para slice e ordenar
	var items []models.TopItem
	for nome, valor := range grupos {
		percentual := float64(0)
		if totalGeral > 0 {
			percentual = (valor / totalGeral) * 100
		}

		items = append(items, models.TopItem{
			Nome:       nome,
			Valor:      valor,
			Percentual: percentual,
		})
	}

	// Ordenar por valor (decrescente)
	sort.Slice(items, func(i, j int) bool {
		return items[i].Valor > items[j].Valor
	})

	// Limitar
	if len(items) > limit {
		items = items[:limit]
	}

	return items
}

// calcularDadosPorUF calcula dados por estado
func (p *DataProcessor) calcularDadosPorUF(registros []wintour.RegistroWintour) map[string]models.DadosUF {
	ufs := make(map[string]models.DadosUF)

	// Mapa IATA → UF (COMPLETO - 27 estados)
	iataParaUF := map[string]string{
		// SÃO PAULO
		"GRU": "SP", "CGH": "SP", "VCP": "SP", "SJK": "SP", "RAO": "SP", "SOD": "SP",
		"PPB": "SP", "BAU": "SP", "AQA": "SP",
		// RIO DE JANEIRO
		"GIG": "RJ", "SDU": "RJ", "CFB": "RJ", "CAW": "RJ", "MEA": "RJ",
		// MINAS GERAIS
		"CNF": "MG", "PLU": "MG", "UDI": "MG", "JDF": "MG", "MOC": "MG", "IPN": "MG",
		// RIO GRANDE DO SUL
		"POA": "RS", "CXJ": "RS", "PFB": "RS", "URG": "RS", "RIG": "RS", "PET": "RS",
		// PARANÁ
		"CWB": "PR", "LDB": "PR", "MGF": "PR", "PGZ": "PR", "CAC": "PR", "IGU": "PR",
		// BAHIA
		"SSA": "BA", "IOS": "BA", "VDC": "BA", "FEC": "BA", "BPS": "BA",
		// SANTA CATARINA
		"FLN": "SC", "NVT": "SC", "JOI": "SC", "CCM": "SC", "XAP": "SC",
		// GOIÁS
		"GYN": "GO", "CKO": "GO", "RVD": "GO",
		// PERNAMBUCO
		"REC": "PE", "FEN": "PE", "PNZ": "PE",
		// CEARÁ
		"FOR": "CE", "JDO": "CE",
		// DISTRITO FEDERAL
		"BSB": "DF",
		// PARÁ
		"BEL": "PA", "STM": "PA", "MAB": "PA",
		// MARANHÃO
		"SLZ": "MA", "IMP": "MA",
		// AMAZONAS
		"MAO": "AM", "TBT": "AM",
		// MATO GROSSO
		"CGB": "MT", "VGF": "MT", "ROO": "MT",
		// ESPÍRITO SANTO
		"VIX": "ES",
		// PARAÍBA
		"JPA": "PB", "CPV": "PB",
		// RIO GRANDE DO NORTE
		"NAT": "RN", "MVF": "RN",
		// ALAGOAS
		"MCZ": "AL",
		// PIAUÍ
		"THE": "PI", "PHB": "PI",
		// SERGIPE
		"AJU": "SE",
		// TOCANTINS
		"PMW": "TO", "AUX": "TO",
		// RONDÔNIA
		"PVH": "RO", "JPR": "RO",
		// ACRE
		"RBR": "AC", "CZS": "AC",
		// AMAPÁ
		"MCP": "AP",
		// RORAIMA
		"BVB": "RR",
		// MATO GROSSO DO SUL
		"CGR": "MS", "DOU": "MS", "CMG": "MS",
	}

	for _, reg := range registros {
		var uf string

		// Tentar IATA do destino
		if reg.DestinoRoteiroAereo != "" {
			iata := strings.ToUpper(strings.TrimSpace(reg.DestinoRoteiroAereo))
			if ufEncontrada, ok := iataParaUF[iata]; ok {
				uf = ufEncontrada
			}
		}

		// Se não encontrou, tentar origem
		if uf == "" && reg.OrigemRoteiroAereo != "" {
			iata := strings.ToUpper(strings.TrimSpace(reg.OrigemRoteiroAereo))
			if ufEncontrada, ok := iataParaUF[iata]; ok {
				uf = ufEncontrada
			}
		}

		if uf == "" {
			continue
		}

		valor := parseFloat(reg.TotalCliente)

		dados := ufs[uf]
		dados.Valor += valor
		dados.Transacoes++
		ufs[uf] = dados
	}

	return ufs
}

// calcularTopRotas calcula top rotas aéreas
func (p *DataProcessor) calcularTopRotas(registros []wintour.RegistroWintour, limit int) []models.Rota {
	rotasMap := make(map[string]*models.Rota)
	var totalGeral float64

	for _, reg := range registros {
		origem := strings.TrimSpace(reg.OrigemRoteiroAereo)
		destino := strings.TrimSpace(reg.DestinoRoteiroAereo)

		if origem == "" || destino == "" {
			continue
		}

		chave := origem + " → " + destino
		valor := parseFloat(reg.BestFareDisp)
		if valor == 0 {
			valor = parseFloat(reg.TotalCliente)
		}

		totalGeral += valor

		if rotasMap[chave] == nil {
			rotasMap[chave] = &models.Rota{
				Nome:    chave,
				Origem:  origem,
				Destino: destino,
			}
		}

		rotasMap[chave].Valor += valor
		rotasMap[chave].Transacoes++
	}

	// Converter para slice
	var rotas []models.Rota
	for _, rota := range rotasMap {
		if rota.Transacoes > 0 {
			rota.ValorMedio = rota.Valor / float64(rota.Transacoes)
		}

		if totalGeral > 0 {
			rota.Percentual = (rota.Valor / totalGeral) * 100
		}

		rotas = append(rotas, *rota)
	}

	// Ordenar por valor
	sort.Slice(rotas, func(i, j int) bool {
		return rotas[i].Valor > rotas[j].Valor
	})

	// Limitar
	if len(rotas) > limit {
		rotas = rotas[:limit]
	}

	return rotas
}

// calcularDiariaPorDiaSemana calcula valor médio por dia da semana (CARRO)
func (p *DataProcessor) calcularDiariaPorDiaSemana(registros []wintour.RegistroWintour) []models.DiariaSemana {
	diasSemana := []string{
		"Domingo", "Segunda", "Terça", "Quarta",
		"Quinta", "Sexta", "Sábado",
	}

	valores := make(map[int][]float64)

	for _, reg := range registros {
		dataStr := reg.DataInicioServ
		if dataStr == "" {
			continue
		}

		data, err := parseDataBR(dataStr)
		if err != nil {
			continue
		}

		diaSemana := int(data.Weekday())
		valor := parseFloat(reg.TotalCliente)

		if valor > 0 {
			valores[diaSemana] = append(valores[diaSemana], valor)
		}
	}

	// Calcular médias
	var resultado []models.DiariaSemana
	for i := 0; i < 7; i++ {
		vals := valores[i]
		media := float64(0)

		if len(vals) > 0 {
			soma := float64(0)
			for _, v := range vals {
				soma += v
			}
			media = soma / float64(len(vals))
		}

		resultado = append(resultado, models.DiariaSemana{
			DiaSemana:  diasSemana[i],
			ValorMedio: media,
			Quantidade: len(vals),
		})
	}

	return resultado
}

// calcularDistribuicaoAntecedencia calcula distribuição por faixas de antecedência (CARRO)
func (p *DataProcessor) calcularDistribuicaoAntecedencia(registros []wintour.RegistroWintour) []models.FaixaAntecedencia {
	faixas := []struct {
		nome  string
		min   int
		max   int
		count int
		valor float64
	}{
		{"0-3 dias", 0, 3, 0, 0},
		{"4-7 dias", 4, 7, 0, 0},
		{"8-15 dias", 8, 15, 0, 0},
		{"16-30 dias", 16, 30, 0, 0},
		{"30+ dias", 31, 999, 0, 0},
	}

	for _, reg := range registros {
		antecedenciaStr := reg.DiasAntecedencia
		if antecedenciaStr == "" {
			continue
		}

		dias, err := strconv.Atoi(strings.TrimSpace(antecedenciaStr))
		if err != nil {
			continue
		}

		valor := parseFloat(reg.TotalCliente)

		// Encontrar faixa
		for i := range faixas {
			if dias >= faixas[i].min && dias <= faixas[i].max {
				faixas[i].count++
				faixas[i].valor += valor
				break
			}
		}
	}

	// Converter para resultado
	var resultado []models.FaixaAntecedencia
	for _, f := range faixas {
		media := float64(0)
		if f.count > 0 {
			media = f.valor / float64(f.count)
		}

		resultado = append(resultado, models.FaixaAntecedencia{
			Faixa:      f.nome,
			Quantidade: f.count,
			ValorTotal: f.valor,
			ValorMedio: media,
		})
	}

	return resultado
}

// calcularTotalDiarias calcula total de diárias (CARRO)
func (p *DataProcessor) calcularTotalDiarias(registros []wintour.RegistroWintour) int {
	totalDiarias := 0

	for _, reg := range registros {
		inicioStr := reg.DataInicioServ
		fimStr := reg.DataFimServ

		if inicioStr == "" || fimStr == "" {
			totalDiarias++ // Contar como 1 diária
			continue
		}

		inicio, err1 := parseDataBR(inicioStr)
		fim, err2 := parseDataBR(fimStr)

		if err1 != nil || err2 != nil {
			totalDiarias++
			continue
		}

		// Calcular diferença em dias
		diffDays := int(fim.Sub(inicio).Hours() / 24)

		if diffDays == 0 {
			totalDiarias++
		} else {
			totalDiarias += (diffDays + 1)
		}
	}

	return totalDiarias
}

// calcularPeriodo calcula período (data início e fim)
func (p *DataProcessor) calcularPeriodo(registros []wintour.RegistroWintour) models.Periodo {
	var datas []time.Time

	for _, reg := range registros {
		dataStr := reg.DataLCT
		if dataStr == "" {
			dataStr = reg.DataVenda
		}

		if dataStr == "" {
			continue
		}

		data, err := parseDataBR(dataStr)
		if err != nil {
			continue
		}

		datas = append(datas, data)
	}

	if len(datas) == 0 {
		return models.Periodo{}
	}

	// Encontrar menor e maior data
	sort.Slice(datas, func(i, j int) bool {
		return datas[i].Before(datas[j])
	})

	return models.Periodo{
		Inicio: datas[0].Format("2006-01-02"),
		Fim:    datas[len(datas)-1].Format("2006-01-02"),
	}
}

// Funções auxiliares

func parseFloat(s string) float64 {
	s = strings.TrimSpace(s)
	s = strings.Replace(s, ",", ".", -1)

	valor, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0
	}
	return valor
}

func parseDataBR(dataStr string) (time.Time, error) {
	return time.Parse("02/01/2006", dataStr)
}

func formatarMesAno(data time.Time) string {
	meses := []string{
		"Janeiro", "Fevereiro", "Março", "Abril", "Maio", "Junho",
		"Julho", "Agosto", "Setembro", "Outubro", "Novembro", "Dezembro",
	}

	mes := meses[data.Month()-1]
	ano := data.Year()

	return mes + " " + strconv.Itoa(ano)
}