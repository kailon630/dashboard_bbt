'use client';

import { createContext, useContext, useState, useMemo, useCallback, ReactNode } from 'react';

// =============================================================================
// Tipos
// =============================================================================

export interface PeriodoRange {
  dataInicio: string; // DD/MM/YYYY
  dataFim:    string; // DD/MM/YYYY
}

interface FilterContextType {
  // Período selecionado (label exibido no sidebar, ex: "Março 2026" ou "Hoje")
  periodo: string;
  // Cliente selecionado (filtro client-side)
  cliente: string;

  setPeriodo: (periodo: string) => void;
  setCliente: (cliente: string) => void;
  resetFilters: () => void;

  // Lista de períodos disponíveis no sidebar (últimos 12 meses, predefinida)
  periodosDisponiveis: string[];
  // Lista de clientes derivada dos dados já carregados pela página
  clientesDisponiveis: string[];

  // Chamado pela página após carregar os dados para popular os clientes disponíveis
  setDadosDisponiveis: (data: any) => void;

  // Range de datas derivado do período selecionado (para chamadas à API)
  // null quando "Hoje" está selecionado (usa o default do backend = ontem)
  periodoRange: PeriodoRange | null;
}

// =============================================================================
// Helpers
// =============================================================================

const MESES_NOMES = [
  'Janeiro', 'Fevereiro', 'Março', 'Abril', 'Maio', 'Junho',
  'Julho', 'Agosto', 'Setembro', 'Outubro', 'Novembro', 'Dezembro',
];

// Gera os últimos 12 meses completos no formato "Mês YYYY"
function gerarUltimos12Meses(): string[] {
  const meses: string[] = [];
  const agora = new Date();
  for (let i = 11; i >= 0; i--) {
    const d = new Date(agora.getFullYear(), agora.getMonth() - i, 1);
    meses.push(`${MESES_NOMES[d.getMonth()]} ${d.getFullYear()}`);
  }
  return meses;
}

// Converte "Março 2026" → { dataInicio: "01/03/2026", dataFim: "31/03/2026" }
export function periodoLabelParaRange(label: string): PeriodoRange | null {
  if (!label || label === 'Hoje') return null;

  const partes = label.trim().split(' ');
  if (partes.length !== 2) return null;

  const mesIdx = MESES_NOMES.findIndex(
    m => m.toLowerCase() === partes[0].toLowerCase()
  );
  const ano = parseInt(partes[1], 10);
  if (mesIdx === -1 || isNaN(ano)) return null;

  const ultimoDia = new Date(ano, mesIdx + 1, 0).getDate();
  const pad = (n: number) => String(n).padStart(2, '0');

  return {
    dataInicio: `01/${pad(mesIdx + 1)}/${ano}`,
    dataFim:    `${pad(ultimoDia)}/${pad(mesIdx + 1)}/${ano}`,
  };
}

const PERIODOS_DISPONIVEIS = ['Hoje', ...gerarUltimos12Meses()];

// =============================================================================
// Context
// =============================================================================

const FilterContext = createContext<FilterContextType | undefined>(undefined);

export function FilterProvider({ children }: { children: ReactNode }) {
  const [periodo, setPeriodo] = useState('Hoje');
  const [cliente, setCliente] = useState('Todos');
  const [clientesDisponiveis, setClientesDisponiveis] = useState<string[]>(['Todos']);

  const resetFilters = () => {
    setPeriodo('Hoje');
    setCliente('Todos');
  };

  // Deriva apenas os clientes a partir dos dados carregados pela página.
  // Os períodos são sempre os últimos 12 meses (predefinidos) — não dependem dos dados.
  const setDadosDisponiveis = useCallback((data: any) => {
    if (!data) return;
    const clientes = (data.topClientes || [])
      .map((item: any) => item.nome as string)
      .filter(Boolean);
    setClientesDisponiveis(['Todos', ...clientes]);
  }, []);

  // Deriva o range de datas a partir do período selecionado
  const periodoRange = useMemo(
    () => periodoLabelParaRange(periodo),
    [periodo]
  );

  return (
    <FilterContext.Provider value={{
      periodo,
      cliente,
      setPeriodo,
      setCliente,
      resetFilters,
      periodosDisponiveis: PERIODOS_DISPONIVEIS,
      clientesDisponiveis,
      setDadosDisponiveis,
      periodoRange,
    }}>
      {children}
    </FilterContext.Provider>
  );
}

export function useFilters() {
  const context = useContext(FilterContext);
  if (context === undefined) {
    throw new Error('useFilters must be used within a FilterProvider');
  }
  return context;
}
