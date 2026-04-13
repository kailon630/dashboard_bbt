// hooks/useExport.ts
'use client';

import * as XLSX from 'xlsx';
import jsPDF from 'jspdf';
import autoTable from 'jspdf-autotable';

export function useExport() {
  
  /**
   * Exportar dados para Excel
   */
  const exportToExcel = (data: any, categoria: string) => {
    if (!data) {
      alert('Nenhum dado disponível para exportar');
      return;
    }

    // Criar workbook
    const wb = XLSX.utils.book_new();

    // Sheet 1: KPIs
    const kpisData = [
      ['KPI', 'Valor'],
      ['Custo Total', `R$ ${data.kpis.custoTotal.toLocaleString('pt-BR', { minimumFractionDigits: 2 })}`],
      ['Custo Médio', `R$ ${data.kpis.custoMedio.toLocaleString('pt-BR', { minimumFractionDigits: 2 })}`],
      ['Transações', data.kpis.transacoes],
      ['Passageiros/Hóspedes/Condutores', data.kpis.passageiros],
    ];
    const wsKpis = XLSX.utils.aoa_to_sheet(kpisData);
    XLSX.utils.book_append_sheet(wb, wsKpis, 'KPIs');

    // Sheet 2: Evolução Mensal
    if (data.evolucaoMensal && data.evolucaoMensal.length > 0) {
      const evolucaoData = [
        ['Mês', 'Valor'],
        ...data.evolucaoMensal.map((item: any) => [
          item.mes,
          item.valor
        ])
      ];
      const wsEvolucao = XLSX.utils.aoa_to_sheet(evolucaoData);
      XLSX.utils.book_append_sheet(wb, wsEvolucao, 'Evolução Mensal');
    }

    // Sheet 3: Top Empresas/Fornecedores
    if (data.topEmpresas && data.topEmpresas.length > 0) {
      const empresasData = [
        ['Empresa', 'Valor', 'Percentual'],
        ...data.topEmpresas.map((item: any) => [
          item.nome,
          item.valor,
          `${item.percentual.toFixed(2)}%`
        ])
      ];
      const wsEmpresas = XLSX.utils.aoa_to_sheet(empresasData);
      XLSX.utils.book_append_sheet(wb, wsEmpresas, 'Top Empresas');
    }

    // Sheet 4: Top Passageiros
    if (data.topPassageiros && data.topPassageiros.length > 0) {
      const passageirosData = [
        ['Passageiro', 'Valor', 'Percentual'],
        ...data.topPassageiros.map((item: any) => [
          item.nome,
          item.valor,
          `${item.percentual.toFixed(2)}%`
        ])
      ];
      const wsPassageiros = XLSX.utils.aoa_to_sheet(passageirosData);
      XLSX.utils.book_append_sheet(wb, wsPassageiros, 'Top Passageiros');
    }

    // Salvar arquivo
    const fileName = `dashboard-${categoria}-${new Date().toISOString().split('T')[0]}.xlsx`;
    XLSX.writeFile(wb, fileName);
  };

  /**
   * Exportar dados para PDF
   */
  const exportToPDF = (data: any, categoria: string) => {
    if (!data) {
      alert('Nenhum dado disponível para exportar');
      return;
    }

    const doc = new jsPDF();
    
    // Título
    doc.setFontSize(18);
    doc.text(`Dashboard ${categoria.toUpperCase()}`, 14, 20);
    
    doc.setFontSize(10);
    doc.text(`Gerado em: ${new Date().toLocaleDateString('pt-BR')}`, 14, 28);

    let yPosition = 40;

    // KPIs
    doc.setFontSize(14);
    doc.text('KPIs', 14, yPosition);
    yPosition += 5;

    autoTable(doc, {
      startY: yPosition,
      head: [['KPI', 'Valor']],
      body: [
        ['Custo Total', `R$ ${data.kpis.custoTotal.toLocaleString('pt-BR', { minimumFractionDigits: 2 })}`],
        ['Custo Médio', `R$ ${data.kpis.custoMedio.toLocaleString('pt-BR', { minimumFractionDigits: 2 })}`],
        ['Transações', data.kpis.transacoes.toString()],
        ['Passageiros', data.kpis.passageiros.toString()],
      ],
      theme: 'grid',
      headStyles: { fillColor: [30, 64, 175] },
    });

    yPosition = (doc as any).lastAutoTable.finalY + 15;

    // Top Empresas
    if (data.topEmpresas && data.topEmpresas.length > 0) {
      doc.setFontSize(14);
      doc.text('Top 10 Empresas/Fornecedores', 14, yPosition);
      yPosition += 5;

      autoTable(doc, {
        startY: yPosition,
        head: [['Empresa', 'Valor', 'Percentual']],
        body: data.topEmpresas.map((item: any) => [
          item.nome,
          `R$ ${item.valor.toLocaleString('pt-BR', { minimumFractionDigits: 2 })}`,
          `${item.percentual.toFixed(2)}%`
        ]),
        theme: 'grid',
        headStyles: { fillColor: [30, 64, 175] },
      });

      yPosition = (doc as any).lastAutoTable.finalY + 15;
    }

    // Salvar PDF
    const fileName = `dashboard-${categoria}-${new Date().toISOString().split('T')[0]}.pdf`;
    doc.save(fileName);
  };

  return { exportToExcel, exportToPDF };
}