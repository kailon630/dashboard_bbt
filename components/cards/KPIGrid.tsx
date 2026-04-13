// components/cards/KPIGrid.tsx
'use client';

import KPICard from './KPICard';

interface KPIData {
  label: string;
  value: string | number;
  format?: 'currency' | 'number' | 'none';
}

interface KPIGridProps {
  kpis: KPIData[];
}

export default function KPIGrid({ kpis }: KPIGridProps) {
  // Determinar número de colunas baseado na quantidade de KPIs
  const cols = kpis.length;
  
  return (
    <div 
      className="mb-8"
      style={{
        display: 'grid',
        gridTemplateColumns: `repeat(${cols}, 1fr)`,
        gap: '16px'
      }}
    >
      {kpis.map((kpi, index) => (
        <KPICard
          key={index}
          label={kpi.label}
          value={kpi.value}
          format={kpi.format}
        />
      ))}
    </div>
  );
}