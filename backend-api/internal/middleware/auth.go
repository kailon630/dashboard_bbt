package middleware

import (
"dashboard-api/internal/utils"
"net/http"
"strings"

"github.com/gin-gonic/gin"
)

// AuthMiddleware valida JWT token
func AuthMiddleware(jwtSecret string) gin.HandlerFunc {
return func(c *gin.Context) {
authHeader := c.GetHeader("Authorization")

if authHeader == "" {
c.JSON(http.StatusUnauthorized, gin.H{
"error": "Token não fornecido",
})
c.Abort()
return
}

// Remover "Bearer "
tokenString := strings.TrimPrefix(authHeader, "Bearer ")

// Validar token
claims, err := utils.ValidateToken(tokenString, jwtSecret)
if err != nil {
c.JSON(http.StatusUnauthorized, gin.H{
"error": "Token inválido",
})
c.Abort()
return
}

// Adicionar dados ao contexto
c.Set("cliente_id", claims.ClienteID)
c.Set("email", claims.Email)

c.Next()
}
}
