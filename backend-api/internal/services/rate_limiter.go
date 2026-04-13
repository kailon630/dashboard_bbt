package services

import (
"context"
"fmt"
"time"

"github.com/go-redis/redis/v8"
)

// RateLimiter gerencia rate limiting com Redis
type RateLimiter struct {
client *redis.Client
ctx    context.Context
}

// NewRateLimiter cria nova instância
func NewRateLimiter(client *redis.Client) *RateLimiter {
return &RateLimiter{
client: client,
ctx:    context.Background(),
}
}

// RateLimitResult resultado da verificação de rate limit
type RateLimitResult struct {
Allowed   bool
Remaining int
Total     int
ResetAt   time.Time
}

// CheckLimit verifica se a chave excedeu o limite
func (r *RateLimiter) CheckLimit(key string, limit int, window time.Duration) (*RateLimitResult, error) {
now := time.Now()
windowStart := now.Add(-window)

// Usar pipeline para atomicidade
pipe := r.client.Pipeline()

// Remover requests antigos (fora da janela)
zremCmd := pipe.ZRemRangeByScore(r.ctx, key, "0", fmt.Sprintf("%d", windowStart.Unix()))

// Adicionar request atual
zaddCmd := pipe.ZAdd(r.ctx, key, &redis.Z{
Score:  float64(now.Unix()),
Member: fmt.Sprintf("%d", now.UnixNano()),
})

// Contar total de requests na janela
zcountCmd := pipe.ZCount(r.ctx, key, fmt.Sprintf("%d", windowStart.Unix()), "+inf")

// Definir expiração da chave
pipe.Expire(r.ctx, key, window)

// Executar pipeline
_, err := pipe.Exec(r.ctx)
if err != nil {
return nil, err
}

// Obter resultados
_ = zremCmd.Val()
_ = zaddCmd.Val()
count := int(zcountCmd.Val())

result := &RateLimitResult{
Allowed:   count <= limit,
Remaining: max(0, limit-count),
Total:     limit,
ResetAt:   now.Add(window),
}

return result, nil
}

// GetStats retorna estatísticas de rate limit
func (r *RateLimiter) GetStats(key string, window time.Duration) (int, error) {
now := time.Now()
windowStart := now.Add(-window)

count, err := r.client.ZCount(r.ctx, key, fmt.Sprintf("%d", windowStart.Unix()), "+inf").Result()
if err != nil {
return 0, err
}

return int(count), nil
}

// Reset limpa o contador de uma chave
func (r *RateLimiter) Reset(key string) error {
return r.client.Del(r.ctx, key).Err()
}

func max(a, b int) int {
if a > b {
return a
}
return b
}
