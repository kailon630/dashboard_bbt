// components/TokenProvider.tsx
'use client';

import { useEffect } from 'react';

// ✅ CONFIGURE SEU TOKEN AQUI (apenas para desenvolvimento)
const DEV_TOKEN = process.env.NEXT_PUBLIC_API_TOKEN || '';

export default function TokenProvider({ children }: { children: React.ReactNode }) {
  useEffect(() => {
    // ✅ Configurar token no localStorage se não existir
    if (typeof window !== 'undefined') {
      const existingToken = localStorage.getItem('auth_token');
      
      if (!existingToken && DEV_TOKEN) {
        console.log('🔑 Configurando token de desenvolvimento...');
        localStorage.setItem('auth_token', DEV_TOKEN);
        console.log('✅ Token configurado com sucesso!');
      } else if (!existingToken) {
        console.warn('⚠️ Nenhum token encontrado. Configure NEXT_PUBLIC_API_TOKEN no .env.local');
      } else {
        console.log('✅ Token já existe no localStorage');
      }
    }
  }, []);

  return <>{children}</>;
}