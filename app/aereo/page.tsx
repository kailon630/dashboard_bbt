// app/aereo/page.tsx
'use client';

import dynamic from 'next/dynamic';
import DashboardLayout from '@/components/layout/DashboardLayout';
import KPIGrid from '@/components/cards/KPIGrid';
import ChartPanel from '@/components/charts/ChartPanel';
import { useDashboardData } from '@/hooks/useDashboardData';

// ✅ Importações dinâmicas (sem SSR)
const BarChart = dynamic(() => import('@/components/charts/BarChart'), { ssr: false });
const ExportButtons = dynamic(() => import('@/components/ExportButtons'), { ssr: false });

export default function AereoPage() {
  const { data, loading, error } = useDashboardData('aereo');

  // Estado de loading
  if (loading) {
    return (
      <DashboardLayout category="aereo">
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
      <DashboardLayout category="aereo">
        <div className="text-center py-20">
          <p className="text-[var(--text-secondary)] text-lg mb-4">
            {error || 'Erro ao carregar dados de Aéreo'}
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

  // Preparar dados dos KPIs - 6 KPIs com Economia
  const kpis = [
    { label: 'Custo Total', value: data.kpis.custoTotal, format: 'currency' as const },
    { label: 'Custo Médio', value: data.kpis.custoMedio, format: 'currency' as const },
    { label: 'Economia', value: data.kpis.economia || 0, format: 'currency' as const },
    { label: 'Taxas', value: data.kpis.totalTaxas || 0, format: 'currency' as const },
    { label: 'Transações', value: data.kpis.transacoes, format: 'number' as const },
    { label: 'Viajantes', value: data.kpis.passageiros, format: 'number' as const },
  ];

  // Preparar dados dos gráficos
  const evolucaoLabels = data.evolucaoMensal?.map((item: any) => item.mes) || [];
  const evolucaoData = data.evolucaoMensal?.map((item: any) => item.valor) || [];

  // ✅ Top 10 Companhias Aéreas
  const companhiasLabels = data.topEmpresas?.slice(0, 10).map((item: any) => item.nome) || [];
  const companhiasData = data.topEmpresas?.slice(0, 10).map((item: any) => item.valor) || [];

  // ✅ Top 10 Passageiros
  const passageirosLabels = data.topPassageiros?.slice(0, 10).map((item: any) => item.nome) || [];
  const passageirosData = data.topPassageiros?.slice(0, 10).map((item: any) => item.valor) || [];

  // ✅ Top 10 Centro de Custos
  const centroCustosLabels = data.topCentroCustos?.slice(0, 10).map((item: any) => item.nome) || [];
  const centroCustosData = data.topCentroCustos?.slice(0, 10).map((item: any) => item.valor) || [];

  // ✅ Top 10 Rotas (específico de aéreo)
  const rotasLabels = data.topRotas?.map((item: any) => item.nome) || [];
  const rotasData = data.topRotas?.map((item: any) => item.valor) || [];

  // ✅ Top 10 Empresas (Clientes)
  const empresasClientesLabels = data.topClientes?.slice(0, 10).map((item: any) => item.nome) || [];
  const empresasClientesData = data.topClientes?.slice(0, 10).map((item: any) => item.valor) || [];

  return (
    <DashboardLayout category="aereo">
      {/* Componente invisível que escuta eventos de exportação */}
      <ExportButtons data={data} categoria="aereo" />
      
      {/* KPIs */}
      <KPIGrid kpis={kpis} />

      {/* Grid de Gráficos */}
      <div style={{ display: 'flex', flexDirection: 'column', gap: '24px' }}>
        
        {/* ✅ LINHA 1: Evolução Mensal - Custo Por Empresa - Top 10 Rotas */}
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

          {/* Custos Por Empresas */}
          <ChartPanel title="Custos Por Empresas">
            {empresasClientesLabels.length > 0 ? (
              <BarChart 
                labels={empresasClientesLabels}
                data={empresasClientesData}
                horizontal
                color="#1e40af"
              />
            ) : (
              <div className="flex items-center justify-center h-full text-[var(--text-secondary)]">
                Sem dados de empresas
              </div>
            )}
          </ChartPanel>

          {/* Top 10 Rotas Mais Usadas */}
          <ChartPanel title="Top 10 Rotas Mais Usadas">
            {rotasLabels.length > 0 ? (
              <BarChart 
                labels={rotasLabels}
                data={rotasData}
                horizontal
                color="#1e40af"
              />
            ) : (
              <div className="flex items-center justify-center h-full text-[var(--text-secondary)]">
                Sem dados de rotas
              </div>
            )}
          </ChartPanel>
        </div>

        {/* ✅ LINHA 2: Top 10 Centro de Custos - Top 10 Passageiros - Top 10 Companhias Aéreas */}
        <div style={{ display: 'grid', gridTemplateColumns: 'repeat(3, 1fr)', gap: '24px' }}>
          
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

          {/* Top 10 Companhias Aéreas */}
          <ChartPanel title="Top 10 Companhias Aéreas">
            {companhiasLabels.length > 0 ? (
              <BarChart 
                labels={companhiasLabels}
                data={companhiasData}
                horizontal
                color="#1e40af"
              />
            ) : (
              <div className="flex items-center justify-center h-full text-[var(--text-secondary)]">
                Sem dados de companhias
              </div>
            )}
          </ChartPanel>
        </div>
      </div>
    </DashboardLayout>
  );
}