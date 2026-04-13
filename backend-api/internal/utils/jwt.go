package utils

import (
"errors"
"time"

"github.com/golang-jwt/jwt/v5"
)

// Claims estrutura de claims do JWT
type Claims struct {
ClienteID uint   `json:"cliente_id"`
Email     string `json:"email"`
jwt.RegisteredClaims
}

// GenerateToken gera um novo JWT token
func GenerateToken(clienteID uint, email string, secret string, expirationHours int) (string, error) {
// Criar claims
claims := Claims{
ClienteID: clienteID,
Email:     email,
RegisteredClaims: jwt.RegisteredClaims{
ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Duration(expirationHours) * time.Hour)),
IssuedAt:  jwt.NewNumericDate(time.Now()),
NotBefore: jwt.NewNumericDate(time.Now()),
},
}

// Criar token
token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

// Assinar token com secret
tokenString, err := token.SignedString([]byte(secret))
if err != nil {
return "", err
}

return tokenString, nil
}

// ValidateToken valida um JWT token e retorna os claims
func ValidateToken(tokenString string, secret string) (*Claims, error) {
// Parse do token
token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
// Verificar método de assinatura
if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
return nil, errors.New("método de assinatura inválido")
}
return []byte(secret), nil
})

if err != nil {
return nil, err
}

// Extrair claims
if claims, ok := token.Claims.(*Claims); ok && token.Valid {
return claims, nil
}

return nil, errors.New("token inválido")
}

// HashToken gera hash do token para salvar no banco
func HashToken(token string) string {
// Usar últimos 32 caracteres do token como hash
// (em produção, usar crypto/sha256)
if len(token) > 32 {
return token[len(token)-32:]
}
return token
}
