// components/charts/BarChart.tsx
'use client';

import { Bar } from 'react-chartjs-2';
import {
  Chart as ChartJS,
  CategoryScale,
  LinearScale,
  BarElement,
  Title,
  Tooltip,
  Legend,
  ChartOptions
} from 'chart.js';
import ChartDataLabels from 'chartjs-plugin-datalabels';

// Registrar componentes do Chart.js
ChartJS.register(
  CategoryScale,
  LinearScale,
  BarElement,
  Title,
  Tooltip,
  Legend,
  ChartDataLabels
);

interface BarChartProps {
  labels: string[];
  data: number[];
  horizontal?: boolean;
  color?: string;
}

export default function BarChart({ 
  labels, 
  data, 
  horizontal = false,
  color = '#1e40af'
}: BarChartProps) {
  
  const chartData = {
    labels,
    datasets: [{
      label: 'Valor',
      data,
      backgroundColor: color,
      borderRadius: 4,
      barThickness: horizontal ? undefined : 60,
    }]
  };

  const options: ChartOptions<'bar'> = {
    indexAxis: horizontal ? 'y' : 'x',
    responsive: true,
    maintainAspectRatio: false,
    plugins: {
      legend: {
        display: false
      },
      tooltip: {
        backgroundColor: 'rgba(15, 23, 42, 0.95)',
        padding: 12,
        cornerRadius: 6,
        titleFont: {
          size: 13,
          weight: 'bold'
        },
        bodyFont: {
          size: 13
        },
        callbacks: {
          label: function(context) {
            const value = (horizontal ? context.parsed.x : context.parsed.y) || 0;
            
            const dataset = context.dataset.data as number[];
            const total = dataset.reduce((a, b) => {
              const numA = typeof a === 'number' ? a : 0;
              const numB = typeof b === 'number' ? b : 0;
              return numA + numB;
            }, 0);
            
            const percentage = total > 0 ? ((value / total) * 100).toFixed(1) : '0.0';
            
            return [
              'R$ ' + value.toLocaleString('pt-BR', {
                minimumFractionDigits: 2,
                maximumFractionDigits: 2
              }),
              `${percentage}% do total`
            ];
          }
        }
      },
      // ✅ LABELS DENTRO DAS BARRAS (nunca corta!)
      datalabels: {
        anchor: 'center', // Centraliza na barra
        align: 'center',  // Alinhamento central
        color: '#ffffff', // Branco para contraste
        font: {
          size: 12,
          weight: 700
        },
        formatter: (value: any) => {
          const numValue = typeof value === 'number' ? value : 0;
          if (numValue >= 1000) {
            return 'R$ ' + (numValue / 1000).toFixed(1) + 'k';
          }
          return 'R$ ' + numValue.toFixed(0);
        },
        // Adicionar fundo semi-transparente para melhor legibilidade
        backgroundColor: 'rgba(0, 0, 0, 0.2)',
        borderRadius: 4,
        padding: {
          top: 4,
          bottom: 4,
          left: 6,
          right: 6
        }
      }
    },
    scales: {
      y: {
        beginAtZero: true,
        grid: {
          color: 'rgba(0, 0, 0, 0.06)',
          display: true,
        },
        ticks: horizontal ? {
          font: {
            size: 11,
            family: 'Inter'
          },
          color: 'var(--text-primary)',
          padding: 8,
          autoSkip: false,
          maxRotation: 0,
          callback: function(value, index) {
            const label = this.getLabelForValue(index);
            return label.length > 25 ? label.substring(0, 22) + '...' : label;
          }
        } : {
          callback: function(value) {
            if (typeof value === 'number') {
              return 'R$ ' + (value / 1000).toFixed(0) + 'k';
            }
            return value;
          },
          font: {
            size: 11
          }
        }
      },
      x: {
        grid: {
          display: false,
        },
        ticks: horizontal ? {
          callback: function(value) {
            if (typeof value === 'number') {
              if (value >= 1000) {
                return 'R$ ' + (value / 1000).toFixed(1) + 'k';
              }
              return 'R$ ' + value.toFixed(0);
            }
            return value;
          },
          font: {
            size: 11
          },
          color: 'var(--text-secondary)',
        } : {
          font: {
            size: 11,
            family: 'Inter'
          },
          color: 'var(--text-primary)',
          maxRotation: 0,
          autoSkip: false,
        }
      }
    }
  };

  return <Bar data={chartData} options={options} />;
}