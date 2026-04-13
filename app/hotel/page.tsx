'use client';

import DashboardLayout from '@/components/layout/DashboardLayout';
import KPIGrid from '@/components/cards/KPIGrid';
import ChartPanel from '@/components/charts/ChartPanel';
import BarChart from '@/components/charts/BarChart';
import ExportButtons from '@/components/ExportButtons';
import ProtectedRoute from '@/components/ProtectedRoute';
import { useDashboardData } from '@/hooks/useDashboardData';

function HotelPageContent() {
  const { data, loading, error } = useDashboardData('hotel');

  // Loading state
  if (loading) {
    return (
      <DashboardLayout category="hotel">
        <div className="flex items-center justify-center h-screen">
          <div className="text-center">
            <div className="text-4xl mb-4">⏳</div>
            <p className="text-[var(--text-secondary)]">Carregando dados de hotel...</p>
          </div>
        </div>
      </DashboardLayout>
    );
  }

  // Error state
  if (error || !data) {
    return (
      <DashboardLayout category="hotel">
        <div className="text-center py-20">
          <div className="text-6xl mb-4">⚠️</div>
          <p className="text-[var(--text-secondary)] text-lg mb-4">
            {error || 'Erro ao carregar dados de Hotel'}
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

  // ✅ Preparar dados dos KPIs
  const kpis = [
    { label: 'Custo Total', value: data.kpis.custoTotal, format: 'currency' as const },
    { label: 'Custo Médio', value: data.kpis.custoMedio, format: 'currency' as const },
    { label: 'Economia', value: data.kpis.economia || 0, format: 'currency' as const },
    { label: 'Transações', value: data.kpis.transacoes, format: 'number' as const },
    { label: 'Hóspedes', value: data.kpis.passageiros, format: 'number' as const },
  ];

  // ✅ Preparar dados dos gráficos
  const evolucaoLabels = data.evolucaoMensal?.map((item: any) => item.mes) || [];
  const evolucaoData = data.evolucaoMensal?.map((item: any) => item.valor) || [];

  const hoteisLabels = data.topEmpresas?.slice(0, 10).map((item: any) => item.nome) || [];
  const hoteisData = data.topEmpresas?.slice(0, 10).map((item: any) => item.valor) || [];

  const topCidadesLabels = data.topCidades?.slice(0, 10).map((item: any) => item.nome) || [];
  const topCidadesData = data.topCidades?.slice(0, 10).map((item: any) => item.valor) || [];

  // ⚠️ Campos que o backend ainda não retorna - usar arrays vazios
  const centroCustosLabels = data.topCentroCustos?.slice(0, 10).map((item: any) => item.nome) || [];
  const centroCustosData = data.topCentroCustos?.slice(0, 10).map((item: any) => item.valor) || [];

  const hospedesLabels = data.topPassageiros?.slice(0, 10).map((item: any) => item.nome) || [];
  const hospedesData = data.topPassageiros?.slice(0, 10).map((item: any) => item.valor) || [];

  const clientesLabels = data.topClientes?.slice(0, 10).map((item: any) => item.nome) || [];
  const clientesData = data.topClientes?.slice(0, 10).map((item: any) => item.valor) || [];

  return (
    <DashboardLayout category="hotel">
      <ExportButtons data={data} categoria="hotel" />
      
      {/* KPIs */}
      <KPIGrid kpis={kpis} />

      {/* Grid de Gráficos - Layout 3x2 */}
      <div style={{ display: 'grid', gridTemplateColumns: 'repeat(3, 1fr)', gap: '24px' }}>
        
        {/* LINHA 1 */}
        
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
              Em desenvolvimento
            </div>
          )}
        </ChartPanel>

        {/* Top 10 Hotéis */}
        <ChartPanel title="Top 10 Hotéis">
          {hoteisLabels.length > 0 ? (
            <BarChart 
              labels={hoteisLabels}
              data={hoteisData}
              horizontal
              color="#1e40af"
            />
          ) : (
            <div className="flex items-center justify-center h-full text-[var(--text-secondary)]">
              Sem dados de hotéis
            </div>
          )}
        </ChartPanel>

        {/* LINHA 2 */}
        
        {/* Top 10 Hóspedes */}
        <ChartPanel title="Top 10 Hóspedes">
          {hospedesLabels.length > 0 ? (
            <BarChart 
              labels={hospedesLabels}
              data={hospedesData}
              horizontal
              color="#1e40af"
            />
          ) : (
            <div className="flex items-center justify-center h-full text-[var(--text-secondary)]">
              Em desenvolvimento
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
              Em desenvolvimento
            </div>
          )}
        </ChartPanel>

        {/* Top 10 Cidades */}
        <ChartPanel title="Top 10 Cidades">
          {topCidadesLabels.length > 0 ? (
            <BarChart 
              labels={topCidadesLabels}
              data={topCidadesData}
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

      {/* Info sobre dados */}
      <div style={{ 
        marginTop: '32px', 
        padding: '16px', 
        backgroundColor: '#f0f9ff', 
        borderRadius: '8px',
        border: '1px solid #bfdbfe'
      }}>
        <p style={{ fontSize: '14px', color: '#1e40af' }}>
          📊 Exibindo {data.totalTransacoes} transações de hotel • 
          Última atualização: {new Date().toLocaleString('pt-BR')}
        </p>
      </div>
    </DashboardLayout>
  );
}

export default function HotelPage() {
  return (
    <ProtectedRoute>
      <HotelPageContent />
    </ProtectedRoute>
  );
}
