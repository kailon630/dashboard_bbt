package services

import (
	"dashboard-api/internal/models"
	"dashboard-api/internal/repositories"
	"log"
	"time"
)

// ResumoDashboard é o payload do endpoint GET /api/summary.
// Contém dados agregados das 4 categorias lidos exclusivamente do PostgreSQL.
type ResumoDashboard struct {
	Aereo      *ResumoCategoria `json:"aereo"`
	Hotel      *ResumoCategoria `json:"hotel"`
	Carro      *ResumoCategoria `json:"carro"`
	Rodoviario *ResumoCategoria `json:"rodoviario"`
}

// ResumoCategoria agrega KPIs e evolução mensal de uma categoria num período.
type ResumoCategoria struct {
	KPIs            models.KPIs             `json:"kpis"`
	EvolucaoMensal  []models.EvolucaoMensal `json:"evolucao_mensal"`
	TotalTransacoes int                     `json:"total_transacoes"`
}

// SummaryService lê dados históricos do PostgreSQL para montar o resumo da home.
// Nunca acessa o WebService Wintour — se não houver dados no PostgreSQL, retorna zeros.
type SummaryService struct {
	dadosRepo *repositories.DadosRepository
}

// NewSummaryService cria novo service
func NewSummaryService(dadosRepo *repositories.DadosRepository) *SummaryService {
	return &SummaryService{dadosRepo: dadosRepo}
}

// GetResumo retorna dados agregados das 4 categorias — todo o histórico disponível no Postgres.
// Fonte exclusiva: tabela dados_diarios (PostgreSQL). Zero chamadas ao WebService.
// O parâmetro `meses` é ignorado — a home exibe TUDO que está salvo localmente.
func (s *SummaryService) GetResumo(clienteID uint, _ int) (*ResumoDashboard, error) {
	fim := time.Now().Truncate(24 * time.Hour)
	// Início: 10 anos atrás — cobre qualquer histórico razoável sem precisar de data mínima real
	inicio := fim.AddDate(-10, 0, 0)

	log.Printf("📊 Resumo home — Cliente: %d, histórico completo do Postgres (%s a %s)",
		clienteID, models.FormatDataBR(inicio), models.FormatDataBR(fim))

	categorias := []string{"aereo", "hotel", "carro", "rodoviario"}
	resumo := &ResumoDashboard{}

	for _, cat := range categorias {
		kpis, evolucao, err := s.dadosRepo.GetSummaryCategoria(clienteID, cat, inicio, fim)
		if err != nil {
			log.Printf("⚠️ Erro ao buscar resumo de %s: %v — retornando zeros", cat, err)
			kpis = &models.KPIs{}
			evolucao = []models.EvolucaoMensal{}
		}
		if evolucao == nil {
			evolucao = []models.EvolucaoMensal{}
		}

		rc := &ResumoCategoria{
			KPIs:            *kpis,
			EvolucaoMensal:  evolucao,
			TotalTransacoes: kpis.Transacoes,
		}

		switch cat {
		case "aereo":
			resumo.Aereo = rc
		case "hotel":
			resumo.Hotel = rc
		case "carro":
			resumo.Carro = rc
		case "rodoviario":
			resumo.Rodoviario = rc
		}
	}

	log.Printf("✅ Resumo montado — aereo: %d tx, hotel: %d tx, carro: %d tx, rodoviario: %d tx",
		resumo.Aereo.TotalTransacoes, resumo.Hotel.TotalTransacoes,
		resumo.Carro.TotalTransacoes, resumo.Rodoviario.TotalTransacoes)

	return resumo, nil
}
