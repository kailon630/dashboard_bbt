package middleware

import (
"dashboard-api/internal/services"
"fmt"
"net/http"
"strconv"
"time"

"github.com/gin-gonic/gin"
)

// RateLimitConfig configuração de rate limit
type RateLimitConfig struct {
Enabled    bool
Limiter    *services.RateLimiter
Limit      int
Window     time.Duration
KeyPrefix  string
SkipFailed bool // Se true, não contar requisições que falharam autenticação
}

// RateLimitByIP middleware de rate limit por IP
func RateLimitByIP(config RateLimitConfig) gin.HandlerFunc {
return func(c *gin.Context) {
if !config.Enabled {
c.Next()
return
}

// Obter IP
ip := c.ClientIP()
key := fmt.Sprintf("%s:ip:%s", config.KeyPrefix, ip)

// Verificar limite
result, err := config.Limiter.CheckLimit(key, config.Limit, config.Window)
if err != nil {
// Em caso de erro, permitir (fail open)
c.Next()
return
}

// Adicionar headers informativos
c.Header("X-RateLimit-Limit", strconv.Itoa(result.Total))
c.Header("X-RateLimit-Remaining", strconv.Itoa(result.Remaining))
c.Header("X-RateLimit-Reset", strconv.FormatInt(result.ResetAt.Unix(), 10))

// Verificar se excedeu
if !result.Allowed {
c.Header("Retry-After", strconv.FormatInt(int64(config.Window.Seconds()), 10))
c.JSON(http.StatusTooManyRequests, gin.H{
"error":   "Limite de requisições excedido",
"code":    429,
"limit":   result.Total,
"reset_at": result.ResetAt.Format(time.RFC3339),
})
c.Abort()
return
}

c.Next()
}
}

// RateLimitByClientID middleware de rate limit por cliente autenticado
func RateLimitByClientID(config RateLimitConfig) gin.HandlerFunc {
return func(c *gin.Context) {
if !config.Enabled {
c.Next()
return
}

// Obter cliente_id do contexto (setado pelo AuthMiddleware)
clienteID, exists := c.Get("cliente_id")
if !exists {
// Se não autenticado, usar rate limit por IP
if !config.SkipFailed {
ip := c.ClientIP()
key := fmt.Sprintf("%s:ip:%s", config.KeyPrefix, ip)

result, err := config.Limiter.CheckLimit(key, config.Limit, config.Window)
if err != nil {
c.Next()
return
}

c.Header("X-RateLimit-Limit", strconv.Itoa(result.Total))
c.Header("X-RateLimit-Remaining", strconv.Itoa(result.Remaining))
c.Header("X-RateLimit-Reset", strconv.FormatInt(result.ResetAt.Unix(), 10))

if !result.Allowed {
c.Header("Retry-After", strconv.FormatInt(int64(config.Window.Seconds()), 10))
c.JSON(http.StatusTooManyRequests, gin.H{
"error":   "Limite de requisições excedido",
"code":    429,
"limit":   result.Total,
"reset_at": result.ResetAt.Format(time.RFC3339),
})
c.Abort()
return
}
}

c.Next()
return
}

// Rate limit por cliente autenticado
key := fmt.Sprintf("%s:cliente:%v", config.KeyPrefix, clienteID)

result, err := config.Limiter.CheckLimit(key, config.Limit, config.Window)
if err != nil {
c.Next()
return
}

// Headers
c.Header("X-RateLimit-Limit", strconv.Itoa(result.Total))
c.Header("X-RateLimit-Remaining", strconv.Itoa(result.Remaining))
c.Header("X-RateLimit-Reset", strconv.FormatInt(result.ResetAt.Unix(), 10))

if !result.Allowed {
c.Header("Retry-After", strconv.FormatInt(int64(config.Window.Seconds()), 10))
c.JSON(http.StatusTooManyRequests, gin.H{
"error":    "Limite de requisições excedido",
"code":     429,
"limit":    result.Total,
"reset_at": result.ResetAt.Format(time.RFC3339),
})
c.Abort()
return
}

c.Next()
}
}
