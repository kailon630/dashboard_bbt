package utils

import (
"errors"
"regexp"
"strings"
)

// ValidateEmail valida formato de email
func ValidateEmail(email string) bool {
// Regex simples para validar email
emailRegex := `^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`
re := regexp.MustCompile(emailRegex)
return re.MatchString(email)
}

// ValidatePassword valida senha (mínimo 6 caracteres)
func ValidatePassword(password string) error {
if len(password) < 6 {
return errors.New("senha deve ter no mínimo 6 caracteres")
}
return nil
}

// ValidateStrongPassword valida senha forte (8+ chars, letra maiúscula, número)
func ValidateStrongPassword(password string) error {
if len(password) < 8 {
return errors.New("senha deve ter no mínimo 8 caracteres")
}

hasUpper := false
hasLower := false
hasNumber := false

for _, char := range password {
switch {
case 'A' <= char && char <= 'Z':
hasUpper = true
case 'a' <= char && char <= 'z':
hasLower = true
case '0' <= char && char <= '9':
hasNumber = true
}
}

if !hasUpper {
return errors.New("senha deve conter pelo menos uma letra maiúscula")
}
if !hasLower {
return errors.New("senha deve conter pelo menos uma letra minúscula")
}
if !hasNumber {
return errors.New("senha deve conter pelo menos um número")
}

return nil
}

// ValidateNome valida nome (mínimo 3 caracteres)
func ValidateNome(nome string) error {
nome = strings.TrimSpace(nome)
if len(nome) < 3 {
return errors.New("nome deve ter no mínimo 3 caracteres")
}
return nil
}

// SanitizeString remove espaços extras
func SanitizeString(s string) string {
return strings.TrimSpace(s)
}
