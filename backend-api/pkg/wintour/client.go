package wintour

import (
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"time"

	"golang.org/x/text/encoding/charmap"
	"golang.org/x/text/transform"
)

const (
	BaseURL = "https://www.digirotas.com/ws_app"
	Timeout = 30 * time.Second
)

type Client struct {
	Usuario    string
	Senha      string
	IDE        string
	PIN        string
	Sessao     string
	httpClient *http.Client
}

func NewClient(usuario, senha, ide, pin string) *Client {
	return &Client{
		Usuario: usuario,
		Senha:   senha,
		IDE:     ide,
		PIN:     pin,
		httpClient: &http.Client{
			Timeout: Timeout,
		},
	}
}

func decodeISO8859_1(data []byte) ([]byte, error) {
	decoder := charmap.ISO8859_1.NewDecoder()
	reader := transform.NewReader(bytes.NewReader(data), decoder)
	return io.ReadAll(reader)
}

func removeEncodingDeclaration(data []byte) []byte {
	re := regexp.MustCompile(`<\?xml([^>]*?)encoding="[^"]*"([^>]*?)\?>`)
	return re.ReplaceAll(data, []byte(`<?xml$1$2?>`))
}

// Login realiza autenticação e armazena a sessão em c.Sessao.
// C6: usa url.Values para encoding correto de caracteres especiais.
func (c *Client) Login() error {
	params := url.Values{}
	params.Set("login", c.Usuario)
	params.Set("senha", c.Senha)
	params.Set("ide", c.IDE)
	params.Set("pin", c.PIN)

	loginURL := fmt.Sprintf("%s/login?%s", BaseURL, params.Encode())

	resp, err := c.httpClient.Get(loginURL)
	if err != nil {
		return fmt.Errorf("erro na requisição de login: %w", err)
	}
	defer resp.Body.Close()

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("erro ao ler resposta: %w", err)
	}

	bodyUTF8, err := decodeISO8859_1(bodyBytes)
	if err != nil {
		return fmt.Errorf("erro ao decodificar ISO-8859-1: %w", err)
	}

	bodyUTF8 = removeEncodingDeclaration(bodyUTF8)

	var loginResp LoginResponse
	if err := xml.Unmarshal(bodyUTF8, &loginResp); err != nil {
		return fmt.Errorf("erro ao parsear XML de login: %w", err)
	}

	if loginResp.Erro != "" {
		return fmt.Errorf("erro do servidor: %s", loginResp.Erro)
	}

	if loginResp.Sessao == "" {
		return errors.New("sessão vazia retornada pelo servidor")
	}

	c.Sessao = loginResp.Sessao
	return nil
}

// fazerRequisicao executa uma chamada ao WebService de forma sequencial.
// A API exige que cada chamada aguarde a resposta anterior — o cliente HTTP
// síncrono do Go já garante isso, sem necessidade de sleep adicional.
func (c *Client) fazerRequisicao(metodo string, params map[string]string) ([]byte, error) {
	if c.Sessao == "" {
		return nil, errors.New("necessário fazer login primeiro")
	}

	urlParams := url.Values{}
	urlParams.Set("sessao", c.Sessao)
	for k, v := range params {
		urlParams.Set(k, v)
	}

	fullURL := fmt.Sprintf("%s/%s?%s", BaseURL, metodo, urlParams.Encode())

	resp, err := c.httpClient.Get(fullURL)
	if err != nil {
		return nil, fmt.Errorf("erro na requisição: %w", err)
	}
	defer resp.Body.Close()

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("erro ao ler resposta: %w", err)
	}

	bodyUTF8, err := decodeISO8859_1(bodyBytes)
	if err != nil {
		return nil, fmt.Errorf("erro ao decodificar: %w", err)
	}

	bodyUTF8 = removeEncodingDeclaration(bodyUTF8)

	return bodyUTF8, nil
}

// ListarRotinasExportacao lista as rotinas disponíveis no WebService.
func (c *Client) ListarRotinasExportacao() ([]RotinaExportacao, error) {
	body, err := c.fazerRequisicao("ws_GetRotinasExportacao", map[string]string{})
	if err != nil {
		return nil, err
	}

	var lista ListaRotinas
	if err := xml.Unmarshal(body, &lista); err != nil {
		return nil, fmt.Errorf("erro ao parsear XML: %w", err)
	}

	return lista.Items, nil
}

