// components/layout/Sidebar.tsx
'use client';

import Link from 'next/link';
import { usePathname } from 'next/navigation';
import { FaHotel } from "react-icons/fa";
import { IoMdHome } from "react-icons/io";
import { FaCarAlt } from "react-icons/fa";
import { FaBus } from "react-icons/fa";
import { IoAirplane } from "react-icons/io5";
import { useFilters } from '@/contexts/FilterContext';

interface SidebarProps {
  collapsed: boolean;
  onToggle: () => void;
}

export default function Sidebar({ collapsed, onToggle }: SidebarProps) {
  const pathname = usePathname();
  const { periodo, cliente, setPeriodo, setCliente, periodosDisponiveis, clientesDisponiveis } = useFilters();

  const navItems = [
    { label: 'Home', href: '/', icon: <IoMdHome /> },
    { label: 'Hotel', href: '/hotel', icon: <FaHotel /> },
    { label: 'Aéreo', href: '/aereo', icon: <IoAirplane /> },
    { label: 'Carro', href: '/carro', icon: <FaCarAlt /> },
    { label: 'Rodoviário', href: '/rodoviario', icon: <FaBus />},
  ];

  return (
    <aside 
      className="fixed top-0 h-screen bg-white overflow-y-auto z-40 transition-all duration-300"
      style={{
        left: '45px',
        width: collapsed ? '60px' : '240px',
        borderRight: '1px solid var(--border)',
        boxShadow: '2px 0 12px rgba(0, 0, 0, 0.08)',
      }}
    >
      {/* Botão Toggle */}
      <div 
        style={{ 
          padding: collapsed ? '16px 0' : '16px',
          display: 'flex',
          justifyContent: collapsed ? 'center' : 'flex-end',
          borderBottom: '1px solid var(--border)'
        }}
      >
        <button
          onClick={onToggle}
          className="transition-all rounded-lg"
          style={{
            padding: '8px',
            border: '1px solid var(--border)',
            backgroundColor: 'white',
            cursor: 'pointer',
            display: 'flex',
            alignItems: 'center',
            justifyContent: 'center',
            color: 'var(--text-primary)',
          }}
          onMouseEnter={(e) => {
            e.currentTarget.style.backgroundColor = 'var(--kpi-bg)';
            e.currentTarget.style.borderColor = 'var(--hotel-primary)';
          }}
          onMouseLeave={(e) => {
            e.currentTarget.style.backgroundColor = 'white';
            e.currentTarget.style.borderColor = 'var(--border)';
          }}
          title={collapsed ? 'Expandir menu' : 'Recolher menu'}
        >
          <svg 
            width="20" 
            height="20" 
            viewBox="0 0 24 24" 
            fill="none" 
            stroke="currentColor" 
            strokeWidth="2"
            style={{
              transform: collapsed ? 'rotate(0deg)' : 'rotate(180deg)',
              transition: 'transform 0.3s'
            }}
          >
            <path strokeLinecap="round" strokeLinejoin="round" d="M13 5l7 7-7 7M5 5l7 7-7 7" />
          </svg>
        </button>
      </div>

      {/* Navegação */}
      <div style={{ padding: collapsed ? '16px 0' : '24px 16px' }}>
        {!collapsed && (
          <h2 
            className="uppercase tracking-wider mb-4"
            style={{
              fontSize: '11px',
              fontWeight: 700,
              color: 'var(--text-secondary)',
              letterSpacing: '1.5px',
              paddingLeft: '12px'
            }}
          >
            Navegação
          </h2>
        )}
        <nav>
          <ul style={{ listStyle: 'none' }}>
            {navItems.map((item) => {
              const isActive = pathname === item.href;
              return (
                <li 
                  key={item.href} 
                  style={{ marginBottom: '4px' }}
                  title={collapsed ? item.label : ''}
                >
                  <Link
                    href={item.href}
                    className="transition-all rounded-lg"
                    style={{
                      display: 'flex',
                      alignItems: 'center',
                      justifyContent: collapsed ? 'center' : 'flex-start',
                      gap: collapsed ? '0' : '12px',
                      padding: collapsed ? '12px 0' : '12px 16px',
                      fontSize: '14px',
                      fontWeight: isActive ? 600 : 500,
                      color: isActive ? 'var(--hotel-primary)' : 'var(--text-primary)',
                      backgroundColor: isActive ? 'var(--kpi-bg)' : 'transparent',
                      borderLeft: isActive ? '4px solid var(--hotel-primary)' : '4px solid transparent',
                      textDecoration: 'none',
                    }}
                    onMouseEnter={(e) => {
                      if (!isActive) {
                        e.currentTarget.style.backgroundColor = 'var(--kpi-bg)';
                      }
                    }}
                    onMouseLeave={(e) => {
                      if (!isActive) {
                        e.currentTarget.style.backgroundColor = 'transparent';
                      }
                    }}
                  >
                    <span style={{ fontSize: collapsed ? '20px' : '20px' }}>
                      {item.icon}
                    </span>
                    {!collapsed && <span>{item.label}</span>}
                  </Link>
                </li>
              );
            })}
          </ul>
        </nav>
      </div>

      {/* Mostrar filtros apenas quando expandida */}
      {!collapsed && (
        <>
          {/* Divisor */}
          <div style={{ 
            height: '1px', 
            backgroundColor: 'var(--border)', 
            margin: '0 16px' 
          }} />

          {/* Filtros */}
          <div style={{ padding: '24px 16px' }}>
            <h2 
              className="uppercase tracking-wider mb-4"
              style={{
                fontSize: '11px',
                fontWeight: 700,
                color: 'var(--text-secondary)',
                letterSpacing: '1.5px',
                paddingLeft: '12px'
              }}
            >
              Filtros
            </h2>
            
            <div style={{ display: 'flex', flexDirection: 'column', gap: '16px' }}>
              {/* ✅ PERÍODO DINÂMICO */}
              <div>
                <label 
                  className="block mb-2"
                  style={{
                    fontSize: '13px',
                    fontWeight: 500,
                    color: 'var(--text-secondary)',
                    paddingLeft: '4px'
                  }}
                >
                  Período
                </label>
                <select
                  value={periodo}
                  onChange={(e) => setPeriodo(e.target.value)}
                  className="w-full rounded-lg transition-all"
                  style={{
                    padding: '10px 12px',
                    border: '1px solid var(--border)',
                    fontSize: '14px',
                    color: 'var(--text-primary)',
                    backgroundColor: 'white',
                    cursor: 'pointer',
                    outline: 'none',
                  }}
                  onFocus={(e) => {
                    e.currentTarget.style.borderColor = 'var(--hotel-primary)';
                    e.currentTarget.style.boxShadow = '0 0 0 3px rgba(30, 64, 175, 0.1)';
                  }}
                  onBlur={(e) => {
                    e.currentTarget.style.borderColor = 'var(--border)';
                    e.currentTarget.style.boxShadow = 'none';
                  }}
                >
                  {periodosDisponiveis.map((p) => (
                    <option key={p} value={p}>{p}</option>
                  ))}
                </select>
              </div>

              {/* ✅ CLIENTE DINÂMICO */}
              <div>
                <label 
                  className="block mb-2"
                  style={{
                    fontSize: '13px',
                    fontWeight: 500,
                    color: 'var(--text-secondary)',
                    paddingLeft: '4px'
                  }}
                >
                  Cliente
                </label>
                <select
                  value={cliente}
                  onChange={(e) => setCliente(e.target.value)}
                  className="w-full rounded-lg transition-all"
                  style={{
                    padding: '10px 12px',
                    border: '1px solid var(--border)',
                    fontSize: '14px',
                    color: 'var(--text-primary)',
                    backgroundColor: 'white',
                    cursor: 'pointer',
                    outline: 'none',
                  }}
                  onFocus={(e) => {
                    e.currentTarget.style.borderColor = 'var(--hotel-primary)';
                    e.currentTarget.style.boxShadow = '0 0 0 3px rgba(30, 64, 175, 0.1)';
                  }}
                  onBlur={(e) => {
                    e.currentTarget.style.borderColor = 'var(--border)';
                    e.currentTarget.style.boxShadow = 'none';
                  }}
                >
                  {clientesDisponiveis.map((c) => (
                    <option key={c} value={c}>{c}</option>
                  ))}
                </select>
              </div>
            </div>
          </div>

          {/* Divisor */}
          <div style={{ 
            height: '1px', 
            backgroundColor: 'var(--border)', 
            margin: '0 16px' 
          }} />

          {/* Exportar */}
          <div style={{ padding: '24px 16px' }}>
            <h2 
              className="uppercase tracking-wider mb-4"
              style={{
                fontSize: '11px',
                fontWeight: 700,
                color: 'var(--text-secondary)',
                letterSpacing: '1.5px',
                paddingLeft: '12px'
              }}
            >
              Exportar
            </h2>
            <div style={{ display: 'flex', flexDirection: 'column', gap: '8px' }}>
              <button
                onClick={() => {
                  window.dispatchEvent(new CustomEvent('export-pdf'));
                }}
                className="block transition-all rounded-md text-left"
                style={{
                  padding: '8px 12px',
                  fontSize: '14px',
                  color: 'var(--text-secondary)',
                  textDecoration: 'none',
                  backgroundColor: 'transparent',
                  border: 'none',
                  cursor: 'pointer',
                  width: '100%'
                }}
                onMouseEnter={(e) => {
                  e.currentTarget.style.color = 'var(--hotel-primary)';
                  e.currentTarget.style.backgroundColor = 'var(--kpi-bg)';
                  e.currentTarget.style.paddingLeft = '16px';
                }}
                onMouseLeave={(e) => {
                  e.currentTarget.style.color = 'var(--text-secondary)';
                  e.currentTarget.style.backgroundColor = 'transparent';
                  e.currentTarget.style.paddingLeft = '12px';
                }}
              >
                → Exportar PDF
              </button>
            </div>
          </div>
        </>
      )}
    </aside>
  );
}