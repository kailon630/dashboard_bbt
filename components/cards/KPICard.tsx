// components/cards/KPICard.tsx
'use client';

interface KPICardProps {
  label: string;
  value: string | number;
  format?: 'currency' | 'number' | 'none';
}

export default function KPICard({ label, value, format = 'none' }: KPICardProps) {
  const formatValue = (val: string | number): string => {
    if (typeof val === 'string') return val;
    
    switch (format) {
      case 'currency':
        return new Intl.NumberFormat('pt-BR', {
          style: 'currency',
          currency: 'BRL',
          minimumFractionDigits: 0,
          maximumFractionDigits: 0
        }).format(val);
      
      case 'number':
        return new Intl.NumberFormat('pt-BR').format(val);
      
      default:
        return String(val);
    }
  };

  return (
    <div 
      className="transition-all"
      style={{
        backgroundColor: 'var(--kpi-bg)',
        border: '1px solid var(--border)',
        borderRadius: '12px',
        padding: '20px',
        boxShadow: '0 1px 3px rgba(0, 0, 0, 0.08)',
      }}
      onMouseEnter={(e) => {
        e.currentTarget.style.transform = 'translateY(-2px)';
        e.currentTarget.style.boxShadow = '0 4px 12px rgba(0, 0, 0, 0.12)';
      }}
      onMouseLeave={(e) => {
        e.currentTarget.style.transform = 'translateY(0)';
        e.currentTarget.style.boxShadow = '0 1px 3px rgba(0, 0, 0, 0.08)';
      }}
    >
      <div 
        className="text-sm font-medium mb-2"
        style={{ color: 'var(--text-secondary)' }}
      >
        {label}
      </div>
      <div 
        className="text-[32px] font-bold leading-tight"
        style={{ color: 'var(--text-primary)' }}
      >
        {formatValue(value)}
      </div>
    </div>
  );
}