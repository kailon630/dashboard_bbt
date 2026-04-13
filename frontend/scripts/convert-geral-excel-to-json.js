// scripts/convert-geral-excel-to-json.js
const XLSX = require('xlsx');
const fs = require('fs');
const path = require('path');

// Configurações
const EXCEL_DIR = path.join(__dirname, '../data/excel');
const JSON_DIR = path.join(__dirname, '../data/json');
const EXCEL_FILE = 'geral.xlsx';

// Garantir que o diretório JSON existe
if (!fs.existsSync(JSON_DIR)) {
  fs.mkdirSync(JSON_DIR, { recursive: true });
}

/**
 * Mapear códigos de produto para nomes de categoria
 */
const CATEGORIA_MAP = {
  'HTL': 'hotel',     // Hotel
  'TKT': 'aereo',     // Aéreo (Ticket)
  'CAR': 'carro',     // Carro
  'TRP': 'rodoviario', // Rodoviário (Trip)
  'ROD': 'rodoviario'  // Rodoviário (alternativo)
};

/**
 * Mapeamento IATA → UF (códigos de aeroportos)
 */
const IATA_PARA_UF = {
  // SÃO PAULO
  'GRU': 'SP', 'CGH': 'SP', 'VCP': 'SP', 'SJK': 'SP', 'RAO': 'SP', 'SOD': 'SP',
  'PPB': 'SP', 'BAU': 'SP', 'AQA': 'SP',
  
  // RIO DE JANEIRO
  'GIG': 'RJ', 'SDU': 'RJ', 'CFB': 'RJ', 'CAW': 'RJ', 'MEA': 'RJ',
  
  // MINAS GERAIS
  'CNF': 'MG', 'PLU': 'MG', 'UDI': 'MG', 'JDF': 'MG', 'MOC': 'MG', 'IPN': 'MG',
  
  // RIO GRANDE DO SUL
  'POA': 'RS', 'CXJ': 'RS', 'PFB': 'RS', 'URG': 'RS', 'RIG': 'RS', 'PET': 'RS',
  
  // PARANÁ
  'CWB': 'PR', 'LDB': 'PR', 'MGF': 'PR', 'PGZ': 'PR', 'CAC': 'PR', 'IGU': 'PR', // IGU: Foz do Iguaçu (PR)
  
  // BAHIA
  'SSA': 'BA', 'IOS': 'BA', 'VDC': 'BA', 'FEC': 'BA', 'BPS': 'BA',
  
  // SANTA CATARINA
  'FLN': 'SC', 'NVT': 'SC', 'JOI': 'SC', 'CCM': 'SC', 'XAP': 'SC',
  
  // GOIÁS
  'GYN': 'GO', 'CKO': 'GO', 'RVD': 'GO',
  
  // PERNAMBUCO
  'REC': 'PE', 'FEN': 'PE', 'PNZ': 'PE',
  
  // CEARÁ
  'FOR': 'CE', 'JDO': 'CE',
  
  // DISTRITO FEDERAL
  'BSB': 'DF',
  
  // PARÁ
  'BEL': 'PA', 'STM': 'PA', 'MAB': 'PA',
  
  // MARANHÃO
  'SLZ': 'MA', 'IMP': 'MA',
  
  // AMAZONAS
  'MAO': 'AM', 'TBT': 'AM',
  
  // MATO GROSSO
  'CGB': 'MT', 'VGF': 'MT', 'ROO': 'MT',
  
  // ESPÍRITO SANTO
  'VIX': 'ES',
  
  // PARAÍBA
  'JPA': 'PB', 'CPV': 'PB', // CORRIGIDO: CPV é de Campina Grande (PB)
  
  // RIO GRANDE DO NORTE
  'NAT': 'RN', 'MVF': 'RN',
  
  // ALAGOAS
  'MCZ': 'AL',
  
  // PIAUÍ
  'THE': 'PI', 'PHB': 'PI',
  
  // SERGIPE
  'AJU': 'SE', // CORRIGIDO: AJU é de Aracaju (SE)
  
  // TOCANTINS
  'PMW': 'TO', 'AUX': 'TO',
  
  // RONDÔNIA
  'PVH': 'RO', // CORRIGIDO: PVH é de Porto Velho (RO)
  'JPR': 'RO',
  
  // ACRE
  'RBR': 'AC', 'CZS': 'AC',
  
  // AMAPÁ
  'MCP': 'AP',
  
  // RORAIMA
  'BVB': 'RR',
  
  // MATO GROSSO DO SUL
  'CGR': 'MS', 'DOU': 'MS', 'CMG': 'MS',
};

