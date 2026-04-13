-- Migration: Create sessoes table
-- Created: 2024-12-26

CREATE TABLE IF NOT EXISTS sessoes (
    id SERIAL PRIMARY KEY,
    cliente_id INT NOT NULL REFERENCES clientes(id) ON DELETE CASCADE,
    token_hash VARCHAR(255) NOT NULL,
    expires_at TIMESTAMP NOT NULL,
    created_at TIMESTAMP DEFAULT NOW(),
    ip_address VARCHAR(45),
    user_agent TEXT
);

-- Índices
CREATE INDEX idx_sessoes_cliente ON sessoes(cliente_id);
CREATE INDEX idx_sessoes_token ON sessoes(token_hash);
CREATE INDEX idx_sessoes_expires ON sessoes(expires_at);

-- Comentários
COMMENT ON TABLE sessoes IS 'Tabela de sessões JWT para tracking';
