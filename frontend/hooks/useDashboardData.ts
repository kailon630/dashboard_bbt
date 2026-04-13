'use client';

import { useEffect, useState } from 'react';
import { api } from '@/lib/api';
import { useFilters } from '@/contexts/FilterContext';
import { useFilteredData } from '@/hooks/useFilteredData';

type Categoria = 'aereo' | 'hotel' | 'carro' | 'rodoviario';

export function useDashboardData(categoria: Categoria) {
  const [rawData, setRawData] = useState<any>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  const { periodoRange, setDadosDisponiveis } = useFilters();

  useEffect(() => {
    let cancelled = false;

    const fetchData = async () => {
      setLoading(true);
      setError(null);

      try {
        let result: any;

        if (periodoRange) {
          // Período selecionado no sidebar (ex: "Março 2026"):
          // backend faz dia-a-dia para o mês, com batch-skip de dias já no Postgres.
          result = await api[categoria]({
            dataInicio: periodoRange.dataInicio,
            dataFim:    periodoRange.dataFim,
          });
        } else {
          // "Hoje" selecionado (ou default):
          // backend usa ontem como padrão → Postgres → Redis → Wintour.
          result = await api[categoria]();
        }

        if (cancelled) return;
        setRawData(result);
        // Atualiza lista de clientes disponíveis para o filtro client-side
        setDadosDisponiveis(result);
      } catch (err: any) {
        if (!cancelled) setError(err.message || 'Erro ao carregar dados');
      } finally {
        if (!cancelled) setLoading(false);
      }
    };

    fetchData();
    return () => { cancelled = true; };
    // Re-executa quando a categoria muda OU quando o período selecionado muda
  }, [categoria, periodoRange]);

  // Aplica filtro client-side de cliente (não aciona novos requests)
  const filteredData = useFilteredData(rawData);
  return { data: filteredData, rawData, loading, error };
}