// ObterQuantidadeBlocos retorna quantos blocos existem para exportação de uma tabela.
// Uso: apenas para exportação de cadastros grandes (não Mapa de Produção).
// Para Mapa de Produção, o retorno é sempre 1 — use item=1 direto em ExportarTabela.
func (c *Client) ObterQuantidadeBlocos(codigoTabela string, params *ParametrosExportacao) (int, error) {
	reqParams := map[string]string{
		"codigo": codigoTabela,
	}

	if params != nil {
		reqParams["params"] = params.ToJSON()
	}

	body, err := c.fazerRequisicao("ws_GetQtdItensTabela", reqParams)
	if err != nil {
		return 0, err
	}

	var qtd QuantidadeItens
	if err := xml.Unmarshal(body, &qtd); err != nil {
		return 0, fmt.Errorf("erro ao parsear XML: %w", err)
	}

	if qtd.Erro != "" {
		return 0, fmt.Errorf("erro do servidor: %s", qtd.Erro)
	}

	return qtd.QtdItens, nil
}

// ExportarTabela busca um bloco de dados do WebService.
// Para Mapa de Produção, sempre use item=1.
func (c *Client) ExportarTabela(codigoTabela string, item int, params *ParametrosExportacao) ([]byte, error) {
	reqParams := map[string]string{
		"codigo": codigoTabela,
		"item":   fmt.Sprintf("%d", item),
	}

	if params != nil {
		reqParams["params"] = params.ToJSON()
	}

	return c.fazerRequisicao("ws_GetTabela", reqParams)
}

// Exportar3Rotinas busca as 3 rotinas do Mapa de Produção e mescla os registros por posição.
//
// C1: chama ExportarTabela diretamente com item=1, sem ws_GetQtdItensTabela.
//
// As 3 rotinas retornam o MESMO conjunto de registros na MESMA ordem, cada uma
// com colunas diferentes (rotina 1 = identificadores, rotina 2 = rotas/ccusto,
// rotina 3 = valores financeiros). O Wintour não repete ID_VS nas rotinas 2 e 3,
// portanto a mesclagem correta é por índice (posição), não por chave.
func (c *Client) Exportar3Rotinas(params *ParametrosExportacao) (*DadosCombinados, error) {
	rotinas := []string{
		"11850691", // colunas: identificadores (ID_VS, COD_PRODUTO, NOME_FANTASIA_CIA, PAX12...)
		"11850696", // colunas: rotas aéreas, centro de custo, motivo de viagem
		"11850683", // colunas: financeiro (BRUTO_CLI, BEST_FARE_DISP, TARIFA_Y, TOTAL_FEE...)
	}

	// Coletar os itens de cada rotina separadamente
	var tabelasPorRotina [][]RegistroWintour

	for idx, codigoRotina := range rotinas {
		log.Printf("📥 Exportando rotina %d/%d (código: %s)", idx+1, len(rotinas), codigoRotina)

		xmlBody, err := c.ExportarTabela(codigoRotina, 1, params)
		if err != nil {
			return nil, fmt.Errorf("erro ao exportar rotina %s: %w", codigoRotina, err)
		}

		// Salvar XML para debug
		filename := fmt.Sprintf("/tmp/wintour_rotina_%s.xml", codigoRotina)
		if err := os.WriteFile(filename, xmlBody, 0644); err != nil {
			log.Printf("⚠️  Erro ao salvar XML de debug: %v", err)
		}

		var tabela TabelaExportacao
		if err := xml.Unmarshal(xmlBody, &tabela); err != nil {
			return nil, fmt.Errorf("erro ao parsear XML rotina %s: %w", codigoRotina, err)
		}

		if tabela.Erro != "" {
			return nil, fmt.Errorf("erro do servidor na rotina %s: %s", codigoRotina, tabela.Erro)
		}

		log.Printf("✅ Rotina %s retornou %d registros", codigoRotina, len(tabela.Items))
		tabelasPorRotina = append(tabelasPorRotina, tabela.Items)
	}

	// A rotina base é a primeira (tem ID_VS e informações de identificação)
	if len(tabelasPorRotina) == 0 || len(tabelasPorRotina[0]) == 0 {
		return &DadosCombinados{Registros: nil, Total: 0}, nil
	}

	base := tabelasPorRotina[0]
	registrosCombinados := make([]RegistroWintour, len(base))
	for i, reg := range base {
		registrosCombinados[i] = reg
	}

	// Mesclar rotinas 2 e 3 por índice (mesma posição = mesmo registro)
	for r := 1; r < len(tabelasPorRotina); r++ {
		for i := range registrosCombinados {
			if i >= len(tabelasPorRotina[r]) {
				break
			}
			mesclarRegistros(&registrosCombinados[i], &tabelasPorRotina[r][i])
		}
	}

	log.Printf("✅ Total de registros após mesclagem por posição: %d", len(registrosCombinados))

	if len(registrosCombinados) > 0 {
		reg := registrosCombinados[0]
		log.Printf("   📋 Amostra após mesclagem:")
		log.Printf("      IDVS: '%s' | Produto: '%s' | TotalCliente(BRUTO_CLI): '%s'",
			reg.IDVS, reg.Produto, reg.TotalCliente)
		log.Printf("      BestFareDisp: '%s' | TotalFee: '%s' | NomeFantasiaCia: '%s'",
			reg.BestFareDisp, reg.TotalFee, reg.NomeFantasiaCia)
	}

	return &DadosCombinados{
		Registros: registrosCombinados,
		Total:     len(registrosCombinados),
	}, nil
}

