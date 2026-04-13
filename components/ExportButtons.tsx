// components/ExportButtons.tsx
'use client';

import { useEffect } from 'react';
import { useExport } from '@/hooks/useExport';

interface ExportButtonsProps {
  data: any;
  categoria: string;
}

export default function ExportButtons({ data, categoria }: ExportButtonsProps) {
  const { exportToPDF } = useExport();

  useEffect(() => {
    // ✅ Garantir que está no cliente
    if (typeof window === 'undefined') return;

    const handleExportPDF = () => {
      console.log('📄 Exportando PDF...', { categoria, hasData: !!data });
      exportToPDF(data, categoria);
    };

    window.addEventListener('export-pdf', handleExportPDF);

    return () => {
      window.removeEventListener('export-pdf', handleExportPDF);
    };
  }, [data, categoria, exportToPDF]);

  return null;
}