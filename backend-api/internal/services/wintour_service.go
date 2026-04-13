package services

import (
	"dashboard-api/internal/models"
	"dashboard-api/internal/repositories"
	"dashboard-api/internal/utils"
	"dashboard-api/pkg/wintour"
	"errors"
	"fmt"
	"log"
	"time"
)

// WintourService gerencia integração genérica com Wintour API
type WintourService struct {
	clienteRepo   *repositories.ClienteRepository
	grupoRepo     *repositories.GrupoRepository
	cacheService  *CacheService
	encryptionKey []byte
}

// NewWintourService cria novo service
func NewWintourService(
	clienteRepo *repositories.ClienteRepository,
	grupoRepo *repositories.GrupoRepository,
	cacheService *CacheService,
	encryptionKey string,
) *WintourService {
	return &WintourService{
		clienteRepo:   clienteRepo,
		grupoRepo:     grupoRepo,
		cacheService:  cacheService,
		encryptionKey: []byte(encryptionKey),
	}
}

// BuscarDadosBrutos busca dados brutos do Wintour (sem processamento).
// C2: reutiliza a sessão Wintour do Redis quando disponível, evitando login a cada request.
func (s *WintourService) BuscarDadosBrutos(clienteID uint, params *wintour.ParametrosExportacao) (*wintour.DadosCombinados, []string, error) {
	log.Printf("🔄 Buscando dados brutos do Wintour - Cliente: %d, Data: %s", clienteID, params.Dia)

	// 1. Buscar grupos do cliente
	tags, err := s.grupoRepo.GetTagsWintourByClienteID(clienteID)
	if err != nil {
		log.Printf("❌ Erro ao buscar grupos: %v", err)
		return nil, nil, fmt.Errorf("erro ao buscar grupos: %w", err)
	}
	log.Printf("✅ Grupos encontrados: %v", tags)

	// 2. Criar cliente Wintour com credenciais do banco
	wintourClient, err := s.criarClienteWintour(clienteID)
	if err != nil {
		return nil, nil, err
	}

	// 3. Tentar reutilizar sessão existente do Redis (TTL 4 min)
	if sessao, err := s.cacheService.ObterSessaoWintour(clienteID); err == nil && sessao != "" {
		log.Printf("♻️  Sessão Wintour reutilizada do cache")
		wintourClient.Sessao = sessao
	} else {
		// Sessão expirada ou inexistente: fazer login e persistir a nova sessão
		log.Printf("🔐 Fazendo login no Wintour...")
		if err := wintourClient.Login(); err != nil {
			log.Printf("❌ Erro no login Wintour: %v", err)
			return nil, nil, fmt.Errorf("erro no login Wintour: %w", err)
		}
		if saveErr := s.cacheService.SalvarSessaoWintour(clienteID, wintourClient.Sessao); saveErr != nil {
			log.Printf("⚠️  Aviso: não foi possível salvar sessão no cache: %v", saveErr)
		}
		log.Printf("✅ Login Wintour bem-sucedido — sessão salva no cache")
	}

	// 4. Exportar 3 rotinas
	log.Printf("📥 Exportando rotinas - Data: %s, Tipo: %s", params.Dia, params.TipoData)
	dadosCombinados, err := wintourClient.Exportar3Rotinas(params)
	if err != nil {
		log.Printf("❌ Erro ao exportar rotinas: %v", err)
		return nil, nil, fmt.Errorf("erro ao exportar rotinas: %w", err)
	}
	log.Printf("✅ Rotinas exportadas - Total de registros: %d", dadosCombinados.Total)

	return dadosCombinados, tags, nil
}

// FiltrarPorCategoria filtra registros por grupos e categoria
func (s *WintourService) FiltrarPorCategoria(registros []wintour.RegistroWintour, tags []string, categoria string) []wintour.RegistroWintour {
	log.Printf("🔍 Filtrando por grupos: %v e categoria: %s", tags, categoria)
	filtrados := wintour.FiltrarPorGruposECategoria(registros, tags, categoria)
	log.Printf("✅ Registros após filtro: %d", len(filtrados))
	return filtrados
}

