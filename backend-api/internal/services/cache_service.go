package services

import (
"context"
"crypto/md5"
"encoding/json"
"fmt"
"strings"
"time"

"dashboard-api/internal/models"

"github.com/go-redis/redis/v8"
)

// CacheService gerencia cache Redis
type CacheService struct {
client *redis.Client
ctx    context.Context
}

// NewCacheService cria nova instância
func NewCacheService(client *redis.Client) *CacheService {
return &CacheService{
client: client,
ctx:    context.Background(),
}
}

// GerarChave gera chave de cache baseada em cliente, grupos e categoria
// Formato: cliente:{id}:grupos:{hash}:{categoria}
// Exemplo: cliente:1:grupos:a3f5:aereo
func (s *CacheService) GerarChave(clienteID uint, tagsGrupos []string, categoria string) string {
// Ordenar tags para gerar hash consistente
tagsStr := strings.Join(tagsGrupos, ",")

// Gerar hash das tags (primeiros 8 caracteres do MD5)
hash := md5.Sum([]byte(tagsStr))
hashStr := fmt.Sprintf("%x", hash)[:8]

return fmt.Sprintf("cliente:%d:grupos:%s:%s", clienteID, hashStr, categoria)
}

// Get busca dados do cache
func (s *CacheService) Get(key string) (*models.DashboardData, error) {
val, err := s.client.Get(s.ctx, key).Result()

if err == redis.Nil {
// Cache miss
return nil, fmt.Errorf("cache miss")
}

if err != nil {
// Erro no Redis
return nil, err
}

// Deserializar JSON
var data models.DashboardData
if err := json.Unmarshal([]byte(val), &data); err != nil {
return nil, err
}

return &data, nil
}

// Set salva dados no cache com TTL
func (s *CacheService) Set(key string, data *models.DashboardData, ttl time.Duration) error {
// Serializar para JSON
jsonData, err := json.Marshal(data)
if err != nil {
return err
}

// Salvar no Redis com TTL
return s.client.Set(s.ctx, key, jsonData, ttl).Err()
}

// Delete remove uma chave específica
func (s *CacheService) Delete(key string) error {
return s.client.Del(s.ctx, key).Err()
}

// DeletePattern remove múltiplas chaves por padrão
// Exemplo: DeletePattern("cliente:1:*") remove todo cache do cliente 1
func (s *CacheService) DeletePattern(pattern string) error {
// Buscar todas as chaves que correspondem ao padrão
iter := s.client.Scan(s.ctx, 0, pattern, 0).Iterator()

for iter.Next(s.ctx) {
if err := s.client.Del(s.ctx, iter.Val()).Err(); err != nil {
return err
}
}

return iter.Err()
}

// InvalidarCacheCliente invalida todo cache de um cliente
func (s *CacheService) InvalidarCacheCliente(clienteID uint) error {
pattern := fmt.Sprintf("cliente:%d:*", clienteID)
return s.DeletePattern(pattern)
}

// InvalidarCacheClienteCategoria invalida cache de uma categoria específica
func (s *CacheService) InvalidarCacheClienteCategoria(clienteID uint, categoria string) error {
pattern := fmt.Sprintf("cliente:%d:*:%s", clienteID, categoria)
return s.DeletePattern(pattern)
}

// SalvarSessaoWintour persiste o token de sessão Wintour no Redis com TTL de 4 minutos.
// A sessão da API expira após 5 min de inatividade; 4 min é a margem de segurança.
// C2: permite reutilizar a sessão entre requests consecutivos, evitando logins desnecessários.
func (s *CacheService) SalvarSessaoWintour(clienteID uint, sessao string) error {
	key := fmt.Sprintf("wintour:sessao:%d", clienteID)
	return s.client.Set(s.ctx, key, sessao, 4*time.Minute).Err()
}

// ObterSessaoWintour recupera o token de sessão Wintour armazenado no Redis.
// Retorna erro se a sessão não existir ou estiver expirada.
func (s *CacheService) ObterSessaoWintour(clienteID uint) (string, error) {
	key := fmt.Sprintf("wintour:sessao:%d", clienteID)
	val, err := s.client.Get(s.ctx, key).Result()
	if err == redis.Nil {
		return "", fmt.Errorf("sessão Wintour não encontrada ou expirada")
	}
	return val, err
}

// GetTTL retorna tempo restante de vida de uma chave
func (s *CacheService) GetTTL(key string) (time.Duration, error) {
return s.client.TTL(s.ctx, key).Result()
}

// Exists verifica se uma chave existe
func (s *CacheService) Exists(key string) (bool, error) {
result, err := s.client.Exists(s.ctx, key).Result()
if err != nil {
return false, err
}
return result > 0, nil
}

// GetCacheStats retorna estatísticas do cache
func (s *CacheService) GetCacheStats() (map[string]interface{}, error) {
info, err := s.client.Info(s.ctx, "stats").Result()
if err != nil {
return nil, err
}

return map[string]interface{}{
"info": info,
}, nil
}

// ListKeys lista todas as chaves (CUIDADO: usar só em dev/debug)
func (s *CacheService) ListKeys(pattern string, limit int) ([]string, error) {
if limit <= 0 {
limit = 100
}

var keys []string
iter := s.client.Scan(s.ctx, 0, pattern, int64(limit)).Iterator()

for iter.Next(s.ctx) {
keys = append(keys, iter.Val())
}

if err := iter.Err(); err != nil {
return nil, err
}

return keys, nil
}
