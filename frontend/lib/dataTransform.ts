// lib/dataTransform.ts
// Transforma dados do backend (snake_case) para frontend (camelCase)

// transformSummaryData: converte a resposta de GET /api/summary
// Shape do backend: { aereo: { kpis: { custo_total, ... }, evolucao_mensal: [...] }, ... }
export function transformSummaryData(backendData: any) {
  if (!backendData) return null;

  const transformCategoria = (cat: any) => {
    if (!cat) return { kpis: {}, evolucaoMensal: [], totalTransacoes: 0 };
    return {
      kpis: {
        custoTotal:    cat.kpis?.custo_total    || 0,
        custoMedio:    cat.kpis?.custo_medio    || 0,
        transacoes:    cat.kpis?.transacoes     || 0,
        passageiros:   cat.kpis?.passageiros    || 0,
        totalTaxas:    cat.kpis?.total_taxas    || 0,
        tarifaMedia:   cat.kpis?.tarifa_media   || 0,
        economia:      cat.kpis?.economia       || 0,
        economiaMedia: cat.kpis?.economia_media || 0,
        totalDiarias:  cat.kpis?.total_diarias  || 0,
      },
      evolucaoMensal: (cat.evolucao_mensal || []).map((item: any) => ({
        mes: item.mes,
        valor: item.valor,
      })),
      totalTransacoes: cat.total_transacoes || 0,
    };
  };

  return {
    aereo:      transformCategoria(backendData.aereo),
    hotel:      transformCategoria(backendData.hotel),
    carro:      transformCategoria(backendData.carro),
    rodoviario: transformCategoria(backendData.rodoviario),
  };
}

export function transformBackendData(backendData: any) {
  if (!backendData) return null;

  return {
    categoria: backendData.categoria,
    kpis: {
      custoTotal: backendData.kpis.custo_total || 0,
      custoMedio: backendData.kpis.custo_medio || 0,
      transacoes: backendData.kpis.transacoes || 0,
      passageiros: backendData.kpis.passageiros || 0,
      totalTaxas: backendData.kpis.total_taxas || 0,
      tarifaMedia: backendData.kpis.tarifa_media || 0,
      economia: backendData.kpis.economia || 0,
      economiaMedia: backendData.kpis.economia_media || 0,
    },
    evolucaoMensal: (backendData.evolucao_mensal || []).map((item: any) => ({
      mes: item.mes,
      valor: item.valor
    })),
    topEmpresas: (backendData.top_empresas || []).map((item: any) => ({
      nome: item.nome,
      valor: item.valor,
      percentual: item.percentual
    })),
    topCidades: (backendData.top_cidades || []).map((item: any) => ({
      nome: item.nome,
      valor: item.valor,
      percentual: item.percentual
    })),
    topRotas: (backendData.top_rotas || []).map((item: any) => ({
      nome: item.nome,
      origem: item.origem,
      destino: item.destino,
      valor: item.valor,
      transacoes: item.transacoes,
      valorMedio: item.valor_medio,
      percentual: item.percentual
    })),
    // ✅ CORRIGIDO: Mapear campos do backend
    topCentroCustos: (backendData.top_centro_custos || []).map((item: any) => ({
      nome: item.nome,
      valor: item.valor,
      percentual: item.percentual
    })),
    topPassageiros: (backendData.top_passageiros || []).map((item: any) => ({
      nome: item.nome,
      valor: item.valor,
      percentual: item.percentual
    })),
    topClientes: (backendData.top_clientes || []).map((item: any) => ({
      nome: item.nome,
      valor: item.valor,
      percentual: item.percentual
    })),
    dadosPorUF: backendData.dados_por_uf || {},
    totalTransacoes: backendData.total_transacoes || 0
  };
}