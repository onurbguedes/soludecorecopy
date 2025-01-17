package seeds

import (
	"log"

	"github.com/gabrielfmcoelho/platform-core/domain"
	"gorm.io/gorm"
)

// SeedServices cria os serviços padrão (Resistracker, ...) se não existirem
func SeedServices(db *gorm.DB) error {
	var count int64
	if err := db.Model(&domain.Service{}).Count(&count).Error; err != nil {
		return err
	}

	if count == 0 {
		services := []domain.Service{
			{
				MarketingName: "Resistracker",
				Name:          "Resistracker",
				Description:   "Acompanhamento de registros",
				AppUrl:        "https://ipsdatalab.shinyapps.io/resistracker_sao_marco/",
				IconUrl:       "https://resistracker.solude.tech/favicon.ico",
				ScreenshotUrl: "https://static.wixstatic.com/media/d0e9f8_40e18c9c8238461fb62e08b04a30b1e4~mv2.png/v1/crop/x_286,y_0,w_946,h_779/fill/w_454,h_374,al_c,q_85,usm_0.66_1.00_0.01,enc_avif,quality_auto/Design%20sem%20nome%20(2).png",
				TagLine:       "Gestão Inteligente de Resistência Bacteriana",
				Benefits:      "Redução de 40% no tempo de identificação de padrões de resistência;Aumento de 60% na eficácia do tratamento inicial;Economia de 30% nos custos com antibióticos",
				Features:      "Monitoramento em tempo real;Análise preditiva de resistência;Suporte à decisão clínica;Relatórios personalizados",
				Tags:          "IA;Microbiologia;Antibióticos",
				LastUpdate:    "2021-09-01",
				Status:        "Online",
				Version:       "1.0.0",
				Price:         0.00,
				IsMarketing:   true,
			},
		}

		if err := db.Create(&services).Error; err != nil {
			return err
		}

		log.Printf("[SeedServices] Criados %d serviços (Resistracker, ...)\n", len(services))
	}
	return nil
}
