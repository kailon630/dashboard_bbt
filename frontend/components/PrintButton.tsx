// components/PrintButton.tsx
'use client';

export default function PrintButton() {
  const handlePrint = () => {
    // Esconder elementos antes de imprimir
    const elementsToHide = document.querySelectorAll('aside, nav, button, .export-buttons');
    elementsToHide.forEach(el => {
      (el as HTMLElement).style.display = 'none';
    });

    // Aguardar um momento e imprimir
    setTimeout(() => {
      window.print();
      
      // Restaurar elementos após impressão
      setTimeout(() => {
        elementsToHide.forEach(el => {
          (el as HTMLElement).style.display = '';
        });
      }, 100);
    }, 100);
  };

  return (
    <button
      onClick={handlePrint}
      className="print:hidden fixed bottom-4 right-4 bg-blue-500 text-white px-4 py-2 rounded-lg shadow-lg hover:bg-blue-600 z-50"
      title="Imprimir (Ctrl+P)"
    >
      🖨️ Imprimir
    </button>
  );
}