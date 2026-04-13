// app/config/page.tsx
'use client';

import { useState, useEffect } from 'react';

export default function ConfigPage() {
  const [token, setToken] = useState('');
  const [currentToken, setCurrentToken] = useState('');
  const [message, setMessage] = useState('');

  useEffect(() => {
    // Carregar token atual do localStorage
    const stored = localStorage.getItem('auth_token');
    if (stored) {
      setCurrentToken(stored);
      setToken(stored);
    }
  }, []);

  const handleSave = () => {
    if (!token.trim()) {
      setMessage('❌ Token não pode estar vazio');
      return;
    }

    localStorage.setItem('auth_token', token);
    setCurrentToken(token);
    setMessage('✅ Token salvo com sucesso! Recarregue a página.');
    
    setTimeout(() => {
      window.location.reload();
    }, 1500);
  };

  const handleClear = () => {
    localStorage.removeItem('auth_token');
    setToken('');
    setCurrentToken('');
    setMessage('🗑️ Token removido');
  };

  const handleTest = async () => {
    setMessage('🔄 Testando token...');
    
    try {
      const response = await fetch('http://localhost:8080/api/hotel', {
        headers: {
          'Authorization': `Bearer ${token}`,
          'Content-Type': 'application/json',
        }
      });

      if (response.ok) {
        setMessage('✅ Token válido! API respondeu com sucesso.');
      } else {
        setMessage(`❌ Token inválido. Erro ${response.status}: ${response.statusText}`);
      }
    } catch (error: any) {
      setMessage(`❌ Erro ao testar: ${error.message}`);
    }
  };

  return (
    <div style={{ 
      padding: '40px', 
      maxWidth: '800px', 
      margin: '0 auto',
      fontFamily: 'system-ui, sans-serif'
    }}>
      <h1 style={{ fontSize: '32px', marginBottom: '10px' }}>
        🔑 Configuração de Token
      </h1>
      
      <p style={{ 
        color: '#666', 
        marginBottom: '30px',
        fontSize: '14px'
      }}>
        Configure o token de autenticação para acessar a API do backend.
      </p>

      {/* Status atual */}
      <div style={{
        padding: '20px',
        backgroundColor: currentToken ? '#d4edda' : '#f8d7da',
        border: `1px solid ${currentToken ? '#c3e6cb' : '#f5c6cb'}`,
        borderRadius: '8px',
        marginBottom: '30px'
      }}>
        <strong style={{ display: 'block', marginBottom: '10px' }}>
          Status: {currentToken ? '✅ Token Configurado' : '❌ Token Não Configurado'}
        </strong>
        {currentToken && (
          <code style={{ 
            fontSize: '12px', 
            wordBreak: 'break-all',
            backgroundColor: 'white',
            padding: '10px',
            display: 'block',
            borderRadius: '4px'
          }}>
            {currentToken.substring(0, 50)}...
          </code>
        )}
      </div>

      {/* Instruções */}
      <div style={{
        padding: '20px',
        backgroundColor: '#e7f3ff',
        border: '1px solid #b3d9ff',
        borderRadius: '8px',
        marginBottom: '30px',
        fontSize: '14px'
      }}>
        <strong>📝 Como obter o token:</strong>
        <ol style={{ marginTop: '10px', marginBottom: '0', paddingLeft: '20px' }}>
          <li>No servidor onde o backend está rodando, execute: <code>echo $TOKEN</code></li>
          <li>Copie o valor que aparecer</li>
          <li>Cole no campo abaixo</li>
          <li>Clique em "Salvar Token"</li>
        </ol>
      </div>

      {/* Formulário */}
      <div style={{ marginBottom: '30px' }}>
        <label style={{ 
          display: 'block', 
          marginBottom: '10px',
          fontWeight: 600,
          fontSize: '14px'
        }}>
          Token de Autenticação:
        </label>
        
        <textarea
          value={token}
          onChange={(e) => setToken(e.target.value)}
          placeholder="Cole seu token aqui (ex: eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...)"
          style={{
            width: '100%',
            minHeight: '120px',
            padding: '12px',
            border: '1px solid #ddd',
            borderRadius: '8px',
            fontSize: '13px',
            fontFamily: 'monospace',
            resize: 'vertical'
          }}
        />
      </div>

      {/* Mensagem */}
      {message && (
        <div style={{
          padding: '15px',
          backgroundColor: message.includes('✅') ? '#d4edda' : 
                          message.includes('❌') ? '#f8d7da' : 
                          '#fff3cd',
          border: `1px solid ${message.includes('✅') ? '#c3e6cb' : 
                               message.includes('❌') ? '#f5c6cb' : 
                               '#ffeeba'}`,
          borderRadius: '8px',
          marginBottom: '20px',
          fontSize: '14px'
        }}>
          {message}
        </div>
      )}

      {/* Botões */}
      <div style={{ 
        display: 'flex', 
        gap: '10px',
        flexWrap: 'wrap'
      }}>
        <button
          onClick={handleSave}
          disabled={!token.trim()}
          style={{
            padding: '12px 24px',
            backgroundColor: token.trim() ? '#007bff' : '#ccc',
            color: 'white',
            border: 'none',
            borderRadius: '8px',
            cursor: token.trim() ? 'pointer' : 'not-allowed',
            fontWeight: 600,
            fontSize: '14px'
          }}
        >
          💾 Salvar Token
        </button>

        <button
          onClick={handleTest}
          disabled={!token.trim()}
          style={{
            padding: '12px 24px',
            backgroundColor: token.trim() ? '#28a745' : '#ccc',
            color: 'white',
            border: 'none',
            borderRadius: '8px',
            cursor: token.trim() ? 'pointer' : 'not-allowed',
            fontWeight: 600,
            fontSize: '14px'
          }}
        >
          🧪 Testar Token
        </button>

        <button
          onClick={handleClear}
          disabled={!currentToken}
          style={{
            padding: '12px 24px',
            backgroundColor: currentToken ? '#dc3545' : '#ccc',
            color: 'white',
            border: 'none',
            borderRadius: '8px',
            cursor: currentToken ? 'pointer' : 'not-allowed',
            fontWeight: 600,
            fontSize: '14px'
          }}
        >
          🗑️ Limpar Token
        </button>

        <a
          href="/"
          style={{
            padding: '12px 24px',
            backgroundColor: '#6c757d',
            color: 'white',
            border: 'none',
            borderRadius: '8px',
            textDecoration: 'none',
            fontWeight: 600,
            fontSize: '14px',
            display: 'inline-block'
          }}
        >
          ← Voltar ao Dashboard
        </a>
      </div>
    </div>
  );
}