// hooks/useFilteredData.ts
'use client';

import { useFilters } from '@/contexts/FilterContext';
import { useMemo } from 'react';

export function useFilteredData(data: any) {
  const { periodo, cliente } = useFilters();

  return useMemo(() => {
    if (!data || !data.transacoesDetalhadas) return data;

    let transacoesFiltradas = [...data.transacoesDetalhadas];

    // Filtrar por período
    if (periodo !== 'Todos') {
      transacoesFiltradas = transacoesFiltradas.filter(t => {
        const dataVenda = t['Data Venda'];
        if (!dataVenda) return false;

        try {
          let date;
          if (typeof dataVenda === 'number') {
            date = new Date((dataVenda - 25569) * 86400 * 1000);
          } else {
            date = new Date(dataVenda);
          }

          if (isNaN(date.getTime())) return false;

          const mes = date.toLocaleString('pt-BR', { month: 'long' });
          const ano = date.getFullYear();
          const mesAno = `${mes.charAt(0).toUpperCase() + mes.slice(1)} ${ano}`;

          return mesAno === periodo;
        } catch (e) {
          return false;
        }
      });
    }

    // Filtrar por cliente
    if (cliente !== 'Todos') {
      transacoesFiltradas = transacoesFiltradas.filter(t => {
        return t['Cod. Cliente'] === cliente;
      });
    }

    // Recalcular TUDO baseado nas transações filtradas
    return recalcularDados(data.categoria, transacoesFiltradas);
  }, [data, periodo, cliente]);
}

