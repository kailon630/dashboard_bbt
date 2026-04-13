'use client';

// Os clientes disponíveis são derivados dos dados já carregados pela página
// via FilterContext.setDadosDisponiveis — sem nenhuma requisição adicional.
// Use useFilters().clientesDisponiveis diretamente, ou este wrapper por conveniência.
import { useFilters } from '@/contexts/FilterContext';

export function useClientes() {
  const { clientesDisponiveis } = useFilters();
  return { clientes: clientesDisponiveis, loading: false };
}