/**
 * Mapeamento básico de cidades para UF (fallback)
 */
const CIDADE_PARA_UF = {
  'SÃO PAULO': 'SP', 'SAO PAULO': 'SP', 'CAMPINAS': 'SP', 'GUARULHOS': 'SP',
  'RIO DE JANEIRO': 'RJ', 'NITERÓI': 'RJ', 'NITEROI': 'RJ',
  'BELO HORIZONTE': 'MG', 'UBERLÂNDIA': 'MG', 'UBERLANDIA': 'MG',
  'PORTO ALEGRE': 'RS', 'CAXIAS DO SUL': 'RS',
  'CURITIBA': 'PR', 'LONDRINA': 'PR', 'MARINGÁ': 'PR', 'MARINGA': 'PR',
  'SALVADOR': 'BA', 'FEIRA DE SANTANA': 'BA',
  'FLORIANÓPOLIS': 'SC', 'FLORIANOPOLIS': 'SC', 'JOINVILLE': 'SC',
  'GOIÂNIA': 'GO', 'GOIANIA': 'GO', 'RIO VERDE': 'GO',
  'RECIFE': 'PE', 'FORTALEZA': 'CE', 'BRASÍLIA': 'DF', 'BRASILIA': 'DF',
  'BELÉM': 'PA', 'BELEM': 'PA', 'MANAUS': 'AM',
  'SÃO LUÍS': 'MA', 'SAO LUIS': 'MA',
};

/**
 * Normalizar nome de cidade
 */
function normalizarCidade(cidade) {
  if (!cidade) return '';
  return String(cidade)
    .toUpperCase()
    .normalize('NFD')
    .replace(/[\u0300-\u036f]/g, '')
    .trim();
}

/**
 * Obter UF de uma cidade (fallback quando não tem IATA)
 */
function obterUFdeCidade(cidade) {
  if (!cidade) return null;
  const cidadeNorm = normalizarCidade(cidade);
  return CIDADE_PARA_UF[cidadeNorm] || null;
}

/**
 * Calcular dados por UF (Estado)
 * Para aéreo: usa código IATA do DESTINO
 * Para outras categorias: usa Cidade Cia
 */
function calculateByUF(transacoes) {
  const ufs = {};
  
  transacoes.forEach(t => {
    let uf = null;
    
    // PRIORIDADE 1: Código IATA do DESTINO (para aéreo)
    if (t['Destino roteiro aéreo']) {
      const iata = String(t['Destino roteiro aéreo']).toUpperCase().trim();
      uf = IATA_PARA_UF[iata];
      
      if (!uf) {
        console.log(`    ⚠️  IATA desconhecido: ${iata}`);
      }
    }
    
    // PRIORIDADE 2: Se não encontrou por IATA, tentar origem
    if (!uf && t['Origem roteiro aéreo']) {
      const iata = String(t['Origem roteiro aéreo']).toUpperCase().trim();
      uf = IATA_PARA_UF[iata];
    }
    
    // PRIORIDADE 3: Para outras categorias, usar cidade (fallback)
    if (!uf && t['Cidade Cia']) {
      uf = obterUFdeCidade(t['Cidade Cia']);
    }
    
    if (!uf) return;
    
    const valor = parseFloat(t['Total Cliente']) || 0;
    
    if (!ufs[uf]) {
      ufs[uf] = {
        valor: 0,
        transacoes: 0
      };
    }
    
    ufs[uf].valor += valor;
    ufs[uf].transacoes += 1;
  });
  
  return ufs;
}

/**
 * Processar arquivo Excel geral
 */
