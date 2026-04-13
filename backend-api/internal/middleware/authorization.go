package middleware

import (
	"dashboard-api/internal/models"
	"dashboard-api/internal/repositories"
	"net/http"

	"github.com/gin-gonic/gin"
)

// RequireRole retorna um middleware que verifica se o usuário tem um dos roles permitidos
func RequireRole(repo *repositories.ClienteRepository, allowedRoles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		clienteID := c.GetUint("cliente_id")

		// Buscar cliente no banco para verificar role
		cliente, err := repo.FindByID(clienteID)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "Cliente não encontrado",
			})
			c.Abort()
			return
		}

		// Verificar se o role do cliente está entre os permitidos
		allowed := false
		for _, role := range allowedRoles {
			if cliente.Role == role {
				allowed = true
				break
			}
		}

		if !allowed {
			c.JSON(http.StatusForbidden, gin.H{
				"error": "Acesso negado. Permissões insuficientes.",
			})
			c.Abort()
			return
		}

		// Adicionar role ao contexto
		c.Set("role", cliente.Role)

		c.Next()
	}
}

// HasPermission verifica se um cliente tem permissão para uma ação
// (função utilitária para uso nos handlers)
func HasPermission(clienteRole string, requiredRoles ...string) bool {
	// Super admin tem acesso a tudo
	if clienteRole == models.RoleSuperAdmin {
		return true
	}

	for _, role := range requiredRoles {
		if clienteRole == role {
			return true
		}
	}
	return false
}
