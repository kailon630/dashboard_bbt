// app/rodoviario/page.tsx
'use client';

import dynamic from 'next/dynamic';
import DashboardLayout from '@/components/layout/DashboardLayout';
import KPIGrid from '@/components/cards/KPIGrid';
import ChartPanel from '@/components/charts/ChartPanel';
import { useDashboardData } from '@/hooks/useDashboardData';

// Importações dinâmicas (sem SSR)
const BarChart = dynamic(() => import('@/components/charts/BarChart'), { ssr: false });
const ExportButtons = dynamic(() => import('@/components/ExportButtons'), { ssr: false });

export default function RodoviarioPage() {
  const { data, loading, error } = useDashboardData('rodoviario');

  // Aplicar filtros aos dados

  // Estado de loading
  if (loading) {
    return (
      <DashboardLayout category="rodoviario">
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
      <DashboardLayout category="rodoviario">
        <div className="text-center py-20">
          <p className="text-[var(--text-secondary)] text-lg mb-4">
            {error || 'Erro ao carregar dados de Rodoviário'}
          </p>
          <p className="text-[var(--text-secondary)] text-sm">
            Verifique se o backend está rodando e se você está autenticado.
          </p>
        </div>
      </DashboardLayout>
    );
  }

  // Preparar dados dos KPIs
  const kpis = [
    { label: 'Custo Total', value: data.kpis?.custoTotal || 0, format: 'currency' as const },
    { label: 'Média Passagem', value: data.kpis?.custoMedio || 0, format: 'currency' as const },
    { label: 'Transações', value: data.kpis?.transacoes || 0, format: 'number' as const },
    { label: 'Viajantes', value: data.kpis?.passageiros || 0, format: 'number' as const },
  ];

  // Preparar dados dos gráficos
  const evolucaoLabels = data.evolucaoMensal?.map((item: any) => item.mes) || [];
  const evolucaoData = data.evolucaoMensal?.map((item: any) => item.valor) || [];

  const empresasLabels = data.topEmpresas?.slice(0, 10).map((item: any) => item.nome) || [];
  const empresasData = data.topEmpresas?.slice(0, 10).map((item: any) => item.valor) || [];

  const centroCustosLabels = data.topCentroCustos?.slice(0, 10).map((item: any) => item.nome) || [];
  const centroCustosData = data.topCentroCustos?.slice(0, 10).map((item: any) => item.valor) || [];

  const passageirosLabels = data.topPassageiros?.slice(0, 10).map((item: any) => item.nome) || [];
  const passageirosData = data.topPassageiros?.slice(0, 10).map((item: any) => item.valor) || [];

  const cidadesLabels = data.topCidades?.slice(0, 10).map((item: any) => item.nome) || [];
  const cidadesData = data.topCidades?.slice(0, 10).map((item: any) => item.valor) || [];

  const clientesLabels = data.topClientes?.slice(0, 10).map((item: any) => item.nome) || [];
  const clientesData = data.topClientes?.slice(0, 10).map((item: any) => item.valor) || [];

  return (
    <DashboardLayout category="rodoviario">
      <ExportButtons data={data} categoria="rodoviario" />
      
      {/* KPIs */}
      <KPIGrid kpis={kpis} />

      {/* Grid de Gráficos - Layout 3x2 */}
      <div style={{ display: 'grid', gridTemplateColumns: 'repeat(3, 1fr)', gap: '24px' }}>
        {/* ✅ LINHA 1: Evolução Mensal - Custo por Empresa - Top 10 Passageiros */}
        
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

        {/* Top 10 Passageiros */}
        <ChartPanel title="Top 10 Passageiros">
          {passageirosLabels.length > 0 ? (
            <BarChart 
              labels={passageirosLabels}
              data={passageirosData}
              horizontal
              color="#1e40af"
            />
          ) : (
            <div className="flex items-center justify-center h-full text-[var(--text-secondary)]">
              Sem dados de passageiros
            </div>
          )}
        </ChartPanel>

        {/* ✅ LINHA 2: Top 10 Empresas Transportes - Top 10 Centro de Custos - Top 10 Cidades */}
        
        {/* Top 10 Empresas Transportes */}
        <ChartPanel title="Top 10 Empresas Transportes">
          {empresasLabels.length > 0 ? (
            <BarChart 
              labels={empresasLabels}
              data={empresasData}
              horizontal
              color="#1e40af"
            />
          ) : (
            <div className="flex items-center justify-center h-full text-[var(--text-secondary)]">
              Sem dados de empresas
            </div>
          )}
        </ChartPanel>

        {/* Top 10 Centro de Custos */}
        <ChartPanel title="Top 10 Centro de Custos">
          {centroCustosLabels.length > 0 ? (
            <BarChart 
              labels={centroCustosLabels}
              data={centroCustosData}
              horizontal
              color="#1e40af"
            />
          ) : (
            <div className="flex items-center justify-center h-full text-[var(--text-secondary)]">
              Sem dados de centro de custos
            </div>
          )}
        </ChartPanel>

        {/* Top 10 Cidades */}
        <ChartPanel title="Top 10 Cidades">
          {cidadesLabels.length > 0 ? (
            <BarChart 
              labels={cidadesLabels}
              data={cidadesData}
              horizontal
              color="#1e40af"
            />
          ) : (
            <div className="flex items-center justify-center h-full text-[var(--text-secondary)]">
              Sem dados de cidades
            </div>
          )}
        </ChartPanel>
      </div>
    </DashboardLayout>
  );
}