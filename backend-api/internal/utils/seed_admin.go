package utils

import (
	"dashboard-api/internal/models"
	"log"
	"os"

	"gorm.io/gorm"
)

// SeedAdmin cria o usuário super_admin se não existir
// Usa variáveis de ambiente ADMIN_NOME, ADMIN_EMAIL, ADMIN_SENHA ou valores padrão
func SeedAdmin(db *gorm.DB) error {
	nome := os.Getenv("ADMIN_NOME")
	if nome == "" {
		nome = "Administrador Master"
	}

	email := os.Getenv("ADMIN_EMAIL")
	if email == "" {
		email = "admin@dashboard.com"
	}

	senha := os.Getenv("ADMIN_SENHA")
	if senha == "" {
		senha = "Admin@2024!"
	}

	// Verificar se já existe
	var count int64
	db.Model(&models.Cliente{}).Where("email = ?", email).Count(&count)

	if count > 0 {
		log.Printf("✅ Admin já existe: %s", email)
		return nil
	}

	// Gerar hash da senha
	hash, err := HashPassword(senha)
	if err != nil {
		return err
	}

	admin := models.Cliente{
		Nome:      nome,
		Email:     email,
		SenhaHash: hash,
		Role:      models.RoleSuperAdmin,
		Ativo:     true,
	}

	if err := db.Create(&admin).Error; err != nil {
		return err
	}

	log.Printf("👑 Super Admin criado: %s <%s>", nome, email)
	log.Printf("🔑 Senha: %s", senha)
	return nil
}