function processGeralExcel() {
  const filePath = path.join(EXCEL_DIR, EXCEL_FILE);
  
  console.log('🚀 Iniciando conversão do arquivo geral.xlsx\n');
  console.log('=' .repeat(80));
  
  if (!fs.existsSync(filePath)) {
    console.error(`❌ Arquivo não encontrado: ${filePath}`);
    console.log('💡 Coloque o arquivo geral.xlsx em data/excel/');
    process.exit(1);
  }

  try {
    // Ler o arquivo Excel
    console.log(`📊 Lendo: ${EXCEL_FILE}`);
    const workbook = XLSX.readFile(filePath);
    const sheetName = workbook.SheetNames[0];
    const sheet = workbook.Sheets[sheetName];
    
    // Ler SEM header primeiro para ter controle total
    const allRows = XLSX.utils.sheet_to_json(sheet, { 
      header: 1,
      defval: null,
      raw: false
    });
    
    console.log(`📄 Total de linhas no arquivo: ${allRows.length}`);
    
    // A linha 5 (índice 5) contém o cabeçalho real
    const headerRow = allRows[5];
    console.log(`📋 Cabeçalho encontrado na linha 6 (índice 5)`);
    console.log(`   Colunas: ${headerRow.filter(h => h).length}\n`);
    
    // As linhas de dados começam na linha 6 (índice 6)
    const dataRows = allRows.slice(6);
    
    // Converter para objetos usando o cabeçalho correto
    const rawData = dataRows.map(row => {
      const obj = {};
      headerRow.forEach((header, index) => {
        if (header) {
          obj[header] = row[index] !== undefined ? row[index] : null;
        }
      });
      return obj;
    }).filter(row => {
      return row['Venda Nº'] && row['Produto'];
    });
    
    console.log(`✅ Total de registros válidos: ${rawData.length}`);
    
    // Agrupar por categoria
    const categorias = {};
    
    rawData.forEach(row => {
      const produtoCod = row['Produto'];
      
      if (produtoCod && CATEGORIA_MAP[produtoCod]) {
        const categoria = CATEGORIA_MAP[produtoCod];
        
        if (!categorias[categoria]) {
          categorias[categoria] = [];
        }
        
        categorias[categoria].push(row);
      }
    });
    
    console.log('\n📂 Categorias encontradas:');
    Object.keys(categorias).forEach(cat => {
      console.log(`   ${cat.toUpperCase()}: ${categorias[cat].length} transações`);
    });
    console.log();
    
    // Processar cada categoria
    Object.keys(categorias).forEach(categoria => {
      console.log('=' .repeat(80));
      console.log(`🔄 Processando: ${categoria.toUpperCase()}`);
      console.log('=' .repeat(80));
      
      const transacoes = categorias[categoria];
      const dashboardData = buildDashboardData(categoria, transacoes);
      
      // Salvar JSON
      const filename = `${categoria}.json`;
      saveJsonFile(dashboardData, filename);
    });
    
    console.log('\n' + '=' .repeat(80));
    console.log('🎉 Conversão concluída com sucesso!');
    console.log('=' .repeat(80));
    console.log(`📂 Arquivos salvos em: ${JSON_DIR}\n`);
    
  } catch (error) {
    console.error('❌ Erro ao processar arquivo:', error.message);
    console.error(error.stack);
    process.exit(1);
  }
}

/**
 * Calcular top rotas (origem → destino) para aéreo
 */
