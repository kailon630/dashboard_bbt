package main

import (
	"log"
	"strconv"
	"time"

	"dashboard-api/internal/config"
	"dashboard-api/internal/database"
	"dashboard-api/internal/errors"
	"dashboard-api/internal/handlers"
	"dashboard-api/internal/middleware"
	"dashboard-api/internal/models"
	"dashboard-api/internal/repositories"
	"dashboard-api/internal/services"
	"dashboard-api/internal/utils"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	// Carregar .env
	if err := godotenv.Load(); err != nil {
		log.Println("⚠️  Arquivo .env não encontrado")
	}

	// Configurações
	cfg := config.Load()

	// VALIDAÇÕES
	if len(cfg.EncryptionKey) != 32 {
		log.Fatalf("❌ ENCRYPTION_KEY deve ter exatamente 32 caracteres! Atual: %d", len(cfg.EncryptionKey))
	}

	if len(cfg.JWTSecret) < 32 {
		log.Fatalf("❌ JWT_SECRET muito curto! Mínimo 32 caracteres.")
	}

	if cfg.GinMode == "release" {
		gin.SetMode(gin.ReleaseMode)
	}

	// Database
	db, err := database.ConnectPostgres(
		cfg.DBHost, cfg.DBPort, cfg.DBUser,
		cfg.DBPassword, cfg.DBName, cfg.DBSSLMode,
	)
	if err != nil {
		log.Fatalf("❌ Erro PostgreSQL: %v", err)
	}
	log.Println("✅ PostgreSQL conectado")

	// Migrations
	log.Println("🔄 Executando migrations...")
	err = db.AutoMigrate(
		&models.Cliente{},
		&models.GrupoCliente{},
		&models.ClienteGrupo{},
		&models.DadosDiarios{},
	)
	if err != nil {
		log.Fatalf("❌ Erro nas migrations: %v", err)
	}
	log.Println("✅ Migrations executadas - Tabelas criadas")

	// Seed Admin - Cria super_admin se não existir
	err = utils.SeedAdmin(db)
	if err != nil {
		log.Printf("⚠️  Erro ao criar admin: %v", err)
	}

	// Redis
	redisClient, err := database.ConnectRedis(
		cfg.RedisHost, cfg.RedisPort,
		cfg.RedisPassword, cfg.RedisDB,
	)
	if err != nil {
		log.Fatalf("❌ Erro Redis: %v", err)
	}
	log.Println("✅ Redis conectado")

	// Repositories
	clienteRepo := repositories.NewClienteRepository(db)
	grupoRepo := repositories.NewGrupoRepository(db)
	dadosRepo := repositories.NewDadosRepository(db)

	// Services Base
	authService := services.NewAuthService(clienteRepo, cfg.JWTSecret, cfg.JWTExpiration)
	cacheService := services.NewCacheService(redisClient)
	dataProcessor := services.NewDataProcessor()
	rateLimiter := services.NewRateLimiter(redisClient)

	// Wintour Service (genérico)
	wintourService := services.NewWintourService(
		clienteRepo,
		grupoRepo,
		cacheService,
		cfg.EncryptionKey,
	)

	// Services Específicos por Categoria
	hotelService := services.NewHotelService(wintourService, dataProcessor, dadosRepo)
	aereoService := services.NewAereoService(wintourService, dataProcessor, dadosRepo)
	carroService := services.NewCarroService(wintourService, dataProcessor, dadosRepo)
	rodoviarioService := services.NewRodoviarioService(wintourService, dataProcessor, dadosRepo)

	// Summary Service (lê só PostgreSQL — zero Wintour)
	summaryService := services.NewSummaryService(dadosRepo)

	// Handlers
	healthHandler := handlers.NewHealthHandler()
	authHandler := handlers.NewAuthHandler(authService, clienteRepo)
	grupoHandler := handlers.NewGrupoHandler(grupoRepo)
	cacheHandler := handlers.NewCacheHandler(cacheService)
	summaryHandler := handlers.NewSummaryHandler(summaryService)

	// Handlers de Categoria
	hotelHandler := handlers.NewHotelHandler(hotelService)
	aereoHandler := handlers.NewAereoHandler(aereoService)
	carroHandler := handlers.NewCarroHandler(carroService)
	rodoviarioHandler := handlers.NewRodoviarioHandler(rodoviarioService)

	log.Println("✅ Services e Handlers prontos")

	// Rate Limit Configs
	window := time.Duration(cfg.RateLimitWindowMin) * time.Minute

	publicRateLimit := middleware.RateLimitConfig{
		Enabled:   cfg.RateLimitEnabled,
		Limiter:   rateLimiter,
		Limit:     cfg.RateLimitPublic,
		Window:    window,
		KeyPrefix: "ratelimit:public",
	}

	authRateLimit := middleware.RateLimitConfig{
		Enabled:    cfg.RateLimitEnabled,
		Limiter:    rateLimiter,
		Limit:      cfg.RateLimitAuth,
		Window:     window,
		KeyPrefix:  "ratelimit:auth",
		SkipFailed: true,
	}

	adminRateLimit := middleware.RateLimitConfig{
		Enabled:    cfg.RateLimitEnabled,
		Limiter:    rateLimiter,
		Limit:      cfg.RateLimitAdmin,
		Window:     window,
		KeyPrefix:  "ratelimit:admin",
		SkipFailed: true,
	}

	// Router
	router := gin.Default()

	// MIDDLEWARES GLOBAIS
	router.Use(middleware.Recovery())
	router.Use(middleware.CORS())
	router.Use(middleware.Logger())

	// Rotas públicas
	router.GET("/health", healthHandler.Check)

	// Auth routes
	auth := router.Group("/api/auth")
	auth.Use(middleware.RateLimitByIP(publicRateLimit))
	{
		auth.POST("/login", authHandler.Login)
	}

	// Rotas protegidas - Dashboard
	api := router.Group("/api")
	api.Use(middleware.AuthMiddleware(cfg.JWTSecret))
	api.Use(middleware.RateLimitByClientID(authRateLimit))
	{
		// Info do usuário
		api.GET("/me", func(c *gin.Context) {
			clienteID := c.GetUint("cliente_id")
			email := c.GetString("email")

			cliente, _ := clienteRepo.FindByID(clienteID)
			grupos, _ := grupoRepo.FindByClienteID(clienteID)
			tags, _ := grupoRepo.GetTagsWintourByClienteID(clienteID)

			role := models.RoleUser
			if cliente != nil {
				role = cliente.Role
			}

			c.JSON(200, gin.H{
				"cliente_id":   clienteID,
				"email":        email,
				"role":         role,
				"nome":         cliente.Nome,
				"grupos":       grupos,
				"tags_wintour": tags,
			})
		})

		// ENDPOINTS DE DASHBOARD (usando handlers modulares)
		api.GET("/aereo", aereoHandler.GetDashboard)
		api.GET("/hotel", hotelHandler.GetDashboard)
		api.GET("/carro", carroHandler.GetDashboard)
		api.GET("/rodoviario", rodoviarioHandler.GetDashboard)

		// RESUMO DA HOME — lê só PostgreSQL, nunca acessa o WebService Wintour
		// Parâmetro opcional: ?meses=12 (padrão: últimos 12 meses)
		api.GET("/summary", summaryHandler.GetResumo)

		// Refresh cache
		api.POST("/refresh", func(c *gin.Context) {
			clienteID := c.GetUint("cliente_id")

			if err := wintourService.RefreshCache(clienteID); err != nil {
				handlers.RespondError(c, errors.NewInternalServer("Erro ao invalidar cache", err))
				return
			}

			handlers.RespondSuccess(c, 200, "Cache invalidado com sucesso", nil)
		})
	}

	// Rotas de Admin
	admin := router.Group("/api/admin")
	admin.Use(middleware.AuthMiddleware(cfg.JWTSecret))
	admin.Use(middleware.RateLimitByClientID(adminRateLimit))
	{
		// CRUD Grupos
		admin.POST("/grupos", grupoHandler.CreateGrupo)
		admin.GET("/grupos", grupoHandler.ListGrupos)
		admin.GET("/grupos/:id", grupoHandler.GetGrupo)

		// Associar clientes a grupos
		admin.POST("/clientes/:id/grupos", grupoHandler.AssociarCliente)
		admin.DELETE("/clientes/:id/grupos/:grupoId", grupoHandler.DesassociarCliente)
		admin.GET("/clientes/:id/grupos", grupoHandler.ListGruposCliente)

		// Cache Management
		admin.POST("/cache/clientes/:id/invalidar", cacheHandler.InvalidarCacheCliente)
		admin.POST("/cache/clientes/:id/:categoria/invalidar", cacheHandler.InvalidarCacheClienteCategoria)
		admin.GET("/cache/keys", cacheHandler.ListarChaves)
		admin.GET("/cache/info/:key", cacheHandler.GetCacheInfo)
		admin.GET("/cache/stats", cacheHandler.GetStats)

		// Configurar credenciais Wintour
		admin.POST("/clientes/:id/wintour", func(c *gin.Context) {
			var req struct {
				Usuario string `json:"usuario" binding:"required"`
				Senha   string `json:"senha" binding:"required"`
				IDE     string `json:"ide" binding:"required"`
				PIN     string `json:"pin" binding:"required"`
			}

			if err := c.ShouldBindJSON(&req); err != nil {
				handlers.RespondError(c, errors.NewBadRequest("Usuario, senha, IDE e PIN são obrigatórios", err))
				return
			}

			clienteID, _ := strconv.Atoi(c.Param("id"))

			cliente, err := clienteRepo.FindByID(uint(clienteID))
			if err != nil {
				handlers.RespondError(c, errors.NewNotFound("Cliente não encontrado"))
				return
			}

			// Criptografar senha
			senhaEncrypted, err := utils.Encrypt(req.Senha, []byte(cfg.EncryptionKey))
			if err != nil {
				handlers.RespondError(c, errors.NewInternalServer("Erro ao criptografar senha", err))
				return
			}

			// Criptografar PIN
			pinEncrypted, err := utils.Encrypt(req.PIN, []byte(cfg.EncryptionKey))
			if err != nil {
				handlers.RespondError(c, errors.NewInternalServer("Erro ao criptografar PIN", err))
				return
			}

			// Atualizar cliente COM TODAS as credenciais
			cliente.WintourUsuario = req.Usuario
			cliente.WintourSenhaEncrypted = senhaEncrypted
			cliente.WintourIDE = req.IDE
			cliente.WintourPINEncrypted = pinEncrypted

			if err := clienteRepo.Update(cliente); err != nil {
				handlers.RespondError(c, errors.NewInternalServer("Erro ao atualizar cliente", err))
				return
			}

			handlers.RespondSuccess(c, 200, "Credenciais Wintour configuradas com sucesso", nil)
		})
	}

	// Rotas de Super Admin (apenas para super_admin)
	superAdmin := router.Group("/api/super-admin")
	superAdmin.Use(middleware.AuthMiddleware(cfg.JWTSecret))
	superAdmin.Use(middleware.RequireRole(clienteRepo, models.RoleSuperAdmin))
	{
		// Criar novo admin
		superAdmin.POST("/users", func(c *gin.Context) {
			var req struct {
				Nome  string `json:"nome" binding:"required"`
				Email string `json:"email" binding:"required,email"`
				Senha string `json:"senha" binding:"required,min=8"`
				Role  string `json:"role" binding:"required,oneof=admin user super_admin"`
			}

			if err := c.ShouldBindJSON(&req); err != nil {
				handlers.RespondError(c, errors.NewBadRequest("Dados inválidos", err))
				return
			}

			// Verificar se email já existe
			exists, _ := clienteRepo.EmailExists(req.Email)
			if exists {
				handlers.RespondError(c, errors.NewBadRequest("Email já cadastrado", nil))
				return
			}

			// Gerar hash da senha
			hash, err := utils.HashPassword(req.Senha)
			if err != nil {
				handlers.RespondError(c, errors.NewInternalServer("Erro ao criptografar senha", err))
				return
			}

			novoCliente := &models.Cliente{
				Nome:      req.Nome,
				Email:     req.Email,
				SenhaHash: hash,
				Role:      req.Role,
				Ativo:     true,
			}

			if err := clienteRepo.Create(novoCliente); err != nil {
				handlers.RespondError(c, errors.NewInternalServer("Erro ao criar usuário", err))
				return
			}

			handlers.RespondSuccess(c, 201, "Usuário criado com sucesso", gin.H{
				"id":    novoCliente.ID,
				"nome":  novoCliente.Nome,
				"email": novoCliente.Email,
				"role":  novoCliente.Role,
			})
		})

		// Listar todos os clientes
		superAdmin.GET("/users", func(c *gin.Context) {
			clientes, err := clienteRepo.FindAllAtivos()
			if err != nil {
				handlers.RespondError(c, errors.NewInternalServer("Erro ao listar usuários", err))
				return
			}

			// Retornar sem senha
			result := make([]gin.H, 0, len(clientes))
			for _, c := range clientes {
				result = append(result, gin.H{
					"id":    c.ID,
					"nome":  c.Nome,
					"email": c.Email,
					"role":  c.Role,
					"ativo": c.Ativo,
				})
			}

			handlers.RespondSuccess(c, 200, "Usuários listados com sucesso", result)
		})

		// Atualizar role de um usuário
		superAdmin.PUT("/users/:id/role", func(c *gin.Context) {
			var req struct {
				Role string `json:"role" binding:"required,oneof=admin user super_admin"`
			}

			if err := c.ShouldBindJSON(&req); err != nil {
				handlers.RespondError(c, errors.NewBadRequest("Role inválido", err))
				return
			}

			id, _ := strconv.Atoi(c.Param("id"))
			cliente, err := clienteRepo.FindByID(uint(id))
			if err != nil {
				handlers.RespondError(c, errors.NewNotFound("Usuário não encontrado"))
				return
			}

			cliente.Role = req.Role
			if err := clienteRepo.Update(cliente); err != nil {
				handlers.RespondError(c, errors.NewInternalServer("Erro ao atualizar usuário", err))
				return
			}

			handlers.RespondSuccess(c, 200, "Role atualizado com sucesso", gin.H{
				"id":   cliente.ID,
				"role": cliente.Role,
			})
		})

		// Desativar usuário
		superAdmin.DELETE("/users/:id", func(c *gin.Context) {
			id, _ := strconv.Atoi(c.Param("id"))
			if err := clienteRepo.Desativar(uint(id)); err != nil {
				handlers.RespondError(c, errors.NewInternalServer("Erro ao desativar usuário", err))
				return
			}

			handlers.RespondSuccess(c, 200, "Usuário desativado com sucesso", nil)
		})
	}

	// Porta
	port := cfg.Port
	log.Printf("🚀 Servidor na porta %s", port)
	log.Printf("📡 POST /api/auth/login - Login (Rate Limit: %d req/min)", cfg.RateLimitPublic)
	log.Printf("🔒 GET /api/me - Info do usuário")
	log.Printf("✈️  GET /api/aereo?data=DD/MM/YYYY&tipo=DT_INPUT - Dashboard aéreo [Postgres|Redis|Wintour]")
	log.Printf("🏨 GET /api/hotel?data=DD/MM/YYYY - Dashboard hotel [Postgres|Redis|Wintour]")
	log.Printf("🚗 GET /api/carro?data=DD/MM/YYYY - Dashboard carro [Postgres|Redis|Wintour]")
	log.Printf("🚌 GET /api/rodoviario?data=DD/MM/YYYY - Dashboard rodoviário [Postgres|Redis|Wintour]")
	log.Printf("🏠 GET /api/summary?meses=12 - Resumo home [Postgres ONLY]")
	log.Printf("🔄 POST /api/refresh - Invalidar cache")
	log.Printf("⚡ Rate Limiting: %v", cfg.RateLimitEnabled)

	router.Run(":" + port)
}