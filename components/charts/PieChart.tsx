// components/charts/PieChart.tsx
'use client';

import { Pie, Doughnut } from 'react-chartjs-2';
import { Chart as ChartJS, ArcElement, Tooltip, Legend } from 'chart.js';
import ChartDataLabels from 'chartjs-plugin-datalabels';

ChartJS.register(ArcElement, Tooltip, Legend, ChartDataLabels); // ✅ ADICIONAR plugin

interface PieChartProps {
  labels: string[];
  data: number[];
  colors?: string[];
  type?: 'pie' | 'doughnut';
}

export default function PieChart({ labels, data, colors, type = 'pie' }: PieChartProps) {
  const defaultColors = [
    '#1e40af', // Azul
    '#10b981', // Verde
    '#f59e0b', // Laranja
    '#8b5cf6', // Roxo
    '#ef4444', // Vermelho
    '#06b6d4', // Cyan
    '#ec4899', // Pink
    '#6366f1', // Indigo
  ];

  const chartData = {
    labels,
    datasets: [{
      data,
      backgroundColor: colors || defaultColors.slice(0, data.length),
      borderColor: '#ffffff',
      borderWidth: 3,
    }]
  };

  const options = {
    responsive: true,
    maintainAspectRatio: false,
    cutout: type === 'doughnut' ? '65%' : undefined,
    plugins: {
      legend: {
        position: 'right' as const,
        labels: {
          font: {
            size: 12,
            family: 'Inter'
          },
          padding: 15,
          usePointStyle: true,
          boxWidth: 12,
        }
      },
      tooltip: {
        backgroundColor: 'rgba(15, 23, 42, 0.95)',
        padding: 12,
        borderRadius: 6,
        titleFont: {
          size: 13,
          weight: 'bold' as const
        },
        bodyFont: {
          size: 13
        },
        callbacks: {
          label: function(context: any) {
            const label = context.label || '';
            const value = context.parsed || 0;
            const total = context.dataset.data.reduce((a: number, b: number) => a + b, 0);
            const percentage = ((value / total) * 100).toFixed(1);
            
            return [
              label,
              'R$ ' + value.toLocaleString('pt-BR', {
                minimumFractionDigits: 2,
                maximumFractionDigits: 2
              }),
              `${percentage}% do total`
            ];
          }
        }
      },
      // ✅ ADICIONAR: Plugin de datalabels (valores sempre visíveis)
      datalabels: {
        color: '#ffffff',
        font: {
          size: 12,
          weight: 700
        },
        formatter: (value: any, context: any) => {
          const total = context.chart.data.datasets[0].data.reduce((a: number, b: number) => a + b, 0);
          const percentage = ((value / total) * 100).toFixed(1);
          
          // Só mostrar se percentual for maior que 5% (para não poluir)
          if (parseFloat(percentage) < 5) {
            return '';
          }
          
          return percentage + '%';
        },
        anchor: 'center' as const,
        align: 'center' as const,
      }
    }
  };

  return type === 'doughnut' 
    ? <Doughnut data={chartData} options={options} />
    : <Pie data={chartData} options={options} />;
}