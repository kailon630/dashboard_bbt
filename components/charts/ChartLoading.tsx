// components/charts/ChartLoading.tsx
export default function ChartLoading() {
  return (
    <div className="h-full flex items-center justify-center">
      <div className="text-center">
        <div className="animate-spin rounded-full h-12 w-12 border-b-2 border-[var(--hotel-primary)] mx-auto mb-4"></div>
        <p className="text-sm text-[var(--text-secondary)]">Carregando...</p>
      </div>
    </div>
  );
}