// Função auxiliar para recalcular dados
function recalcularDados(categoria: string, transacoes: any[]) {
  // KPIs
  const valores = transacoes.map(t => parseFloat(t['Total Cliente']) || 0).filter(v => v > 0);
  const custoTotal = valores.reduce((sum, v) => sum + v, 0);
  const qtTransacoes = transacoes.length;
  const passageirosUnicos = new Set(transacoes.map(t => t['Pax']).filter(p => p)).size;

  // Economia
  let totalEconomia = 0;
  transacoes.forEach(t => {
    const fullFare = parseFloat(t['Full Fare']) || 0;
    const bestFareDisp = parseFloat(t['Best Fare Disp.']) || 0;
    const economia = fullFare - bestFareDisp;
    if (economia > 0) totalEconomia += economia;
  });

  // Taxas (aéreo)
  const totalTaxas = transacoes.map(t => parseFloat(t['Total Fee']) || 0).reduce((sum, v) => sum + v, 0);

  // Diárias (carro)
  let totalDiarias = 0;
  transacoes.forEach(t => {
    const inicio = t['Dt. Início Serviços'];
    const fim = t['Dt. Fim Serviços'];
    if (inicio && fim) {
      try {
        let dateInicio = typeof inicio === 'number' ? new Date((inicio - 25569) * 86400 * 1000) : new Date(inicio);
        let dateFim = typeof fim === 'number' ? new Date((fim - 25569) * 86400 * 1000) : new Date(fim);
        if (!isNaN(dateInicio.getTime()) && !isNaN(dateFim.getTime())) {
          const diffDays = Math.ceil(Math.abs(dateFim.getTime() - dateInicio.getTime()) / (1000 * 60 * 60 * 24));
          totalDiarias += (diffDays === 0 ? 1 : diffDays + 1);
        }
      } catch (e) {
        totalDiarias += 1;
      }
    } else {
      totalDiarias += 1;
    }
  });

  const kpis = {
    custoTotal,
    custoMedio: qtTransacoes > 0 ? custoTotal / qtTransacoes : 0,
    transacoes: qtTransacoes,
    passageiros: passageirosUnicos,
    economia: totalEconomia,
    totalTaxas,
    totalDiarias,
  };

  // Top por campo
  const calculateTop = (fieldName: string, limit = 10) => {
    const grupos: any = {};
    let totalGeral = 0;

    transacoes.forEach(t => {
      const chave = t[fieldName];
      if (!chave) return;
      const valor = parseFloat(t['Total Cliente']) || 0;
      totalGeral += valor;
      if (!grupos[chave]) grupos[chave] = 0;
      grupos[chave] += valor;
    });

    return Object.entries(grupos)
      .map(([nome, valor]: [string, any]) => ({
        nome: String(nome),
        valor: valor,
        percentual: totalGeral > 0 ? (valor / totalGeral) * 100 : 0
      }))
      .sort((a, b) => b.valor - a.valor)
      .slice(0, limit);
  };

  // ✅ EVOLUÇÃO MENSAL COM ORDENAÇÃO CRONOLÓGICA
  const meses: any = {};
  transacoes.forEach(t => {
    const dataVenda = t['Data Venda'];
    if (!dataVenda) return;
    try {
      let date;
      if (typeof dataVenda === 'number') {
        date = new Date((dataVenda - 25569) * 86400 * 1000);
      } else {
        date = new Date(dataVenda);
      }
      
      if (isNaN(date.getTime())) return;
      
      const mes = date.toLocaleString('pt-BR', { month: 'long' });
      const ano = date.getFullYear();
      const mesAno = `${mes.charAt(0).toUpperCase() + mes.slice(1)} ${ano}`;
      const valor = parseFloat(t['Total Cliente']) || 0;
      
      if (!meses[mesAno]) meses[mesAno] = 0;
      meses[mesAno] += valor;
    } catch (e) {
      return;
    }
  });

  // ✅ ORDENAR MESES CRONOLOGICAMENTE (mais antigo primeiro)
  const evolucaoMensal = Object.entries(meses)
    .map(([mes, valor]) => ({ mes, valor }))
    .sort((a, b) => {
      const [mesA, anoA] = a.mes.split(' ');
      const [mesB, anoB] = b.mes.split(' ');
      
      const mesesNomes = ['janeiro', 'fevereiro', 'março', 'abril', 'maio', 'junho', 
                    'julho', 'agosto', 'setembro', 'outubro', 'novembro', 'dezembro'];
      
      const dateA = new Date(parseInt(anoA), mesesNomes.indexOf(mesA.toLowerCase()));
      const dateB = new Date(parseInt(anoB), mesesNomes.indexOf(mesB.toLowerCase()));
      
      // Ordem cronológica crescente (Jan, Fev, Mar...)
      return dateA.getTime() - dateB.getTime();
    });

  // ✅ ADICIONAR: Calcular Top Rotas (específico para aéreo)
  let topRotas: any[] = [];
  if (categoria === 'aereo') {
    const rotas: any = {};
    let totalGeral = 0;

    transacoes.forEach(t => {
      const origem = t['Origem roteiro aéreo'];
      const destino = t['Destino roteiro aéreo'];
      
      if (!origem || !destino) return;
      
      const rota = `${origem} → ${destino}`;
      const valor = parseFloat(t['Best Fare Disp.']) || parseFloat(t['Total Cliente']) || 0;
      
      totalGeral += valor;
      
      if (!rotas[rota]) {
        rotas[rota] = {
          origem: origem,
          destino: destino,
          valor: 0,
          transacoes: 0
        };
      }
      
      rotas[rota].valor += valor;
      rotas[rota].transacoes += 1;
    });

    topRotas = Object.entries(rotas)
      .map(([rota, dados]: [string, any]) => ({
        nome: rota,
        origem: dados.origem,
        destino: dados.destino,
        valor: dados.valor,
        transacoes: dados.transacoes,
        percentual: totalGeral > 0 ? (dados.valor / totalGeral) * 100 : 0,
        valorMedio: dados.transacoes > 0 ? dados.valor / dados.transacoes : 0
      }))
      .sort((a, b) => b.valor - a.valor)
      .slice(0, 10);
  }

  // ✅ ADICIONAR: Calcular Dados por UF (para mapa)
  const dadosPorUF: any = {};
  
  // Mapeamento IATA → UF
  const IATA_PARA_UF: any = {
    'GRU': 'SP', 'CGH': 'SP', 'VCP': 'SP', 'SJK': 'SP', 'RAO': 'SP', 'SOD': 'SP',
    'GIG': 'RJ', 'SDU': 'RJ', 'CFB': 'RJ',
    'CNF': 'MG', 'PLU': 'MG', 'UDI': 'MG',
    'POA': 'RS', 'CXJ': 'RS', 'PFB': 'RS',
    'CWB': 'PR', 'LDB': 'PR', 'MGF': 'PR', 'IGU': 'PR',
    'SSA': 'BA', 'IOS': 'BA', 'VDC': 'BA',
    'FLN': 'SC', 'NVT': 'SC', 'JOI': 'SC',
    'GYN': 'GO', 'CKO': 'GO', 'RVD': 'GO',
    'REC': 'PE', 'FEN': 'PE', 'FOR': 'CE', 'BSB': 'DF',
    'BEL': 'PA', 'SLZ': 'MA', 'MAO': 'AM', 'CGB': 'MT',
    'VIX': 'ES', 'JPA': 'PB', 'CPV': 'PB', 'NAT': 'RN',
    'MCZ': 'AL', 'THE': 'PI', 'AJU': 'SE', 'PMW': 'TO',
    'PVH': 'RO', 'RBR': 'AC', 'MCP': 'AP', 'BVB': 'RR',
    'CGR': 'MS', 'DOU': 'MS', 'CMG': 'MS'
  };

  transacoes.forEach(t => {
    let uf = null;
    
    // Tentar destino primeiro
    if (t['Destino roteiro aéreo']) {
      const iata = String(t['Destino roteiro aéreo']).toUpperCase().trim();
      uf = IATA_PARA_UF[iata];
    }
    
    // Se não encontrou, tentar origem
    if (!uf && t['Origem roteiro aéreo']) {
      const iata = String(t['Origem roteiro aéreo']).toUpperCase().trim();
      uf = IATA_PARA_UF[iata];
    }
    
    if (!uf) return;
    
    const valor = parseFloat(t['Total Cliente']) || 0;
    
    if (!dadosPorUF[uf]) {
      dadosPorUF[uf] = {
        valor: 0,
        transacoes: 0
      };
    }
    
    dadosPorUF[uf].valor += valor;
    dadosPorUF[uf].transacoes += 1;
  });

  return {
    categoria,
    kpis,
    evolucaoMensal, // ✅ Agora está ordenado!
    topEmpresas: calculateTop('Nome Fantasia Cia', 10),
    topCentroCustos: calculateTop('Cod. C. Custo Cliente', 10),
    topPassageiros: calculateTop('Pax', 10),
    topCidades: calculateTop('Cidade Cia', 10),
    topClientes: calculateTop('Cod. Cliente', 10),
    topRotas,
    dadosPorUF,
    transacoesDetalhadas: transacoes,
    totalTransacoes: transacoes.length,
  };
}