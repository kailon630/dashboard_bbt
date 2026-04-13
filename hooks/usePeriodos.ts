'use client';

// Os períodos disponíveis são derivados dos dados já carregados pela página
// via FilterContext.setDadosDisponiveis — sem nenhuma requisição adicional.
// Use useFilters().periodosDisponiveis diretamente, ou este wrapper por conveniência.
import { useFilters } from '@/contexts/FilterContext';

export function usePeriodos() {
  const { periodosDisponiveis } = useFilters();
  return { periodos: periodosDisponiveis, loading: false };
}
