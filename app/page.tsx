'use client';

import { useState, useEffect } from 'react';
import Link from 'next/link';
import { FaHotel, FaCarAlt, FaBus } from "react-icons/fa";
import { IoAirplane } from "react-icons/io5";
import BarChart from '@/components/charts/BarChart';
import ChartPanel from '@/components/charts/ChartPanel';
import ProtectedRoute from '@/components/ProtectedRoute';
import { api } from '@/lib/api';
import { useAuth } from '@/contexts/AuthContext';

function HomePageContent() {
  const { user, logout } = useAuth();
  const [allData, setAllData] = useState<any>({});
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    async function loadData() {
      try {
        console.log('📊 Carregando resumo do PostgreSQL...');

        // /api/summary lê apenas dados já persistidos no PostgreSQL.
        // Nunca aciona o WebService Wintour — se ainda não há dados salvos,
        // retorna zeros (o usuário deve acessar cada categoria primeiro para popular o banco).
        const summary = await api.summary();

        if (summary) {
          setAllData({
            aereo:      summary.aereo,
            hotel:      summary.hotel,
            carro:      summary.carro,
            rodoviario: summary.rodoviario,
          });
          console.log('✅ Resumo carregado do PostgreSQL');
        }
      } catch (error) {
        console.error('❌ Erro ao carregar resumo:', error);
      } finally {
        setLoading(false);
      }
    }

    loadData();
  }, []);

  if (loading) {
    return (
      <div style={{ 
        minHeight: '100vh', 
        backgroundColor: 'var(--background)',
        display: 'flex',
        alignItems: 'center',
        justifyContent: 'center'
      }}>
        <div style={{ textAlign: 'center' }}>
          <div style={{ fontSize: '48px', marginBottom: '16px' }}>⏳</div>
          <p style={{ color: 'var(--text-secondary)' }}>Carregando dados do dashboard...</p>
        </div>
      </div>
    );
  }

  // Calcular totais gerais
  const totalGeral = Object.values(allData).reduce((acc: number, catData: any) => {
    if (catData && catData.kpis) {
      return acc + (catData.kpis.custoTotal || 0);
    }
    return acc;
  }, 0);

  const totalTransacoes = Object.values(allData).reduce((acc: number, catData: any) => {
    if (catData && catData.kpis) {
      return acc + (catData.kpis.transacoes || 0);
    }
    return acc;
  }, 0);

  const consolidarEvolucaoMensal = () => {
    const mesesConsolidados: { [key: string]: number } = {};

    Object.values(allData).forEach((catData: any) => {
      if (catData && catData.evolucaoMensal) {
        catData.evolucaoMensal.forEach((item: any) => {
          const mes = item.mes;
          const valor = item.valor || 0;

          if (!mesesConsolidados[mes]) {
            mesesConsolidados[mes] = 0;
          }
          mesesConsolidados[mes] += valor;
        });
      }
    });

    const mesesOrdem = [
      'janeiro', 'fevereiro', 'março', 'abril', 'maio', 'junho',
      'julho', 'agosto', 'setembro', 'outubro', 'novembro', 'dezembro'
    ];

    return Object.entries(mesesConsolidados)
      .map(([mes, valor]) => ({ mes, valor }))
      .sort((a, b) => {
        const mesA = a.mes.toLowerCase().split(' ')[0];
        const mesB = b.mes.toLowerCase().split(' ')[0];
        const anoA = parseInt(a.mes.split(' ')[1]) || 0;
        const anoB = parseInt(b.mes.split(' ')[1]) || 0;

        if (anoA !== anoB) {
          return anoA - anoB;
        }
        return mesesOrdem.indexOf(mesA) - mesesOrdem.indexOf(mesB);
      });
  };

  const evolucaoConsolidada = consolidarEvolucaoMensal();
  const evolucaoLabels = evolucaoConsolidada.map(item => item.mes);
  const evolucaoData = evolucaoConsolidada.map(item => item.valor);

  const categorias = [
    {
      nome: 'Aéreo',
      href: '/aereo',
      icon: <IoAirplane />,
      color: '#1e40af',
      lightColor: '#3b82f6',
      data: allData.aereo,
    },
    {
      nome: 'Hotel',
      href: '/hotel',
      icon: <FaHotel />,
      color: '#1e40af',
      lightColor: '#3b82f6',
      data: allData.hotel,
    },
    {
      nome: 'Carro',
      href: '/carro',
      icon: <FaCarAlt />,
      color: '#1e40af',
      lightColor: '#3b82f6',
      data: allData.carro,
    },
    {
      nome: 'Rodoviário',
      href: '/rodoviario',
      icon: <FaBus />,
      color: '#1e40af',
      lightColor: '#3b82f6',
      data: allData.rodoviario,
    },
  ];

  return (
    <div style={{ minHeight: '100vh', backgroundColor: 'var(--background)' }}>
      <div style={{ marginLeft: '105px', padding: '32px 32px 32px 16px' }}>
        
        {/* Header com info do usuário */}
        <div style={{ marginBottom: '40px', display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
          <div>
            <h1 
              style={{ 
                fontSize: '32px', 
                fontWeight: 700, 
                color: 'var(--text-primary)',
                marginBottom: '8px',
                letterSpacing: '-0.025em'
              }}
            >
              Dashboard de Viagens Corporativas
            </h1>
            <p style={{ fontSize: '16px', color: 'var(--text-secondary)' }}>
              Bem-vindo, {user?.email || 'Usuário'}
            </p>
          </div>
          <button
            onClick={logout}
            style={{
              padding: '10px 20px',
              backgroundColor: '#ef4444',
              color: 'white',
              border: 'none',
              borderRadius: '8px',
              cursor: 'pointer',
              fontSize: '14px',
              fontWeight: 600,
            }}
          >
            Sair
          </button>
        </div>

        {/* KPIs Gerais */}
        <div style={{ display: 'grid', gridTemplateColumns: 'repeat(4, 1fr)', gap: '16px', marginBottom: '40px' }}>
          <div
            style={{
              backgroundColor: 'white',
              padding: '24px',
              borderRadius: '12px',
              border: '1px solid var(--border)',
              boxShadow: '0 1px 3px rgba(0,0,0,0.08)',
            }}
          >
            <div style={{ fontSize: '13px', color: 'var(--text-secondary)', fontWeight: 600, marginBottom: '8px' }}>
              Custo Total Geral
            </div>
            <div style={{ fontSize: '28px', fontWeight: 700, color: 'var(--text-primary)' }}>
              {new Intl.NumberFormat('pt-BR', { style: 'currency', currency: 'BRL' }).format(totalGeral)}
            </div>
          </div>

          <div
            style={{
              backgroundColor: 'white',
              padding: '24px',
              borderRadius: '12px',
              border: '1px solid var(--border)',
              boxShadow: '0 1px 3px rgba(0,0,0,0.08)',
            }}
          >
            <div style={{ fontSize: '13px', color: 'var(--text-secondary)', fontWeight: 600, marginBottom: '8px' }}>
              Total de Transações
            </div>
            <div style={{ fontSize: '28px', fontWeight: 700, color: 'var(--text-primary)' }}>
              {totalTransacoes.toLocaleString('pt-BR')}
            </div>
          </div>

          <div
            style={{
              backgroundColor: 'white',
              padding: '24px',
              borderRadius: '12px',
              border: '1px solid var(--border)',
              boxShadow: '0 1px 3px rgba(0,0,0,0.08)',
            }}
          >
            <div style={{ fontSize: '13px', color: 'var(--text-secondary)', fontWeight: 600, marginBottom: '8px' }}>
              Custo Médio/Transação
            </div>
            <div style={{ fontSize: '28px', fontWeight: 700, color: 'var(--text-primary)' }}>
              {new Intl.NumberFormat('pt-BR', { style: 'currency', currency: 'BRL' }).format(totalTransacoes > 0 ? totalGeral / totalTransacoes : 0)}
            </div>
          </div>

          <div
            style={{
              backgroundColor: 'white',
              padding: '24px',
              borderRadius: '12px',
              border: '1px solid var(--border)',
              boxShadow: '0 1px 3px rgba(0,0,0,0.08)',
            }}
          >
            <div style={{ fontSize: '13px', color: 'var(--text-secondary)', fontWeight: 600, marginBottom: '8px' }}>
              Categorias Ativas
            </div>
            <div style={{ fontSize: '28px', fontWeight: 700, color: 'var(--text-primary)' }}>
              {Object.values(allData).filter(d => d !== null).length}/4
            </div>
          </div>
        </div>

        {/* Gráfico de Evolução */}
        {evolucaoLabels.length > 0 && (
          <div style={{ marginBottom: '40px' }}>
            <ChartPanel title="Evolução Mensal - Todas as Categorias">
              <div style={{ height: '400px' }}>
                <BarChart 
                  labels={evolucaoLabels}
                  data={evolucaoData}
                  color="#1e40af"
                />
              </div>
            </ChartPanel>
          </div>
        )}

        {/* Cards de Categorias */}
        <div style={{ marginBottom: '32px' }}>
          <h2 
            style={{ 
              fontSize: '20px', 
              fontWeight: 600, 
              color: 'var(--text-primary)', 
              marginBottom: '24px',
            }}
          >
            Acesso Rápido por Categoria
          </h2>
          
          <div style={{ display: 'grid', gridTemplateColumns: 'repeat(2, 1fr)', gap: '24px' }}>
            {categorias.map((cat) => (
              <Link key={cat.href} href={cat.href} style={{ textDecoration: 'none' }}>
                <div
                  style={{
                    backgroundColor: 'white',
                    padding: '32px',
                    borderRadius: '12px',
                    border: '1px solid var(--border)',
                    boxShadow: '0 1px 3px rgba(0,0,0,0.08)',
                    cursor: 'pointer',
                  }}
                >
                  <div style={{ display: 'flex', alignItems: 'center', gap: '16px', marginBottom: '24px' }}>
                    <div 
                      style={{ 
                        fontSize: '32px', 
                        color: cat.color,
                        width: '56px',
                        height: '56px',
                        borderRadius: '12px',
                        backgroundColor: `${cat.color}15`,
                        display: 'flex',
                        alignItems: 'center',
                        justifyContent: 'center',
                      }}
                    >
                      {cat.icon}
                    </div>
                    <div>
                      <h3 style={{ fontSize: '24px', fontWeight: 700, color: 'var(--text-primary)' }}>
                        {cat.nome}
                      </h3>
                      <p style={{ fontSize: '14px', color: 'var(--text-secondary)' }}>
                        {cat.data && cat.data.kpis.transacoes > 0
                          ? `${cat.data.kpis.transacoes} transações`
                          : 'Acesse para carregar dados'}
                      </p>
                    </div>
                  </div>

                  {cat.data && (
                    <div style={{ display: 'grid', gridTemplateColumns: 'repeat(2, 1fr)', gap: '16px' }}>
                      <div>
                        <div style={{ fontSize: '12px', color: 'var(--text-secondary)', marginBottom: '4px' }}>
                          Custo Total
                        </div>
                        <div style={{ fontSize: '20px', fontWeight: 700, color: cat.color }}>
                          {new Intl.NumberFormat('pt-BR', { style: 'currency', currency: 'BRL' }).format(cat.data.kpis.custoTotal)}
                        </div>
                      </div>
                      <div>
                        <div style={{ fontSize: '12px', color: 'var(--text-secondary)', marginBottom: '4px' }}>
                          Custo Médio
                        </div>
                        <div style={{ fontSize: '20px', fontWeight: 700, color: cat.lightColor }}>
                          {new Intl.NumberFormat('pt-BR', { style: 'currency', currency: 'BRL' }).format(cat.data.kpis.custoMedio)}
                        </div>
                      </div>
                    </div>
                  )}
                </div>
              </Link>
            ))}
          </div>
        </div>
      </div>
    </div>
  );
}

export default function HomePage() {
  return (
    <ProtectedRoute>
      <HomePageContent />
    </ProtectedRoute>
  );
}