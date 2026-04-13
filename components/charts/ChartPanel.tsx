// components/charts/ChartPanel.tsx
'use client';

interface ChartPanelProps {
  title: string;
  children: React.ReactNode;
}

export default function ChartPanel({ title, children }: ChartPanelProps) {
  return (
    <div 
      className="transition-all"
      style={{
        backgroundColor: 'white',
        border: '1px solid var(--border)',
        borderRadius: '12px',
        padding: '20px',
        boxShadow: '0 1px 3px rgba(0, 0, 0, 0.08)',
        display: 'flex',
        flexDirection: 'column',
        minHeight: '350px',
        height: '100%',
      }}
      onMouseEnter={(e) => {
        e.currentTarget.style.boxShadow = '0 4px 12px rgba(0, 0, 0, 0.1)';
      }}
      onMouseLeave={(e) => {
        e.currentTarget.style.boxShadow = '0 1px 3px rgba(0, 0, 0, 0.08)';
      }}
    >
      <h2 
        className="text-base font-semibold mb-4 pb-3"
        style={{
          color: 'var(--text-primary)',
          borderBottom: '3px solid var(--hotel-light)',
          flexShrink: 0,
        }}
      >
        {title}
      </h2>
      <div style={{ 
        flex: 1, 
        minHeight: 0,
        display: 'flex',
        alignItems: 'center',
        justifyContent: 'center',
      }}>
        {children}
      </div>
    </div>
  );
}