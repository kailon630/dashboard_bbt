-- Migration: Create grupos_clientes table
-- Created: 2024-12-26

CREATE TABLE IF NOT EXISTS grupos_clientes (
    id SERIAL PRIMARY KEY,
    nome VARCHAR(255) NOT NULL,
    tag_wintour VARCHAR(100) NOT NULL UNIQUE,
    descricao TEXT,
    ativo BOOLEAN DEFAULT true,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- Índices
CREATE INDEX IF NOT EXISTS idx_grupos_tag_wintour ON grupos_clientes(tag_wintour);
CREATE INDEX IF NOT EXISTS idx_grupos_ativo ON grupos_clientes(ativo);

-- Comentários
COMMENT ON TABLE grupos_clientes IS 'Grupos de empresas clientes (tags do Wintour)';
COMMENT ON COLUMN grupos_clientes.tag_wintour IS 'Tag que vem no XML do Wintour (CTA_CLIENTE)';
