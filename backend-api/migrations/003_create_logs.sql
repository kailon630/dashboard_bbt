-- Migration: Create acessos_log table
-- Created: 2024-12-26

CREATE TABLE IF NOT EXISTS acessos_log (
    id SERIAL PRIMARY KEY,
    cliente_id INT REFERENCES clientes(id) ON DELETE CASCADE,
    endpoint VARCHAR(255) NOT NULL,
    metodo VARCHAR(10) NOT NULL,
    status_code INT,
    latencia_ms INT,
    ip_address VARCHAR(45),
    created_at TIMESTAMP DEFAULT NOW()
);

-- Índices
CREATE INDEX idx_logs_cliente ON acessos_log(cliente_id);
CREATE INDEX idx_logs_created ON acessos_log(created_at);
CREATE INDEX idx_logs_endpoint ON acessos_log(endpoint);

-- Comentários
COMMENT ON TABLE acessos_log IS 'Tabela de logs de acesso para auditoria';
