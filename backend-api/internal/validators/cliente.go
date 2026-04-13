package validators

import (
    "errors"
    "strings"
)

func ValidateCreateCliente(nome, email, senha string) error {
    if strings.TrimSpace(nome) == "" {
        return errors.New("nome é obrigatório")
    }
    
    if len(nome) < 3 {
        return errors.New("nome deve ter no mínimo 3 caracteres")
    }
    
    if !isValidEmail(email) {
        return errors.New("email inválido")
    }
    
    if len(senha) < 6 {
        return errors.New("senha deve ter no mínimo 6 caracteres")
    }
    
    return nil
}

func isValidEmail(email string) bool {
    // Validação básica
    return strings.Contains(email, "@") && strings.Contains(email, ".")
}
