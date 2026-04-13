package wintour

import (
	"log"
	"strings"
)

// produtosPorCategoria mapeia o nome da categoria para os possíveis valores de COD_PRODUTO
// retornados pelo WebService.
//
// ATENÇÃO: Os valores exatos dependem da configuração do Wintour do cliente.
// Para verificar os valores reais, consulte os XMLs salvos em /tmp/wintour_rotina_*.xml
// após a primeira requisição bem-sucedida e ajuste este mapa conforme necessário.
var produtosPorCategoria = map[string][]string{
	"aereo":      {"AE", "AEREO", "AIR", "PASSAGEM", "AÉREO", "TKT", "TICKET"},
	"hotel":      {"HT", "HOTEL", "HTL"},
	"carro":      {"CR", "CA", "CARRO", "VEICULO", "LOC", "AUTOMOVEL", "AUTOMÓVEL", "CAR"},
	"rodoviario": {"RO", "ROD", "RODOVIARIO", "RODOVIÁRIO", "ONIBUS", "ÔNIBUS", "BUS"},
}

// FiltrarPorGrupos filtra registros pelo campo CTA_CLIENTE (tag de grupo do cliente).
func FiltrarPorGrupos(registros []RegistroWintour, tagsPermitidas []string) []RegistroWintour {
	if len(tagsPermitidas) == 0 {
		return registros
	}

	// Tags especiais que significam "sem filtro" — aceita todos os registros
	tagsMap := make(map[string]bool)
	for _, tag := range tagsPermitidas {
		normalized := strings.ToUpper(strings.TrimSpace(tag))
		tagsMap[normalized] = true

		// Se qualquer tag for especial, retorna todos sem filtrar
		if normalized == "TODOS" || normalized == "ALL" || normalized == "*" {
			log.Printf("🔍 Tag especial '%s' detectada — pulando filtro de grupos", tag)
			return registros
		}
	}

	var filtrados []RegistroWintour
	tagsEncontradas := make(map[string]int)

	for _, reg := range registros {
		ctaCliente := strings.ToUpper(strings.TrimSpace(reg.CTACliente))
		tagsEncontradas[ctaCliente]++

		if tagsMap[ctaCliente] {
			filtrados = append(filtrados, reg)
		}
	}

	log.Printf("🔍 Filtro por grupos — permitidas: %v | encontradas: %v | aceitos: %d/%d",
		tagsPermitidas, tagsEncontradas, len(filtrados), len(registros))

	return filtrados
}

// FiltrarPorCategoria filtra registros pelo campo COD_PRODUTO conforme a categoria solicitada.
// C5: filtro reativado com mapeamento por palavras-chave em COD_PRODUTO.
func FiltrarPorCategoria(registros []RegistroWintour, categoria string) []RegistroWintour {
	if categoria == "" {
		return registros
	}

	palavras, ok := produtosPorCategoria[strings.ToLower(categoria)]
	if !ok {
		log.Printf("⚠️  Categoria desconhecida '%s' — retornando todos os %d registros sem filtro de produto", categoria, len(registros))
		return registros
	}

	var filtrados []RegistroWintour
	for _, reg := range registros {
		produto := strings.ToUpper(strings.TrimSpace(reg.Produto))
		for _, palavra := range palavras {
			if strings.Contains(produto, strings.ToUpper(palavra)) {
				filtrados = append(filtrados, reg)
				break
			}
		}
	}

	log.Printf("🔍 Filtro por categoria '%s': %d de %d registros aceitos", categoria, len(filtrados), len(registros))

	// Se nenhum registro foi aceito, logamos os produtos encontrados para facilitar diagnóstico
	if len(filtrados) == 0 && len(registros) > 0 {
		produtosEncontrados := make(map[string]int)
		for _, reg := range registros {
			produtosEncontrados[strings.TrimSpace(reg.Produto)]++
		}
		log.Printf("⚠️  Nenhum registro correspondeu à categoria '%s'. COD_PRODUTO encontrados: %v", categoria, produtosEncontrados)
		log.Printf("   → Verifique e ajuste 'produtosPorCategoria' em parser.go com os valores acima.")
	}

	return filtrados
}

// FiltrarPorGruposECategoria aplica filtro de grupos e de categoria em sequência.
func FiltrarPorGruposECategoria(registros []RegistroWintour, tagsPermitidas []string, categoria string) []RegistroWintour {
	log.Printf("🔍 Iniciando filtros — registros iniciais: %d", len(registros))

	porGrupo := FiltrarPorGrupos(registros, tagsPermitidas)
	final := FiltrarPorCategoria(porGrupo, categoria)

	log.Printf("✅ Filtros aplicados — registros finais: %d", len(final))
	return final
}
