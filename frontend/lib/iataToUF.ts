// lib/iataToUF.ts
/**
 * Mapeamento completo de códigos IATA para UF (Estados)
 * Inclui todos os principais aeroportos do Brasil
 */
export const IATA_PARA_UF: { [iata: string]: string } = {
  // SÃO PAULO
  'GRU': 'SP', // Guarulhos - Internacional
  'CGH': 'SP', // Congonhas
  'VCP': 'SP', // Viracopos - Campinas
  'SJK': 'SP', // São José dos Campos
  'RAO': 'SP', // Ribeirão Preto
  'SOD': 'SP', // Sorocaba
  'QPS': 'SP', // Campo de Marte
  'PPB': 'SP', // Presidente Prudente
  'BAU': 'SP', // Bauru
  'AQA': 'SP', // Araraquara
  
  // RIO DE JANEIRO
  'GIG': 'RJ', // Galeão - Internacional
  'SDU': 'RJ', // Santos Dumont
  'QRJ': 'RJ', // Jacarepaguá
  'CFB': 'RJ', // Cabo Frio
  'CAW': 'RJ', // Campos dos Goytacazes
  'MEA': 'RJ', // Macaé
  
  // MINAS GERAIS
  'CNF': 'MG', // Confins - Belo Horizonte
  'PLU': 'MG', // Pampulha - Belo Horizonte
  'UDI': 'MG', // Uberlândia
  'JDF': 'MG', // Juiz de Fora
  'MOC': 'MG', // Montes Claros
  'IPN': 'MG', // Ipatinga
  'VAG': 'MG', // Varginha
  'POO': 'MG', // Poços de Caldas
  
  // RIO GRANDE DO SUL
  'POA': 'RS', // Porto Alegre - Salgado Filho
  'CXJ': 'RS', // Caxias do Sul
  'PFB': 'RS', // Passo Fundo
  'URG': 'RS', // Uruguaiana
  'RIG': 'RS', // Rio Grande
  'PET': 'RS', // Pelotas
  'BGX': 'RS', // Bagé
  
  // PARANÁ
  'CWB': 'PR', // Curitiba - Afonso Pena
  'LDB': 'PR', // Londrina
  'MGF': 'PR', // Maringá
  'PGZ': 'PR', // Ponta Grossa
  'CAC': 'PR', // Cascavel
  'IGU': 'PR', // Foz do Iguaçu (CORREÇÃO: Removida a duplicidade em CE)
  'FBE': 'PR', // Francisco Beltrão
  
  // BAHIA
  'SSA': 'BA', // Salvador
  'IOS': 'BA', // Ilhéus
  'VDC': 'BA', // Vitória da Conquista
  'FEC': 'BA', // Feira de Santana
  'BPS': 'BA', // Porto Seguro
  'LEC': 'BA', // Lençóis
  
  // SANTA CATARINA
  'FLN': 'SC', // Florianópolis
  'NVT': 'SC', // Navegantes (Balneário Camboriú)
  'JOI': 'SC', // Joinville
  'CCM': 'SC', // Criciúma
  'XAP': 'SC', // Chapecó
  'JCB': 'SC', // Joacaba
  
  // GOIÁS
  'GYN': 'GO', // Goiânia
  'CKO': 'GO', // Caldas Novas
  'RVD': 'GO', // Rio Verde
  
  // PERNAMBUCO
  'REC': 'PE', // Recife - Guararapes
  'FEN': 'PE', // Fernando de Noronha
  // 'CPV': 'PE', // Caruaru (REMOVIDO: CPV é de Campina Grande/PB)
  'PNZ': 'PE', // Petrolina
  
  // CEARÁ
  'FOR': 'CE', // Fortaleza - Pinto Martins
  'JDO': 'CE', // Juazeiro do Norte
  // 'IGU': 'CE', // Iguatu (REMOVIDO: IGU é de Foz do Iguaçu/PR)
  // 'AJU': 'CE', // Aracati (REMOVIDO: AJU é de Aracaju/SE)
  
  // DISTRITO FEDERAL
  'BSB': 'DF', // Brasília - Internacional
  
  // PARÁ
  'BEL': 'PA', // Belém - Val de Cans
  'STM': 'PA', // Santarém
  'MAB': 'PA', // Marabá
  'ATV': 'PA', // Altamira
  
  // MARANHÃO
  'SLZ': 'MA', // São Luís
  'IMP': 'MA', // Imperatriz
  
  // AMAZONAS
  'MAO': 'AM', // Manaus - Eduardo Gomes
  'TBT': 'AM', // Tabatinga
  // 'PVH': 'AM', // Porto Velho (REMOVIDO: PVH é de Rondônia/RO)
  
  // MATO GROSSO
  'CGB': 'MT', // Cuiabá
  'VGF': 'MT', // Várzea Grande
  'ROO': 'MT', // Rondonópolis
  'SWM': 'MT', // Sinop
  
  // ESPÍRITO SANTO
  'VIX': 'ES', // Vitória
  
  // PARAÍBA
  'JPA': 'PB', // João Pessoa
  'CPV': 'PB', // Campina Grande (CORREÇÃO: Código oficial de Campina Grande)
  
  // RIO GRANDE DO NORTE
  'NAT': 'RN', // Natal - São Gonçalo
  'MVF': 'RN', // Mossoró
  
  // ALAGOAS
  'MCZ': 'AL', // Maceió - Zumbi dos Palmares
  
  // PIAUÍ
  'THE': 'PI', // Teresina
  'PHB': 'PI', // Parnaíba
  
  // SERGIPE
  'AJU': 'SE', // Aracaju (CORREÇÃO: Código oficial de Aracaju)
  
  // TOCANTINS
  'PMW': 'TO', // Palmas
  'AUX': 'TO', // Araguaína
  
  // RONDÔNIA
  'PVH': 'RO', // Porto Velho (CORREÇÃO: Código oficial de Porto Velho)
  'JPR': 'RO', // Ji-Paraná
  
  // ACRE
  'RBR': 'AC', // Rio Branco
  'CZS': 'AC', // Cruzeiro do Sul
  
  // AMAPÁ
  'MCP': 'AP', // Macapá
  
  // RORAIMA
  'BVB': 'RR', // Boa Vista
  
  // MATO GROSSO DO SUL
  'CGR': 'MS', // Campo Grande
  'DOU': 'MS', // Dourados
  'CMG': 'MS', // Corumbá
  'PMG': 'MS', // Ponta Porã
};

/**
 * Normalizar código IATA (uppercase, trim)
 */
export function normalizarIATA(iata: string): string {
  if (!iata) return '';
  return String(iata).toUpperCase().trim();
}

/**
 * Obter UF a partir de código IATA
 */
export function obterUFdeIATA(iata: string): string | null {
  if (!iata) return null;
  
  const iataNormalizado = normalizarIATA(iata);
  return IATA_PARA_UF[iataNormalizado] || null;
}

/**
 * Verificar se é um código IATA válido
 */
export function isValidIATA(iata: string): boolean {
  if (!iata) return false;
  const iataNorm = normalizarIATA(iata);
  return iataNorm.length === 3 && /^[A-Z]{3}$/.test(iataNorm);
}