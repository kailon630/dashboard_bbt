package handlers

import (
"dashboard-api/internal/errors"

"github.com/gin-gonic/gin"
)

// ErrorResponse resposta de erro padronizada
type ErrorResponse struct {
Error   string `json:"error"`
Code    int    `json:"code,omitempty"`
Details string `json:"details,omitempty"`
}

// SuccessResponse resposta de sucesso padronizada
type SuccessResponse struct {
Message string      `json:"message"`
Data    interface{} `json:"data,omitempty"`
}

// RespondError envia erro padronizado
func RespondError(c *gin.Context, err error) {
if appErr, ok := err.(*errors.AppError); ok {
c.JSON(appErr.Code, ErrorResponse{
Error: appErr.Message,
Code:  appErr.Code,
})
return
}

// Erro genérico
c.JSON(500, ErrorResponse{
Error: "Erro interno do servidor",
Code:  500,
})
}

// RespondSuccess envia sucesso padronizado
func RespondSuccess(c *gin.Context, code int, message string, data interface{}) {
response := SuccessResponse{
Message: message,
Data:    data,
}
c.JSON(code, response)
}

// RespondData envia apenas dados
func RespondData(c *gin.Context, code int, data interface{}) {
c.JSON(code, data)
}