func mesclarRegistros(dst, src *RegistroWintour) {
	if dst.VendaNum == "" && src.VendaNum != "" {
		dst.VendaNum = src.VendaNum
	}
	if dst.Produto == "" && src.Produto != "" {
		dst.Produto = src.Produto
	}
	if dst.CTACliente == "" && src.CTACliente != "" {
		dst.CTACliente = src.CTACliente
	}
	if dst.DataLCT == "" && src.DataLCT != "" {
		dst.DataLCT = src.DataLCT
	}
	if dst.DataVenda == "" && src.DataVenda != "" {
		dst.DataVenda = src.DataVenda
	}
	if dst.TotalCliente == "" && src.TotalCliente != "" {
		dst.TotalCliente = src.TotalCliente
	}
	if dst.BestFareDisp == "" && src.BestFareDisp != "" {
		dst.BestFareDisp = src.BestFareDisp
	}
	if dst.FullFare == "" && src.FullFare != "" {
		dst.FullFare = src.FullFare
	}
	if dst.TotalFee == "" && src.TotalFee != "" {
		dst.TotalFee = src.TotalFee
	}
	if dst.NomeFantasiaCia == "" && src.NomeFantasiaCia != "" {
		dst.NomeFantasiaCia = src.NomeFantasiaCia
	}
	if dst.CidadeCia == "" && src.CidadeCia != "" {
		dst.CidadeCia = src.CidadeCia
	}
	if dst.Pax == "" && src.Pax != "" {
		dst.Pax = src.Pax
	}
	if dst.PAX12 == "" && src.PAX12 != "" {
		dst.PAX12 = src.PAX12
	}
	if dst.OrigemRoteiroAereo == "" && src.OrigemRoteiroAereo != "" {
		dst.OrigemRoteiroAereo = src.OrigemRoteiroAereo
	}
	if dst.DestinoRoteiroAereo == "" && src.DestinoRoteiroAereo != "" {
		dst.DestinoRoteiroAereo = src.DestinoRoteiroAereo
	}
	if dst.Solicitante == "" && src.Solicitante != "" {
		dst.Solicitante = src.Solicitante
	}
	if dst.CodCliente == "" && src.CodCliente != "" {
		dst.CodCliente = src.CodCliente
	}
	if dst.CodCCustoCliente == "" && src.CodCCustoCliente != "" {
		dst.CodCCustoCliente = src.CodCCustoCliente
	}
	if dst.DiasAntecedencia == "" && src.DiasAntecedencia != "" {
		dst.DiasAntecedencia = src.DiasAntecedencia
	}
	if dst.DataInicioServ == "" && src.DataInicioServ != "" {
		dst.DataInicioServ = src.DataInicioServ
	}
	if dst.DataFimServ == "" && src.DataFimServ != "" {
		dst.DataFimServ = src.DataFimServ
	}
}
