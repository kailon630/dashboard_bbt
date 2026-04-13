package services

import (
"dashboard-api/internal/models"
"dashboard-api/internal/repositories"
"dashboard-api/internal/utils"
"errors"

"golang.org/x/crypto/bcrypt"
)

// AuthService gerencia autenticação
type AuthService struct {
clienteRepo *repositories.ClienteRepository
jwtSecret   string
jwtExpHours int
}

// NewAuthService cria novo AuthService
func NewAuthService(clienteRepo *repositories.ClienteRepository, jwtSecret string, jwtExpHours int) *AuthService {
return &AuthService{
clienteRepo: clienteRepo,
jwtSecret:   jwtSecret,
jwtExpHours: jwtExpHours,
}
}

// Login autentica cliente e retorna JWT
func (s *AuthService) Login(email, senha string) (string, error) {
// 1. Buscar cliente
cliente, err := s.clienteRepo.FindByEmail(email)
if err != nil {
return "", errors.New("email ou senha inválidos")
}

// 2. Verificar senha
err = bcrypt.CompareHashAndPassword([]byte(cliente.SenhaHash), []byte(senha))
if err != nil {
return "", errors.New("email ou senha inválidos")
}

// 3. Gerar token JWT
token, err := utils.GenerateToken(cliente.ID, cliente.Email, s.jwtSecret, s.jwtExpHours)
if err != nil {
return "", errors.New("erro ao gerar token")
}

return token, nil
}

// ValidateToken valida token e retorna cliente
func (s *AuthService) ValidateToken(tokenString string) (*models.Cliente, error) {
// Validar JWT
claims, err := utils.ValidateToken(tokenString, s.jwtSecret)
if err != nil {
return nil, errors.New("token inválido")
}

// Buscar cliente
cliente, err := s.clienteRepo.FindByID(claims.ClienteID)
if err != nil {
return nil, errors.New("cliente não encontrado")
}

return cliente, nil
}
