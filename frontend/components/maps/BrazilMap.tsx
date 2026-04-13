// components/maps/BrazilMap.tsx
'use client';

import { useEffect, useRef, useState } from 'react';

interface BrazilMapProps {
  data: { [uf: string]: number };
  color?: string;
}

export default function BrazilMap({ data, color = '#1e40af' }: BrazilMapProps) {
  const mapRef = useRef<HTMLDivElement>(null);
  const mapInstanceRef = useRef<any>(null);
  const [isLoading, setIsLoading] = useState(true);
  const [isMounted, setIsMounted] = useState(false);

  // Garantir que está no cliente
  useEffect(() => {
    setIsMounted(true);
  }, []);

  useEffect(() => {
    if (!isMounted || !mapRef.current || mapInstanceRef.current) return;

    // ✅ IMPORTAR APENAS O LEAFLET (sem o CSS)
    const initMap = async () => {
      const L = (await import('leaflet')).default;

      // Verificar se há dados
      const hasData = Object.keys(data).length > 0;
      
      if (!hasData) {
        setIsLoading(false);
        return;
      }

      // Criar mapa
      const map = L.map(mapRef.current!, {
        center: [-15, -52],
        zoom: 4,
        zoomControl: true,
        scrollWheelZoom: true,
        dragging: true,
        attributionControl: false
      });

      mapInstanceRef.current = map;

      // Adicionar camada base
      L.tileLayer('https://{s}.basemaps.cartocdn.com/light_all/{z}/{x}/{y}{r}.png', {
        maxZoom: 19
      }).addTo(map);

      // Carregar GeoJSON do Brasil
      fetch('https://raw.githubusercontent.com/codeforamerica/click_that_hood/master/public/data/brazil-states.geojson')
        .then(response => response.json())
        .then(geojson => {
          // Calcular min e max valores
          const values = Object.values(data).filter((v): v is number => typeof v === 'number' && v > 0);
          const minValue = Math.min(...values);
          const maxValue = Math.max(...values);

          // Função para obter cor baseada no valor
          const getColor = (value: number) => {
            if (value === 0 || !value) return '#f8fafc';
            
            const normalized = (value - minValue) / (maxValue - minValue);
            
            const hexToRgb = (hex: string) => {
              const result = /^#?([a-f\d]{2})([a-f\d]{2})([a-f\d]{2})$/i.exec(hex);
              return result ? {
                r: parseInt(result[1], 16),
                g: parseInt(result[2], 16),
                b: parseInt(result[3], 16)
              } : { r: 0, g: 0, b: 0 };
            };

            const baseColor = hexToRgb(color);
            const lightColor = { r: 240, g: 249, b: 255 };
            
            const r = Math.round(lightColor.r + (baseColor.r - lightColor.r) * normalized);
            const g = Math.round(lightColor.g + (baseColor.g - lightColor.g) * normalized);
            const b = Math.round(lightColor.b + (baseColor.b - lightColor.b) * normalized);
            
            return `rgb(${r}, ${g}, ${b})`;
          };

          const formatValue = (value: number) => {
            return new Intl.NumberFormat('pt-BR', {
              style: 'currency',
              currency: 'BRL',
              minimumFractionDigits: 0,
              maximumFractionDigits: 0
            }).format(value);
          };

          const formatValueShort = (value: number) => {
            if (value >= 1000) {
              return 'R$ ' + (value / 1000).toFixed(1) + 'k';
            }
            return 'R$ ' + value.toFixed(0);
          };

          const style = (feature: any) => {
            const uf = feature.properties.sigla || feature.properties.name;
            const value = data[uf] || 0;
            
            return {
              fillColor: getColor(value),
              weight: 1,
              opacity: 1,
              color: '#e2e8f0',
              fillOpacity: 0.8
            };
          };

          const labelMarkers: any[] = [];

          const onEachFeature = (feature: any, layer: any) => {
            const uf = feature.properties.sigla || feature.properties.name;
            const stateName = feature.properties.name;
            const value = data[uf] || 0;
            
            layer.bindTooltip(
              `<strong>${stateName}</strong><br/>${value > 0 ? formatValue(value) : 'Sem dados'}`,
              { sticky: true }
            );

            layer.on({
              mouseover: (e: any) => {
                const layer = e.target;
                layer.setStyle({
                  weight: 2,
                  color: color,
                  fillOpacity: 1
                });
              },
              mouseout: (e: any) => {
                geoJsonLayer.resetStyle(e.target);
              }
            });

            if (value > 0 && layer.getBounds) {
              const bounds = layer.getBounds();
              const center = bounds.getCenter();

              const labelIcon = L.divIcon({
                className: 'state-value-label',
                html: `
                  <div style="
                    background-color: rgba(255, 255, 255, 0.95);
                    padding: 4px 8px;
                    border-radius: 4px;
                    font-size: 11px;
                    font-weight: 700;
                    color: ${color};
                    border: 1px solid ${color};
                    box-shadow: 0 2px 4px rgba(0,0,0,0.1);
                    white-space: nowrap;
                    text-align: center;
                    pointer-events: none;
                  ">
                    ${formatValueShort(value)}
                  </div>
                `,
                iconSize: [0, 0],
                iconAnchor: [0, 0]
              });

              const marker = L.marker(center, { 
                icon: labelIcon,
                interactive: false
              }).addTo(map);

              labelMarkers.push(marker);
            }
          };

          const geoJsonLayer = L.geoJSON(geojson, {
            style: style,
            onEachFeature: onEachFeature
          }).addTo(map);

          map.fitBounds(geoJsonLayer.getBounds());

          const legend = L.Control.extend({
            onAdd: () => {
              const div = L.DomUtil.create('div', 'info legend');
              div.style.backgroundColor = 'white';
              div.style.padding = '12px 16px';
              div.style.borderRadius = '8px';
              div.style.boxShadow = '0 2px 8px rgba(0,0,0,0.1)';
              div.style.border = '1px solid #e2e8f0';
              div.style.fontSize = '12px';
              
              div.innerHTML = `
                <div style="font-weight: 600; margin-bottom: 8px; color: #0f172a;">
                  Escala de Custos
                </div>
                <div style="display: flex; align-items: center; gap: 12px;">
                  <div style="
                    width: 120px; 
                    height: 12px; 
                    background: linear-gradient(to right, #f0f9ff, ${color}); 
                    border-radius: 4px;
                    border: 1px solid #e2e8f0;
                  "></div>
                  <div style="display: flex; gap: 8px; font-size: 11px; color: #64748b;">
                    <span>${formatValue(minValue)}</span>
                    <span>→</span>
                    <span>${formatValue(maxValue)}</span>
                  </div>
                </div>
              `;
              
              return div;
            }
          });
          
          const legendControl = new legend();
          legendControl.addTo(map);
          
          setIsLoading(false);
        })
        .catch(error => {
          console.error('Erro ao carregar GeoJSON:', error);
          setIsLoading(false);
        });
    };

    initMap();

    return () => {
      if (mapInstanceRef.current) {
        mapInstanceRef.current.remove();
        mapInstanceRef.current = null;
      }
    };
  }, [data, color, isMounted]);

  const hasData = Object.keys(data).length > 0;

  if (!isMounted) {
    return (
      <div className="flex items-center justify-center h-full text-[var(--text-secondary)]">
        Carregando mapa...
      </div>
    );
  }

  if (!hasData && !isLoading) {
    return (
      <div className="flex items-center justify-center h-full text-[var(--text-secondary)]">
        Sem dados de UF disponíveis
      </div>
    );
  }

  return (
    <div style={{ position: 'relative', width: '100%', height: '100%' }}>
      {isLoading && (
        <div className="absolute inset-0 flex items-center justify-center bg-white bg-opacity-75 z-10">
          <div className="text-[var(--text-secondary)]">Carregando mapa...</div>
        </div>
      )}
      <div 
        ref={mapRef} 
        style={{ 
          width: '100%', 
          height: '100%',
          borderRadius: '8px',
          overflow: 'hidden'
        }} 
      />
      
      <style jsx global>{`
        .state-value-label {
          background: transparent !important;
          border: none !important;
          box-shadow: none !important;
        }
      `}</style>
    </div>
  );
}