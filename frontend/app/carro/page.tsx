// app/carro/page.tsx
'use client';

export const dynamic = 'force-dynamic';

import DashboardLayout from '@/components/layout/DashboardLayout';
import KPIGrid from '@/components/cards/KPIGrid';
import ChartPanel from '@/components/charts/ChartPanel';
import BarChart from '@/components/charts/BarChart';
import ExportButtons from '@/components/ExportButtons';
import { useDashboardData } from '@/hooks/useDashboardData';

export default function CarroPage() {
  const { data, rawData, loading, error } = useDashboardData('carro');

  // Estado de loading
  if (loading) {
    return (
      <DashboardLayout category="carro">
        <div className="flex items-center justify-center h-screen">
          <div className="text-center">
            <div className="text-4xl mb-4">⏳</div>
            <p className="text-[var(--text-secondary)]">Carregando dados...</p>
          </div>
        </div>
      </DashboardLayout>
    );
  }

  // Estado de erro
  if (error || !data) {
    return (
      <DashboardLayout category="carro">
        <div className="text-center py-20">
          <p className="text-[var(--text-secondary)] text-lg mb-4">
            {error || 'Erro ao carregar dados de Carro'}
          </p>
          <p className="text-[var(--text-secondary)] text-sm">
            Verifique se o backend está rodando e se você está autenticado.
          </p>
          <button
            onClick={() => window.location.reload()}
            className="mt-4 px-4 py-2 bg-blue-600 text-white rounded-lg hover:bg-blue-700"
          >
            Tentar Novamente
          </button>
        </div>
      </DashboardLayout>
    );
  }

  // Preparar dados dos KPIs - 5 KPIs com QT.Diárias
  const kpis = [
    { label: 'Custo Total', value: data.kpis.custoTotal, format: 'currency' as const },
    { label: 'Diária Média', value: data.kpis.custoMedio, format: 'currency' as const },
    { label: 'QT.Diárias', value: data.kpis.totalDiarias || 0, format: 'number' as const },
    { label: 'Transações', value: data.kpis.transacoes, format: 'number' as const },
    { label: 'Condutores', value: data.kpis.passageiros, format: 'number' as const },
  ];

  // Preparar dados dos gráficos
  const locadorasLabels = data.topEmpresas?.map((item: any) => item.nome) || [];
  const locadorasData = data.topEmpresas?.map((item: any) => item.valor) || [];

  // ✅ Evolução Mensal
  const evolucaoLabels = data.evolucaoMensal?.map((item: any) => item.mes) || [];
  const evolucaoData = data.evolucaoMensal?.map((item: any) => item.valor) || [];

  // ✅ Gráficos específicos de carro (usar rawData para não perder dados agregados)
  const diasSemanaLabels = rawData?.diariaPorDiaSemana?.map((item: any) => item.dia) || [];
  const diasSemanaData = rawData?.diariaPorDiaSemana?.map((item: any) => item.valorMedio) || [];

  const antecedenciaLabels = rawData?.distribuicaoAntecedencia?.map((item: any) => item.faixa) || [];
  const antecedenciaData = rawData?.distribuicaoAntecedencia?.map((item: any) => item.valor) || [];

  // ✅ Custos por Cliente (Top 10)
  const clientesLabels = data.topClientes?.slice(0, 10).map((item: any) => item.nome) || [];
  const clientesData = data.topClientes?.slice(0, 10).map((item: any) => item.valor) || [];

  return (
    <DashboardLayout category="carro">
      {/* Componente invisível que escuta eventos de exportação */}
      <ExportButtons data={data} categoria="carro" />
      
      {/* KPIs */}
      <KPIGrid kpis={kpis} />

      {/* Grid de Gráficos */}
      <div style={{ display: 'flex', flexDirection: 'column', gap: '24px' }}>
        
        {/* ✅ LINHA 1: Evolução Mensal - Custo por Empresa - Top 5 Locadoras */}
        <div style={{ display: 'grid', gridTemplateColumns: 'repeat(3, 1fr)', gap: '24px' }}>
          
          {/* Evolução Mensal */}
          <ChartPanel title="Evolução Mensal">
            {evolucaoLabels.length > 0 ? (
              <BarChart 
                labels={evolucaoLabels}
                data={evolucaoData}
                color="#1e40af"
              />
            ) : (
              <div className="flex items-center justify-center h-full text-[var(--text-secondary)]">
                Sem dados de evolução mensal
              </div>
            )}
          </ChartPanel>

          {/* Custos por Empresa */}
          <ChartPanel title="Custos por Empresa">
            {clientesLabels.length > 0 ? (
              <BarChart 
                labels={clientesLabels}
                data={clientesData}
                horizontal
                color="#1e40af"
              />
            ) : (
              <div className="flex items-center justify-center h-full text-[var(--text-secondary)]">
                Sem dados de clientes
              </div>
            )}
          </ChartPanel>

          {/* Top 5 Locadoras */}
          <ChartPanel title="Top 5 Locadoras">
            {locadorasLabels.length > 0 ? (
              <BarChart 
                labels={locadorasLabels.slice(0, 5)}
                data={locadorasData.slice(0, 5)}
                horizontal
                color="#1e40af"
              />
            ) : (
              <div className="flex items-center justify-center h-full text-[var(--text-secondary)]">
                Sem dados de locadoras
              </div>
            )}
          </ChartPanel>
        </div>

        {/* ✅ LINHA 2: Diária Média por Dia da Semana - Distribuição por Antecedência */}
        <div style={{ display: 'grid', gridTemplateColumns: 'repeat(2, 1fr)', gap: '24px' }}>
          
          {/* Diária Média por Dia da Semana */}
          <ChartPanel title="Diária Média por Dia da Semana">
            {diasSemanaLabels.length > 0 ? (
              <BarChart 
                labels={diasSemanaLabels}
                data={diasSemanaData}
                color="#1e40af"
              />
            ) : (
              <div className="flex items-center justify-center h-full text-[var(--text-secondary)]">
                Sem dados por dia da semana
              </div>
            )}
          </ChartPanel>

          {/* Distribuição por Antecedência */}
          <ChartPanel title="Distribuição por Antecedência">
            {antecedenciaLabels.length > 0 ? (
              <BarChart 
                labels={antecedenciaLabels}
                data={antecedenciaData}
                horizontal
                color="#1e40af"
              />
            ) : (
              <div className="flex items-center justify-center h-full text-[var(--text-secondary)]">
                Sem dados de antecedência
              </div>
            )}
          </ChartPanel>
        </div>

      </div>
    </DashboardLayout>
  );
}