// GerarChaveCache gera chave de cache
func (s *WintourService) GerarChaveCache(clienteID uint, tags []string, categoria string, data string) string {
	suffix := fmt.Sprintf("%s:%s", categoria, data)
	return s.cacheService.GerarChave(clienteID, tags, suffix)
}

// ObterDoCache tenta buscar do cache.
// C8: retorna *models.DashboardData diretamente, sem indireção por interface{}.
func (s *WintourService) ObterDoCache(chave string) (*models.DashboardData, error) {
	return s.cacheService.Get(chave)
}

// SalvarNoCache salva no cache (CORRIGIDO: ttl agora é time.Duration)
func (s *WintourService) SalvarNoCache(chave string, dados interface{}, ttl time.Duration) error {
    // Type assertion
    dashboardData, ok := dados.(*models.DashboardData)
    if !ok {
        return fmt.Errorf("tipo inválido: esperava *models.DashboardData")
    }
    return s.cacheService.Set(chave, dashboardData, ttl)
}
// RefreshCache invalida cache de um cliente
func (s *WintourService) RefreshCache(clienteID uint) error {
	return s.cacheService.InvalidarCacheCliente(clienteID)
}

// RefreshCacheCategoria invalida cache de uma categoria
func (s *WintourService) RefreshCacheCategoria(clienteID uint, categoria string) error {
	return s.cacheService.InvalidarCacheClienteCategoria(clienteID, categoria)
}

// criarClienteWintour cria cliente Wintour com credenciais descriptografadas
func (s *WintourService) criarClienteWintour(clienteID uint) (*wintour.Client, error) {
	// Buscar cliente
	cliente, err := s.clienteRepo.FindByID(clienteID)
	if err != nil {
		log.Printf("❌ Erro ao buscar cliente: %v", err)
		return nil, fmt.Errorf("erro ao buscar cliente: %w", err)
	}
	log.Printf("✅ Cliente encontrado: %s", cliente.Email)

	// Verificar credenciais
	if cliente.WintourUsuario == "" || cliente.WintourIDE == "" {
		log.Printf("❌ Cliente não possui credenciais Wintour configuradas")
		return nil, errors.New("cliente não possui credenciais Wintour configuradas")
	}

	if cliente.WintourSenhaEncrypted == "" || cliente.WintourPINEncrypted == "" {
		log.Printf("❌ Credenciais Wintour não estão criptografadas")
		return nil, errors.New("credenciais Wintour não configuradas corretamente")
	}

	log.Printf("✅ Credenciais Wintour encontradas - Usuario: %s, IDE: %s", cliente.WintourUsuario, cliente.WintourIDE)

	// Descriptografar senha
	senha, err := utils.Decrypt(cliente.WintourSenhaEncrypted, s.encryptionKey)
	if err != nil {
		log.Printf("❌ Erro ao descriptografar senha: %v", err)
		return nil, fmt.Errorf("erro ao descriptografar senha: %w", err)
	}
	log.Printf("✅ Senha descriptografada")

	// Descriptografar PIN
	pin, err := utils.Decrypt(cliente.WintourPINEncrypted, s.encryptionKey)
	if err != nil {
		log.Printf("❌ Erro ao descriptografar PIN: %v", err)
		return nil, fmt.Errorf("erro ao descriptografar PIN: %w", err)
	}
	log.Printf("✅ PIN descriptografado")

	// Criar cliente Wintour
	wintourClient := wintour.NewClient(
		cliente.WintourUsuario,
		senha,
		cliente.WintourIDE,
		pin,
	)
	log.Printf("✅ Cliente Wintour criado")

	return wintourClient, nil
}