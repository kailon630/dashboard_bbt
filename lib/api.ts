// lib/api.ts
import { transformBackendData, transformSummaryData } from './dataTransform';

const API_BASE_URL = process.env.NEXT_PUBLIC_API_URL || 'http://localhost:8080';

function getAuthHeaders(): HeadersInit {
  const headers: HeadersInit = { 'Content-Type': 'application/json' };
  try {
    const token = localStorage.getItem('token');
    if (token) headers['Authorization'] = `Bearer ${token}`;
  } catch {
    // localStorage não disponível em SSR — continua sem token
  }
  return headers;
}

async function fetchWithAuth(url: string) {
  const response = await fetch(url, { headers: getAuthHeaders() });
  if (!response.ok) {
    throw new Error(`API Error: ${response.status} ${response.statusText}`);
  }
  const data = await response.json();
  return transformBackendData(data);
}

async function fetchSummaryWithAuth(url: string) {
  const response = await fetch(url, { headers: getAuthHeaders() });
  if (!response.ok) {
    throw new Error(`API Error: ${response.status} ${response.statusText}`);
  }
  const data = await response.json();
  return transformSummaryData(data);
}

export interface CategoriaParams {
  // Período completo (mês): usa data_inicio + data_fim (backend faz dia-a-dia com batch-skip)
  dataInicio?: string; // DD/MM/YYYY
  dataFim?: string;    // DD/MM/YYYY
  // Dia específico (opcional; sem parâmetro o backend usa ontem)
  data?: string;       // DD/MM/YYYY
}

function buildCategoriaUrl(base: string, params?: CategoriaParams): string {
  if (!params) return base;
  const q = new URLSearchParams();
  if (params.dataInicio && params.dataFim) {
    q.set('data_inicio', params.dataInicio);
    q.set('data_fim', params.dataFim);
  } else if (params.data) {
    q.set('data', params.data);
  }
  const qs = q.toString();
  return qs ? `${base}?${qs}` : base;
}

export const api = {
  hotel: (params?: CategoriaParams) =>
    fetchWithAuth(buildCategoriaUrl(`${API_BASE_URL}/api/hotel`, params)),

  aereo: (params?: CategoriaParams) =>
    fetchWithAuth(buildCategoriaUrl(`${API_BASE_URL}/api/aereo`, params)),

  carro: (params?: CategoriaParams) =>
    fetchWithAuth(buildCategoriaUrl(`${API_BASE_URL}/api/carro`, params)),

  rodoviario: (params?: CategoriaParams) =>
    fetchWithAuth(buildCategoriaUrl(`${API_BASE_URL}/api/rodoviario`, params)),

  // Resumo da home — lê apenas dados já persistidos no PostgreSQL.
  // Nunca aciona o WebService Wintour.
  summary: () => fetchSummaryWithAuth(`${API_BASE_URL}/api/summary`),
};
