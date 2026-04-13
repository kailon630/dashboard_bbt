package wintour

import "encoding/json"

// LoginResponse resposta de login
type LoginResponse struct {
	Sessao string `xml:"SESSAO"`
	Erro   string `xml:"ERRO"`
}

// RotinaExportacao rotina disponível retornada por ws_GetRotinasExportacao.
// C7: campos corrigidos para refletir o XML real da API.
type RotinaExportacao struct {
	Rotina string `xml:"ROTINA"`
	Codigo string `xml:"CODIGO"`
	Tabela string `xml:"TABELA"`
}

// ListaRotinas lista de rotinas
type ListaRotinas struct {
	Items []RotinaExportacao `xml:"ITEM"`
}

// QuantidadeItens quantidade de blocos
type QuantidadeItens struct {
	QtdItens int    `xml:"QTD_ITENS"`
	Erro     string `xml:"ERRO"`
}

// RegistroWintour registro individual retornado pelo ws_GetTabela
type RegistroWintour struct {
	IDVS       string `xml:"ID_VS"`
	IDPA       string `xml:"ID_PA"`
	VendaNum   string `xml:"VENDA_NUM"`
	Produto    string `xml:"COD_PRODUTO"`
	CTACliente string `xml:"CTA_CLIENTE"`

	// Datas
	DataLCT        string `xml:"DATA_LCT"`
	DataVenda      string `xml:"DATA_VENDA"`
	DataEmb        string `xml:"DATA_EMB"`
	DataInicioServ string `xml:"DT_INICIO_SERVICOS"`
	DataFimServ    string `xml:"DT_FIM_SERVICOS"`

	// Financeiro
	TotalCliente string `xml:"BRUTO_CLI"`
	BestFareDisp string `xml:"BEST_FARE_DISP"`
	FullFare     string `xml:"TARIFA_Y"`
	TotalFee     string `xml:"TOTAL_FEE"`
	BrutoCliente string `xml:"SUM_VL_TI_BRUTO"`

	// Empresa
	NomeFantasiaCia string `xml:"NOME_FANTASIA_CIA"`
	CidadeCia       string `xml:"CIDADE_CIA"`
	CodCia          string `xml:"COD_CIA"`

	// Passageiro
	Pax              string `xml:"PAX"`
	PAX12            string `xml:"PAX12"`
	Solicitante      string `xml:"SOLICITANTE"`
	CodCliente       string `xml:"COD_CLIENTE"`
	CodCCustoCliente string `xml:"COD_CCUSTO_CLIENTE"`

	// Rotas
	OrigemRoteiroAereo  string `xml:"ORIGEM_ROT_AEREO"`
	DestinoRoteiroAereo string `xml:"DESTINO_ROT_AEREO"`
	TrechoAereo         string `xml:"TRECHO_AEREO"`

	// Outros
	TipoDRI          string `xml:"TIPO_DRI"`
	DiasAntecedencia string `xml:"DIAS_ANTECEDENCIA_STR"`
	Localizador      string `xml:"RLOC"`
	Status           string `xml:"STATUS"`
}

// TabelaExportacao tabela de dados
type TabelaExportacao struct {
	Items []RegistroWintour `xml:"ITEM"`
	Erro  string            `xml:"ERRO"`
}

// DadosCombinados resultado final mesclado das 3 rotinas
type DadosCombinados struct {
	Registros []RegistroWintour
	Total     int
}

// ParametrosExportacao parâmetros para filtro de data no ws_GetTabela.
// C3: usar DT_INPUT (data real de inserção) em vez de DATA_LCT (campo editável pelo usuário).
// Valores disponíveis: DT_INPUT (recomendado), DATA_LCT, DATA_EMB, DATA_VIA, DATA_RET
type ParametrosExportacao struct {
	TipoData string `json:"TIPO_DATA"` // DT_INPUT (recomendado)
	Dia      string `json:"DIA"`       // formato DD/MM/YYYY
}

// ToJSON serializa os parâmetros para o formato esperado pelo WebService.
func (p *ParametrosExportacao) ToJSON() string {
	b, _ := json.Marshal(p)
	return string(b)
}
