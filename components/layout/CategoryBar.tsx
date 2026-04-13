// components/layout/CategoryBar.tsx
interface CategoryBarProps {
  category: 'hotel' | 'aereo' | 'carro' | 'rodoviario';
}

export default function CategoryBar({ category }: CategoryBarProps) {
  const categoryNames = {
    hotel: 'HOTEL',
    aereo: 'AÉREO',
    carro: 'CARRO',
    rodoviario: 'RODOVIÁRIO'
  };

  // ✅ Cor padrão azul para TODAS as categorias
  const categoryColors = {
    hotel: '#1e40af',
    aereo: '#1e40af',
    carro: '#1e40af',
    rodoviario: '#1e40af'
  };

  return (
    <div 
      className="fixed left-0 top-0 h-screen flex items-center justify-center z-50"
      style={{ 
        width: '45px',
        backgroundColor: categoryColors[category],
        boxShadow: '2px 0 12px rgba(0, 0, 0, 0.15)',
      }}>

      <h1 
        className="text-white font-bold text-xl uppercase"
        style={{
          writingMode: 'vertical-rl',
          textOrientation: 'mixed',
          letterSpacing: '8px',
          textShadow: '0 2px 4px rgba(0, 0, 0, 0.2)'
        }}
      >
        {categoryNames[category]}
      </h1>
    </div>
  );
}