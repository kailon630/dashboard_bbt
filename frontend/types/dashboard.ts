// types/dashboard.ts

export interface KPIs {
  custoTotal: number;
  diariaMeida?: number;
  mediaPassagem?: number;
  custoMedio?: number;
  qtDiarias?: number;
  transacoes: number;
  hospedes?: number;
  condutores?: number;
  viajantes?: number;
}

export interface EvolutionData {
  mes: string;
  valor: number;
}

export interface RankingItem {
  nome: string;
  valor: number;
  percentual: number;
}

export interface DashboardData {
  categoria: 'hotel' | 'carro' | 'aereo' | 'rodoviario';
  kpis: KPIs;
  evolucaoMensal: EvolutionData[];
  topEmpresas?: RankingItem[];
  topCentroCustos?: RankingItem[];
  topItens?: RankingItem[];
  extras?: any;
}

export interface ExcelSheetData {
  [key: string]: any[];
}