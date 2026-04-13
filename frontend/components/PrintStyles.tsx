// components/PrintStyles.tsx
'use client';

export default function PrintStyles() {
  return (
    <style jsx global>{`
      @media print {
        * {
          -webkit-print-color-adjust: exact !important;
          print-color-adjust: exact !important;
        }

        @page {
          size: A4 landscape;
          margin: 10mm;
        }

        /* Ocultar navegação e botões */
        aside,
        nav,
        button:not(.print-keep),
        [role="navigation"] {
          display: none !important;
        }

        /* Layout principal */
        body,
        main {
          width: 100% !important;
          max-width: none !important;
          margin: 0 !important;
          padding: 10mm !important;
          overflow: visible !important;
        }

        /* Forçar layout em grid */
        div[style*="grid"] {
          display: grid !important;
          page-break-inside: avoid !important;
        }

        /* Grid 2 colunas */
        div[style*="repeat(2, 1fr)"] {
          grid-template-columns: repeat(2, 1fr) !important;
          gap: 10px !important;
        }

        /* Grid 3 colunas vira 2 */
        div[style*="repeat(3, 1fr)"] {
          grid-template-columns: repeat(2, 1fr) !important;
          gap: 10px !important;
        }

        /* Evitar quebra de página */
        div[class*="panel"],
        div[class*="card"],
        canvas {
          page-break-inside: avoid !important;
          break-inside: avoid !important;
        }

        /* Ajustar altura dos gráficos */
        canvas {
          max-height: 250px !important;
          width: 100% !important;
        }

        /* Escalar conteúdo */
        #__next,
        body > div {
          zoom: 0.85;
        }
      }
    `}</style>
  );
}