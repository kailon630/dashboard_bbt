// components/layout/DashboardLayout.tsx
'use client';

import { useState, useEffect } from 'react';
import CategoryBar from './CategoryBar';
import Sidebar from './Sidebar';

interface DashboardLayoutProps {
  category: 'hotel' | 'aereo' | 'carro' | 'rodoviario';
  children: React.ReactNode;
}

export default function DashboardLayout({ category, children }: DashboardLayoutProps) {
  const [sidebarCollapsed, setSidebarCollapsed] = useState(true);
  const [mobileSidebarOpen, setMobileSidebarOpen] = useState(false);
  const [isMobile, setIsMobile] = useState(false);

  useEffect(() => {
    const checkMobile = () => {
      setIsMobile(window.innerWidth < 1024);
    };
    
    checkMobile();
    window.addEventListener('resize', checkMobile);
    
    return () => window.removeEventListener('resize', checkMobile);
  }, []);

  return (
    <>
      {/* ========== ESTILOS DE IMPRESSÃO FINAIS ========== */}
      <style jsx global>{`
        @media print {
          /* Configuração da página */
          @page {
            size: A4 landscape;
            margin: 6mm;
          }

          /* Reset completo */
          * {
            -webkit-print-color-adjust: exact !important;
            print-color-adjust: exact !important;
            color-adjust: exact !important;
          }

          html, body {
            margin: 0 !important;
            padding: 0 !important;
            width: 100% !important;
            height: auto !important;
            overflow: visible !important;
          }

          /* OCULTAR elementos de navegação */
          aside,
          nav,
          button,
          .sidebar,
          .category-bar,
          [class*="sidebar"],
          [class*="category"],
          [role="navigation"],
          header,
          footer {
            display: none !important;
            visibility: hidden !important;
          }

          /* Main - Reset de margens */
          main {
            margin: 0 !important;
            margin-left: 0 !important;
            padding: 5mm 8mm !important;
            width: 100% !important;
            max-width: 100% !important;
          }

          /* Container interno */
          main > div {
            max-width: 100% !important;
            margin: 0 !important;
          }

          /* ===== KPIs ===== */
          /* Grid de KPIs - manter 5 ou 6 colunas conforme original */
          main > div > div:first-child {
            display: grid !important;
            gap: 6px !important;
            margin-bottom: 8px !important;
            page-break-inside: avoid !important;
            page-break-after: avoid !important;
          }

          /* KPI Cards - compactos */
          main > div > div:first-child > div {
            padding: 8px 10px !important;
            min-height: 60px !important;
            display: flex !important;
            flex-direction: column !important;
            justify-content: center !important;
          }

          /* Labels dos KPIs */
          main > div > div:first-child > div > * {
            font-size: 10px !important;
            line-height: 1.2 !important;
          }

          /* Valores dos KPIs */
          main > div > div:first-child > div > div:last-child {
            font-size: 15px !important;
            font-weight: 700 !important;
          }

          /* ===== GRÁFICOS ===== */
          /* MANTER GRID ORIGINAL - 3 colunas permanece 3 colunas */
          div[style*="grid-template-columns: repeat(3, 1fr)"],
          div[style*="repeat(3, 1fr)"] {
            display: grid !important;
            grid-template-columns: repeat(3, 1fr) !important;
            gap: 6px !important;
            margin-bottom: 6px !important;
          }

          /* Grid de 2 colunas permanece 2 colunas */
          div[style*="grid-template-columns: repeat(2, 1fr)"],
          div[style*="repeat(2, 1fr)"] {
            display: grid !important;
            grid-template-columns: repeat(2, 1fr) !important;
            gap: 6px !important;
            margin-bottom: 6px !important;
          }

          /* Evitar quebra entre linhas de gráficos */
          div[style*="flex-direction: column"] {
            page-break-inside: avoid !important;
          }

          /* Painéis de gráfico - ajustados para caber 3 por linha */
          div[style*="border-radius: 12px"] {
            page-break-inside: avoid !important;
            padding: 8px !important;
            margin: 0 !important;
            height: auto !important;
            min-height: 200px !important;
            max-height: 220px !important;
            box-shadow: none !important;
          }

          /* Títulos dos gráficos */
          div[style*="border-radius: 12px"] h2,
          div[style*="border-radius: 12px"] h3 {
            font-size: 11px !important;
            margin-bottom: 5px !important;
            padding-bottom: 3px !important;
            border-bottom-width: 2px !important;
          }

          /* Canvas - altura otimizada para 3 colunas */
          canvas {
            max-height: 165px !important;
            height: 165px !important;
            width: 100% !important;
          }

          /* Container de canvas */
          div[style*="flex: 1"] {
            height: auto !important;
            max-height: 165px !important;
            min-height: 150px !important;
          }

          /* ===== ESCALA OTIMIZADA PARA CABER TUDO ===== */
          body {
            transform: scale(0.92);
            transform-origin: top left;
            width: 108.7%;
          }

          /* Reduzir espaçamento vertical entre seções */
          div[style*="gap: 24px"] {
            gap: 6px !important;
          }

          /* Garantir que tudo caiba em 1 página */
          main {
            max-height: 100vh !important;
          }

          /* Ajuste fino para legendas e labels */
          svg text {
            font-size: 10px !important;
          }
        }
      `}</style>

      {/* Mobile Menu Button */}
      <button
        onClick={() => setMobileSidebarOpen(!mobileSidebarOpen)}
        className="fixed top-4 left-4 z-50 bg-white p-2 rounded-lg shadow-lg border lg:hidden print:hidden"
        style={{ display: isMobile ? 'block' : 'none' }}
      >
        <svg className="w-6 h-6" fill="none" stroke="currentColor" viewBox="0 0 24 24">
          {mobileSidebarOpen ? (
            <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M6 18L18 6M6 6l12 12" />
          ) : (
            <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M4 6h16M4 12h16M4 18h16" />
          )}
        </svg>
      </button>

      {/* Overlay para mobile */}
      {mobileSidebarOpen && (
        <div
          className="fixed inset-0 bg-black bg-opacity-50 z-30 lg:hidden print:hidden"
          onClick={() => setMobileSidebarOpen(false)}
        />
      )}

      <div className="print:hidden">
        <CategoryBar category={category} />
        <Sidebar 
          collapsed={sidebarCollapsed} 
          onToggle={() => setSidebarCollapsed(!sidebarCollapsed)} 
        />
      </div>

      {/* Main Content */}
      <main 
        className="min-h-screen transition-all duration-300"
        style={{
          marginLeft: sidebarCollapsed ? '105px' : '285px',
          padding: '24px 32px',
          backgroundColor: 'var(--background)',
          minWidth: 0,
        }}
      >
        <div style={{ maxWidth: '1800px', margin: '0 auto' }}>
          {children}
        </div>
      </main>
    </>
  );
}