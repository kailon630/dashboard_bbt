package errors

import (
"errors"
"fmt"
)

// Erros base
var (
ErrNotFound          = errors.New("recurso não encontrado")
ErrUnauthorized      = errors.New("não autorizado")
ErrForbidden         = errors.New("acesso negado")
ErrBadRequest        = errors.New("requisição inválida")
ErrInternalServer    = errors.New("erro interno do servidor")
ErrWintourLogin      = errors.New("erro ao fazer login no Wintour")
ErrWintourExport     = errors.New("erro ao exportar dados do Wintour")
ErrCacheUnavailable  = errors.New("cache temporariamente indisponível")
ErrInvalidCredentials = errors.New("credenciais inválidas")
ErrEmailExists       = errors.New("email já cadastrado")
ErrInvalidData       = errors.New("dados inválidos")
)

// AppError erro customizado com código HTTP
type AppError struct {
Code    int    `json:"code"`
Message string `json:"message"`
Err     error  `json:"-"`
}

func (e *AppError) Error() string {
if e.Err != nil {
return fmt.Sprintf("%s: %v", e.Message, e.Err)
}
return e.Message
}

// Constructors

func NewBadRequest(message string, err error) *AppError {
return &AppError{
Code:    400,
Message: message,
Err:     err,
}
}

func NewUnauthorized(message string) *AppError {
return &AppError{
Code:    401,
Message: message,
Err:     ErrUnauthorized,
}
}

func NewForbidden(message string) *AppError {
return &AppError{
Code:    403,
Message: message,
Err:     ErrForbidden,
}
}

func NewNotFound(message string) *AppError {
return &AppError{
Code:    404,
Message: message,
Err:     ErrNotFound,
}
}

func NewInternalServer(message string, err error) *AppError {
return &AppError{
Code:    500,
Message: message,
Err:     err,
}
}

// Wrap converte error comum em AppError
func Wrap(err error, message string) *AppError {
if err == nil {
return nil
}

// Se já é AppError, retornar
if appErr, ok := err.(*AppError); ok {
return appErr
}

// Mapear erros conhecidos
switch {
case errors.Is(err, ErrNotFound):
return NewNotFound(message)
case errors.Is(err, ErrUnauthorized):
return NewUnauthorized(message)
case errors.Is(err, ErrForbidden):
return NewForbidden(message)
case errors.Is(err, ErrBadRequest):
return NewBadRequest(message, err)
default:
return NewInternalServer(message, err)
}
}