function calculateTopRotas(transacoes, limit = 10) {
  const rotas = {};
  let totalGeral = 0;
  
  transacoes.forEach(t => {
    const origem = t['Origem roteiro aéreo'];
    const destino = t['Destino roteiro aéreo'];
    
    // Só calcular rotas se tiver origem E destino
    if (!origem || !destino) return;
    
    // Criar chave da rota (ex: "GRU → CGH")
    const rota = `${origem} → ${destino}`;
    
    // Pegar valor (tentar Best Fare primeiro, depois Total Cliente)
    let valor = parseFloat(t['Best Fare Disp.']) || parseFloat(t['Total Cliente']) || 0;
    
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
  
  return Object.entries(rotas)
    .map(([rota, dados]) => ({
      nome: rota,
      origem: dados.origem,
      destino: dados.destino,
      valor: dados.valor,
      transacoes: dados.transacoes,
      percentual: totalGeral > 0 ? (dados.valor / totalGeral) * 100 : 0,
      valorMedio: dados.transacoes > 0 ? dados.valor / dados.transacoes : 0
    }))
    .sort((a, b) => b.valor - a.valor)
    .slice(0, limit);
}

/**
 * Calcular custos por cliente
 */
function calculateTopClientes(transacoes, limit = 10) {
  return calculateTopByField(transacoes, 'Cod. Cliente', limit);
}

/**
 * Calcular diária média por dia da semana
 */
function calculateDiariaPorDiaSemana(transacoes) {
  const diasSemana = {
    0: 'Domingo',
    1: 'Segunda',
    2: 'Terça',
    3: 'Quarta',
    4: 'Quinta',
    5: 'Sexta',
    6: 'Sábado'
  };
  
  const dadosPorDia = {};
  
  // Inicializar todos os dias
  Object.values(diasSemana).forEach(dia => {
    dadosPorDia[dia] = { valor: 0, count: 0 };
  });
  
  transacoes.forEach(t => {
    const dataVenda = t['Data Venda'];
    if (!dataVenda) return;
    
    try {
      // Converter data do Excel (número serial) para Date
      let date;
      if (typeof dataVenda === 'number') {
        // Excel serial date (dias desde 1900-01-01)
        date = new Date((dataVenda - 25569) * 86400 * 1000);
      } else {
        date = new Date(dataVenda);
      }
      
      if (isNaN(date.getTime())) return;
      
      const diaSemana = diasSemana[date.getDay()];
      const valor = parseFloat(t['Total Cliente']) || 0;
      
      if (diaSemana && valor > 0) {
        dadosPorDia[diaSemana].valor += valor;
        dadosPorDia[diaSemana].count += 1;
      }
    } catch (e) {
      return;
    }
  });
  
  // Calcular média e ordenar por dia da semana
  const ordem = ['Segunda', 'Terça', 'Quarta', 'Quinta', 'Sexta', 'Sábado', 'Domingo'];
  
  return ordem.map(dia => ({
    dia: dia,
    valorMedio: dadosPorDia[dia].count > 0 
      ? dadosPorDia[dia].valor / dadosPorDia[dia].count 
      : 0,
    transacoes: dadosPorDia[dia].count
  })).filter(item => item.transacoes > 0); // Apenas dias com transações
}

/**
 * Calcular distribuição por antecedência
 */
function calculateDistribuicaoAntecedencia(transacoes) {
  const faixas = {
    '0-7 dias': { min: 0, max: 7, valor: 0, count: 0 },
    '8-15 dias': { min: 8, max: 15, valor: 0, count: 0 },
    '16-30 dias': { min: 16, max: 30, valor: 0, count: 0 },
    '31+ dias': { min: 31, max: Infinity, valor: 0, count: 0 }
  };
  
  transacoes.forEach(t => {
    const antecedencia = parseInt(t['Dias Antecedência']) || 0;
    const valor = parseFloat(t['Total Cliente']) || 0;
    
    if (valor === 0) return;
    
    // Encontrar faixa correspondente
    for (const [faixa, config] of Object.entries(faixas)) {
      if (antecedencia >= config.min && antecedencia <= config.max) {
        config.valor += valor;
        config.count += 1;
        break;
      }
    }
  });
  
  return Object.entries(faixas).map(([faixa, config]) => ({
    faixa: faixa,
    valor: config.valor,
    transacoes: config.count,
    valorMedio: config.count > 0 ? config.valor / config.count : 0
  }));
}

/**
 * Construir dados do dashboard para uma categoria
 */
function buildDashboardData(categoria, transacoes) {
  console.log(`  📊 Calculando KPIs...`);
  const kpis = calculateKPIs(transacoes);
  
  console.log(`  📈 Gerando evolução mensal...`);
  const evolucaoMensal = calculateEvolution(transacoes);
  
  console.log(`  🏢 Top empresas/fornecedores...`);
  const topEmpresas = calculateTopFornecedores(transacoes);
  
  console.log(`  💼 Top centros de custo...`);
  const topCentroCustos = calculateTopCentroCustos(transacoes);
  
  console.log(`  👤 Top passageiros/hóspedes...`);
  const topPassageiros = calculateTopPassageiros(transacoes);
  
  console.log(`  🌍 Cidades mais frequentes...`);
  const topCidades = calculateTopCidades(transacoes);
  
  console.log(`  🗺️  Calculando dados por UF...`);
  const dadosPorUF = calculateByUF(transacoes);
  
  // Calcular rotas para aéreo
  let topRotas = [];
  if (categoria === 'aereo') {
    console.log(`  ✈️  Calculando top rotas aéreas...`);
    topRotas = calculateTopRotas(transacoes, 10);
  }
  
  // Análises específicas para CARRO
  let diariaPorDiaSemana = [];
  let distribuicaoAntecedencia = [];
  if (categoria === 'carro') {
    console.log(`  📅 Calculando diária média por dia da semana...`);
    diariaPorDiaSemana = calculateDiariaPorDiaSemana(transacoes);
    
    console.log(`  ⏱️  Calculando distribuição por antecedência...`);
    distribuicaoAntecedencia = calculateDistribuicaoAntecedencia(transacoes);
  }
  
  // Calcular custos por cliente
  console.log(`  🏢 Calculando custos por cliente...`);
  const topClientes = calculateTopClientes(transacoes, 10);
  
  return {
    categoria: categoria,
    kpis: kpis,
    evolucaoMensal: evolucaoMensal,
    topEmpresas: topEmpresas,
    topCentroCustos: topCentroCustos,
    topPassageiros: topPassageiros,
    topCidades: topCidades,
    dadosPorUF: dadosPorUF,
    topRotas: topRotas,
    topClientes: topClientes,
    diariaPorDiaSemana: diariaPorDiaSemana,
    distribuicaoAntecedencia: distribuicaoAntecedencia,
    transacoesDetalhadas: transacoes, // ✅ ADICIONAR transações completas para filtragem
    totalTransacoes: transacoes.length,
    periodo: {
      inicio: getMinDate(transacoes),
      fim: getMaxDate(transacoes)
    }
  };
}

/**
 * Calcular KPIs
 */
function calculateKPIs(transacoes) {
  const valores = transacoes
    .map(t => parseFloat(t['Total Cliente']) || 0)
    .filter(v => v > 0);
  
  const custoTotal = valores.reduce((sum, v) => sum + v, 0);
  const qtTransacoes = transacoes.length;
  
  // Contar passageiros únicos
  const passageirosUnicos = new Set(
    transacoes.map(t => t['Pax']).filter(p => p)
  ).size;
  
  // Para aéreo: calcular taxas separadamente
  const totalTaxas = transacoes
    .map(t => parseFloat(t['Total Fee']) || 0)
    .reduce((sum, v) => sum + v, 0);
  
  // Para aéreo: calcular tarifas (sem taxas)
  const totalTarifas = transacoes
    .map(t => parseFloat(t['Best Fare Disp.']) || 0)
    .reduce((sum, v) => sum + v, 0);
  
  // ✅ ADICIONAR: Calcular ECONOMIA (Full Fare - Best Fare Disp.)
  let totalEconomia = 0;
  let transacoesComEconomia = 0;
  
  transacoes.forEach(t => {
    const fullFare = parseFloat(t['Full Fare']) || 0;
    const bestFareDisp = parseFloat(t['Best Fare Disp.']) || 0;
    const economia = fullFare - bestFareDisp;
    
    if (economia > 0) {
      totalEconomia += economia;
      transacoesComEconomia += 1;
    }
  });
  
  // Para CARRO - calcular total de diárias
  let totalDiarias = 0;
  transacoes.forEach(t => {
    const inicio = t['Dt. Início Serviços'];
    const fim = t['Dt. Fim Serviços'];
    
    if (inicio && fim) {
      try {
        let dateInicio, dateFim;
        
        if (typeof inicio === 'number') {
          dateInicio = new Date((inicio - 25569) * 86400 * 1000);
        } else {
          dateInicio = new Date(inicio);
        }
        
        if (typeof fim === 'number') {
          dateFim = new Date((fim - 25569) * 86400 * 1000);
        } else {
          dateFim = new Date(fim);
        }
        
        if (!isNaN(dateInicio.getTime()) && !isNaN(dateFim.getTime())) {
          const diffTime = Math.abs(dateFim - dateInicio);
          const diffDays = Math.ceil(diffTime / (1000 * 60 * 60 * 24));
          totalDiarias += (diffDays === 0 ? 1 : diffDays + 1);
        }
      } catch (e) {
        totalDiarias += 1;
      }
    } else {
      totalDiarias += 1;
    }
  });
  
  return {
    custoTotal: custoTotal,
    custoMedio: qtTransacoes > 0 ? custoTotal / qtTransacoes : 0,
    transacoes: qtTransacoes,
    passageiros: passageirosUnicos,
    // Campos específicos para aéreo
    totalTaxas: totalTaxas,
    totalTarifas: totalTarifas,
    taxaMedia: qtTransacoes > 0 ? totalTaxas / qtTransacoes : 0,
    tarifaMedia: qtTransacoes > 0 ? totalTarifas / qtTransacoes : 0,
    // Campo para carro
    totalDiarias: totalDiarias,
    // ✅ ADICIONAR: Campo para economia (todas as categorias)
    economia: totalEconomia,
    economiaMedia: transacoesComEconomia > 0 ? totalEconomia / transacoesComEconomia : 0,
    transacoesComEconomia: transacoesComEconomia,
    diariaMeida: qtTransacoes > 0 ? custoTotal / qtTransacoes : 0
  };
}

/**
 * Calcular evolução mensal
 */
function calculateEvolution(transacoes) {
  const meses = {};
  
  transacoes.forEach(t => {
    const dataVenda = t['Data Venda'];
    if (!dataVenda) return;
    
    let mesAno;
    try {
      const date = new Date(dataVenda);
      if (isNaN(date.getTime())) return;
      
      const mes = date.toLocaleString('pt-BR', { month: 'long' });
      const ano = date.getFullYear();
      mesAno = `${mes.charAt(0).toUpperCase() + mes.slice(1)} ${ano}`;
    } catch (e) {
      return;
    }
    
    const valor = parseFloat(t['Total Cliente']) || 0;
    
    if (!meses[mesAno]) {
      meses[mesAno] = 0;
    }
    meses[mesAno] += valor;
  });
  
  return Object.entries(meses)
    .map(([mes, valor]) => ({ mes, valor }))
    .sort((a, b) => {
      const mesesOrdem = ['janeiro', 'fevereiro', 'março', 'abril', 'maio', 'junho',
                          'julho', 'agosto', 'setembro', 'outubro', 'novembro', 'dezembro'];
      const mesA = a.mes.toLowerCase().split(' ')[0];
      const mesB = b.mes.toLowerCase().split(' ')[0];
      return mesesOrdem.indexOf(mesA) - mesesOrdem.indexOf(mesB);
    });
}

function calculateTopFornecedores(transacoes) {
  return calculateTopByField(transacoes, 'Nome Fantasia Cia', 10);
}

function calculateTopCentroCustos(transacoes) {
  return calculateTopByField(transacoes, 'Cod. C. Custo Cliente', 10);
}

function calculateTopPassageiros(transacoes) {
  return calculateTopByField(transacoes, 'Pax', 10);
}

function calculateTopCidades(transacoes) {
  return calculateTopByField(transacoes, 'Cidade Cia', 10);
}

function calculateTopByField(transacoes, fieldName, limit = 10) {
  const grupos = {};
  let totalGeral = 0;
  
  transacoes.forEach(t => {
    const chave = t[fieldName];
    if (!chave) return;
    
    const valor = parseFloat(t['Total Cliente']) || 0;
    totalGeral += valor;
    
    if (!grupos[chave]) {
      grupos[chave] = 0;
    }
    grupos[chave] += valor;
  });
  
  return Object.entries(grupos)
    .map(([nome, valor]) => ({
      nome: String(nome),
      valor: valor,
      percentual: totalGeral > 0 ? (valor / totalGeral) * 100 : 0
    }))
    .sort((a, b) => b.valor - a.valor)
    .slice(0, limit);
}

function getMinDate(transacoes) {
  const datas = transacoes
    .map(t => t['Data Venda'])
    .filter(d => d)
    .map(d => new Date(d))
    .filter(d => !isNaN(d.getTime()));
  
  if (datas.length === 0) return null;
  
  const minDate = new Date(Math.min(...datas));
  return minDate.toISOString().split('T')[0];
}

function getMaxDate(transacoes) {
  const datas = transacoes
    .map(t => t['Data Venda'])
    .filter(d => d)
    .map(d => new Date(d))
    .filter(d => !isNaN(d.getTime()));
  
  if (datas.length === 0) return null;
  
  const maxDate = new Date(Math.max(...datas));
  return maxDate.toISOString().split('T')[0];
}

function saveJsonFile(data, filename) {
  const filePath = path.join(JSON_DIR, filename);
  fs.writeFileSync(filePath, JSON.stringify(data, null, 2), 'utf-8');
  console.log(`  ✅ Salvo: ${filename}`);
}


/**
 * Copiar JSONs para pasta public (necessário para Next.js fetch)
 */
function copyToPublic() {
  const PUBLIC_JSON_DIR = path.join(__dirname, '../public/data/json');
  
  // Criar diretório public se não existir
  if (!fs.existsSync(PUBLIC_JSON_DIR)) {
    fs.mkdirSync(PUBLIC_JSON_DIR, { recursive: true });
  }
  
  console.log('\n' + '=' .repeat(80));
  console.log('📦 Copiando JSONs para pasta public...');
  console.log('=' .repeat(80));
  
  // Copiar todos os arquivos JSON
  const files = fs.readdirSync(JSON_DIR).filter(f => f.endsWith('.json'));
  
  files.forEach(file => {
    const source = path.join(JSON_DIR, file);
    const dest = path.join(PUBLIC_JSON_DIR, file);
    fs.copyFileSync(source, dest);
    console.log(`  ✅ Copiado: ${file} → public/data/json/`);
  });
  
  console.log('\n✨ Arquivos prontos para uso no Next.js!\n');
}

// Executar
processGeralExcel();
copyToPublic();