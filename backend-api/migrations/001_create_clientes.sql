-- Migration: Create clientes table
-- Created: 2024-12-26

CREATE TABLE IF NOT EXISTS clientes (
    id SERIAL PRIMARY KEY,
    nome VARCHAR(255) NOT NULL,
    email VARCHAR(255) UNIQUE NOT NULL,
    senha_hash VARCHAR(255) NOT NULL,
    
    -- Credenciais Wintour (criptografadas)
    wintour_usuario VARCHAR(100),
    wintour_senha_encrypted TEXT,
    wintour_ide VARCHAR(100),
    wintour_pin_encrypted TEXT,
    
    -- Metadata
    ativo BOOLEAN DEFAULT true,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW(),
    deleted_at TIMESTAMP
);

-- Índices
CREATE INDEX idx_clientes_email ON clientes(email);
CREATE INDEX idx_clientes_ativo ON clientes(ativo);
CREATE INDEX idx_clientes_deleted_at ON clientes(deleted_at);

-- Comentários
COMMENT ON TABLE clientes IS 'Tabela de clientes do sistema';
COMMENT ON COLUMN clientes.wintour_senha_encrypted IS 'Senha Wintour criptografada com AES-256';
COMMENT ON COLUMN clientes.wintour_pin_encrypted IS 'PIN Wintour criptografado com AES-256';
