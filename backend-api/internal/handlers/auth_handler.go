package handlers

import (
	"dashboard-api/internal/errors"
	"dashboard-api/internal/models"
	"dashboard-api/internal/repositories"
	"dashboard-api/internal/services"
	"net/http"

	"github.com/gin-gonic/gin"
)

// AuthHandler gerencia endpoints de autenticação
type AuthHandler struct {
	authService *services.AuthService
	clienteRepo *repositories.ClienteRepository
}

// NewAuthHandler cria novo AuthHandler
func NewAuthHandler(authService *services.AuthService, clienteRepo *repositories.ClienteRepository) *AuthHandler {
	return &AuthHandler{
		authService: authService,
		clienteRepo: clienteRepo,
	}
}

// LoginRequest estrutura do request de login
type LoginRequest struct {
	Email string `json:"email" binding:"required"`
	Senha string `json:"senha" binding:"required"`
}

// Login endpoint POST /api/auth/login
func (h *AuthHandler) Login(c *gin.Context) {
	var req LoginRequest

	// Validar JSON
	if err := c.ShouldBindJSON(&req); err != nil {
		RespondError(c, errors.NewBadRequest("Email e senha são obrigatórios", err))
		return
	}

	// Fazer login
	token, err := h.authService.Login(req.Email, req.Senha)
	if err != nil {
		RespondError(c, errors.NewUnauthorized("Email ou senha inválidos"))
		return
	}

	// Buscar cliente para obter role e nome
	cliente, err := h.clienteRepo.FindByEmail(req.Email)
	if err != nil {
		// Se não encontrar, retorna só o token (fallback)
		c.JSON(http.StatusOK, gin.H{
			"token": token,
		})
		return
	}

	// Retornar token + info do usuário
	c.JSON(http.StatusOK, gin.H{
		"token": token,
		"user": gin.H{
			"id":    cliente.ID,
			"nome":  cliente.Nome,
			"email": cliente.Email,
			"role":  cliente.Role,
		},
	})
}

// HasRole verifica se o usuário tem o role necessário
func HasRole(cliente *models.Cliente, role string) bool {
	if cliente.Role == models.RoleSuperAdmin {
		return true
	}
	return cliente.Role == role
}
