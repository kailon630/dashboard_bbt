package handlers

import (
	"dashboard-api/internal/models"
	"strings"
)

// isWintourCredentialsError verifica se o erro é relacionado à falta de credenciais Wintour
func isWintourCredentialsError(err error) bool {
	if err == nil {
		return false
	}
	msg := err.Error()
	return strings.Contains(msg, "credenciais Wintour") ||
		strings.Contains(msg, "Wintour configuradas") ||
		strings.Contains(msg, "login Wintour") ||
		strings.Contains(msg, "erro ao buscar cliente")
}

// emptyDashboard retorna um dashboard vazio para a categoria
func emptyDashboard(categoria string) *models.DashboardData {
	return &models.DashboardData{
		Categoria:       categoria,
		KPIs:            models.KPIs{},
		EvolucaoMensal:  []models.EvolucaoMensal{},
		TopEmpresas:     []models.TopItem{},
		TopCidades:      []models.TopItem{},
		TopCentroCustos: []models.TopItem{},
		TopPassageiros:  []models.TopItem{},
		TopClientes:     []models.TopItem{},
		TotalTransacoes: 0,
	}
}
