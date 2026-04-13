package models

// DashboardData estrutura completa do dashboard
type DashboardData struct {
	Categoria                string              `json:"categoria"`
	KPIs                     KPIs                `json:"kpis"`
	EvolucaoMensal           []EvolucaoMensal    `json:"evolucao_mensal"`
	TopEmpresas              []TopItem           `json:"top_empresas"`
	TopCidades               []TopItem           `json:"top_cidades"`
	TopCentroCustos          []TopItem           `json:"top_centro_custos"`
	TopPassageiros           []TopItem           `json:"top_passageiros"`
	TopClientes              []TopItem           `json:"top_clientes"`
	DadosPorUF               map[string]DadosUF  `json:"dados_por_uf"`
	TopRotas                 []Rota              `json:"top_rotas,omitempty"` // Apenas aéreo
	DiariaPorDiaSemana       []DiariaSemana      `json:"diaria_por_dia_semana,omitempty"` // Apenas carro
	DistribuicaoAntecedencia []FaixaAntecedencia `json:"distribuicao_antecedencia,omitempty"` // Apenas carro
	TotalTransacoes          int                 `json:"total_transacoes"`
	Periodo                  Periodo             `json:"periodo"`
}

// KPIs métricas principais
type KPIs struct {
	CustoTotal    float64 `json:"custo_total"`
	CustoMedio    float64 `json:"custo_medio"`
	Transacoes    int     `json:"transacoes"`
	Passageiros   int     `json:"passageiros"`
	TotalTaxas    float64 `json:"total_taxas"`
	TarifaMedia   float64 `json:"tarifa_media"`
	Economia      float64 `json:"economia"`
	EconomiaMedia float64 `json:"economia_media"`
	// Campos específicos para carro
	TotalDiarias int     `json:"total_diarias,omitempty"`
	DiariaMeida  float64 `json:"diaria_media,omitempty"`
}

// EvolucaoMensal dados de evolução temporal
type EvolucaoMensal struct {
	Mes   string  `json:"mes"`
	Valor float64 `json:"valor"`
}

// TopItem item de ranking
type TopItem struct {
	Nome       string  `json:"nome"`
	Valor      float64 `json:"valor"`
	Percentual float64 `json:"percentual"`
}

// DadosUF dados por estado
type DadosUF struct {
	Valor      float64 `json:"valor"`
	Transacoes int     `json:"transacoes"`
}

// Rota dados de rota aérea
type Rota struct {
	Nome       string  `json:"nome"`
	Origem     string  `json:"origem"`
	Destino    string  `json:"destino"`
	Valor      float64 `json:"valor"`
	ValorMedio float64 `json:"valor_medio"`
	Transacoes int     `json:"transacoes"`
	Percentual float64 `json:"percentual"`
}

// Periodo período dos dados
type Periodo struct {
	Inicio string `json:"inicio"` // formato: YYYY-MM-DD
	Fim    string `json:"fim"`
}

// DiariaSemana valor médio por dia da semana (carro)
type DiariaSemana struct {
	DiaSemana  string  `json:"dia_semana"`
	ValorMedio float64 `json:"valor_medio"`
	Quantidade int     `json:"quantidade"`
}

// FaixaAntecedencia distribuição por antecedência (carro)
type FaixaAntecedencia struct {
	Faixa      string  `json:"faixa"`
	Quantidade int     `json:"quantidade"`
	ValorTotal float64 `json:"valor_total"`
	ValorMedio float64 `json:"valor_medio"`
}