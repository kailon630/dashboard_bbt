-- migrations/006_create_dados_historicos.sql
-- Tabela para armazenar dados históricos (evitar requisições repetidas ao Wintour)

-- Dados diários agregados por categoria
CREATE TABLE IF NOT EXISTS dados_diarios (
    id SERIAL PRIMARY KEY,
    cliente_id INTEGER NOT NULL REFERENCES clientes(id) ON DELETE CASCADE,
    categoria VARCHAR(20) NOT NULL, -- 'hotel', 'aereo', 'carro', 'rodoviario'
    data DATE NOT NULL,
    
    -- KPIs agregados (para consultas rápidas)
    custo_total DECIMAL(15,2) DEFAULT 0,
    custo_medio DECIMAL(15,2) DEFAULT 0,
    transacoes INTEGER DEFAULT 0,
    passageiros INTEGER DEFAULT 0,
    total_taxas DECIMAL(15,2) DEFAULT 0,
    tarifa_media DECIMAL(15,2) DEFAULT 0,
    economia DECIMAL(15,2) DEFAULT 0,
    economia_media DECIMAL(15,2) DEFAULT 0,
    total_diarias INTEGER DEFAULT 0, -- específico para carro
    
    -- Dados completos em JSON (para gráficos detalhados)
    dados_json JSONB NOT NULL,
    
    -- Controle
    criado_em TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    atualizado_em TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    
    -- Índice único para evitar duplicatas
    UNIQUE(cliente_id, categoria, data)
);

-- Índices para performance
CREATE INDEX IF NOT EXISTS idx_dados_diarios_cliente_categoria 
    ON dados_diarios(cliente_id, categoria);
CREATE INDEX IF NOT EXISTS idx_dados_diarios_data 
    ON dados_diarios(data);
CREATE INDEX IF NOT EXISTS idx_dados_diarios_busca 
    ON dados_diarios(cliente_id, categoria, data DESC);

-- Função para atualizar timestamp automaticamente
CREATE OR REPLACE FUNCTION update_dados_diarios_atualizado_em()
RETURNS TRIGGER AS $$
BEGIN
    NEW.atualizado_em = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Trigger para atualizar timestamp
DROP TRIGGER IF EXISTS trigger_dados_diarios_atualizado ON dados_diarios;
CREATE TRIGGER trigger_dados_diarios_atualizado
    BEFORE UPDATE ON dados_diarios
    FOR EACH ROW
    EXECUTE FUNCTION update_dados_diarios_atualizado_em();

-- Comentários
COMMENT ON TABLE dados_diarios IS 'Dados diários agregados por categoria - evita requisições repetidas ao Wintour';
COMMENT ON COLUMN dados_diarios.dados_json IS 'JSON completo com top_empresas, top_cidades, evolucao_mensal, etc.';
