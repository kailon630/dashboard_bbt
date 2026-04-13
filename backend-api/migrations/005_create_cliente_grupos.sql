-- Migration: Create cliente_grupos table (Many-to-Many)
-- Created: 2024-12-26

CREATE TABLE IF NOT EXISTS cliente_grupos (
    id SERIAL PRIMARY KEY,
    cliente_id INT NOT NULL REFERENCES clientes(id) ON DELETE CASCADE,
    grupo_id INT NOT NULL REFERENCES grupos_clientes(id) ON DELETE CASCADE,
    created_at TIMESTAMP DEFAULT NOW(),
    UNIQUE(cliente_id, grupo_id)
);

-- Índices
CREATE INDEX IF NOT EXISTS idx_cliente_grupos_cliente ON cliente_grupos(cliente_id);
CREATE INDEX IF NOT EXISTS idx_cliente_grupos_grupo ON cliente_grupos(grupo_id);

-- Comentários
COMMENT ON TABLE cliente_grupos IS 'Relacionamento Many-to-Many entre clientes e grupos';
