package usecase

import (
	"context"
	"errors"
	"fmt"

	"github.com/gabrielfmcoelho/platform-core/domain"
	"github.com/gabrielfmcoelho/platform-core/internal"
	"github.com/gabrielfmcoelho/platform-core/internal/parser"
)

type organizationUsecase struct {
	repo        domain.OrganizationRepository
	userLogRepo domain.UserLogRepository
	serviceRepo domain.ServiceRepository
}

// NewOrganizationUsecase retorna uma instância que implementa a interface OrganizationUsecase
func NewOrganizationUsecase(repo domain.OrganizationRepository, userLogRepo domain.UserLogRepository, serviceRepo domain.ServiceRepository) domain.OrganizationUsecase {
	return &organizationUsecase{
		repo:        repo,
		userLogRepo: userLogRepo,
		serviceRepo: serviceRepo,
	}
}

// Create cria uma nova organização
func (uc *organizationUsecase) Create(ctx context.Context, organization *domain.Organization) error {
	if organization.Name == "" {
		return errors.New("organization name is required")
	}

	// Generate a unique 8-character code
	maxAttempts := 5
	for i := 0; i < maxAttempts; i++ {
		code := internal.GenerateRandomCode8()
		// Check uniqueness
		_, err := uc.repo.GetByCode(ctx, code)
		if err != nil && errors.Is(err, domain.ErrNotFound) {
			organization.Code = code
			break
		}
		if i == maxAttempts-1 {
			return errors.New("failed to generate unique organization code")
		}
	}

	if err := uc.repo.Create(ctx, organization); err != nil {
		return err
	}
	return nil
}

// Fetch retorna todas as organizações, convertendo para PublicOrganization
func (uc *organizationUsecase) Fetch(ctx context.Context) ([]domain.PublicOrganization, error) {
	orgs, err := uc.repo.Fetch(ctx)
	if err != nil {
		return nil, err
	}

	var result []domain.PublicOrganization
	for _, org := range orgs {
		result = append(result, parser.ToPublicOrganization(org))
	}
	return result, nil
}

// GetByIdentifier busca organização por ID ou Nome (exemplo)
func (uc *organizationUsecase) GetByIdentifier(ctx context.Context, identifier string) (domain.PublicOrganization, error) {
	// tentar converter identifier para uint
	var org domain.Organization
	var err error

	// se for ID numérico, busca por ID; senão, busca por Nome
	var id uint
	_, scanErr := fmt.Sscanf(identifier, "%d", &id)
	if scanErr == nil {
		org, err = uc.repo.GetByID(ctx, id)
	} else {
		org, err = uc.repo.GetByName(ctx, identifier)
	}
	if err != nil {
		return domain.PublicOrganization{}, err
	}
	return parser.ToPublicOrganization(org), nil
}

// GetUsers retorna a lista de usuários da organização, convertendo para PublicUser com paginação
func (uc *organizationUsecase) GetUsers(ctx context.Context, id, limit, offset uint) ([]domain.PublicUser, error) {
	users, err := uc.repo.GetUsers(ctx, id, limit, offset)
	if err != nil {
		return nil, err
	}

	var publicUsers []domain.PublicUser
	for _, u := range users {
		publicUsers = append(publicUsers, domain.PublicUser{
			ID:               u.ID,
			Email:            u.Email,
			FirstName:        u.Bio.FirstName,
			OrganizationID:   u.OrganizationID,
			OrganizationName: u.Organization.Name,
			RoleID:           u.RoleID,
		})
	}
	return publicUsers, nil
}

// GetUserStatistics retrieves user statistics for an organization
func (uc *organizationUsecase) GetUserStatistics(ctx context.Context, organizationID uint) ([]domain.UserStatistic, error) {
	users, err := uc.repo.GetUsers(ctx, organizationID, 1000, 0) // Limite alto para pegar todos, idealmente paginar
	if err != nil {
		return nil, err
	}

	stats := make([]domain.UserStatistic, 0, len(users))
	for _, user := range users {
		lastAccess, count, err := uc.userLogRepo.GetUserStatistics(ctx, user.ID)
		if err != nil {
			// Logar o erro, mas continuar
			fmt.Printf("could not get stats for user %d: %v\n", user.ID, err)
			continue
		}
		stats = append(stats, domain.UserStatistic{
			Name:          user.Bio.FirstName,
			LastAccess:    lastAccess,
			AccessCount30: count,
		})
	}

	return stats, nil
}

// GetServiceCategories retrieves all unique service categories for an organization
func (uc *organizationUsecase) GetServiceCategories(ctx context.Context, organizationID uint) ([]string, error) {
	services, err := uc.serviceRepo.GetByOrganization(ctx, organizationID)
	if err != nil {
		return nil, err
	}

	categorySet := make(map[string]struct{})
	for _, service := range services {
		categories := internal.ParseDelimitedStrings(service.Tags)
		for _, category := range categories {
			if category != "" {
				categorySet[category] = struct{}{}
			}
		}
	}

	uniqueCategories := make([]string, 0, len(categorySet))
	for category := range categorySet {
		uniqueCategories = append(uniqueCategories, category)
	}

	return uniqueCategories, nil
}

// GetSubscribedServices retorna os serviços que a org está inscrita
func (uc *organizationUsecase) GetSubscribedServices(ctx context.Context, id uint) ([]domain.PublicService, error) {
	return uc.repo.GetSubscribedServices(ctx, id)
}

// Update atualiza uma organização
func (uc *organizationUsecase) Update(ctx context.Context, organizationID uint, organization *domain.Organization) error {
	return uc.repo.Update(ctx, organizationID, organization)
}

// Delete remove a organização
func (uc *organizationUsecase) Delete(ctx context.Context, organizationID uint) error {
	return uc.repo.Delete(ctx, organizationID)
}

// ResetCode generates a new unique code for the organization and updates it
func (uc *organizationUsecase) ResetCode(ctx context.Context, organizationID uint) (string, error) {
	org, err := uc.repo.GetByID(ctx, organizationID)
	if err != nil {
		return "", err
	}
	maxAttempts := 5
	for i := 0; i < maxAttempts; i++ {
		code := internal.GenerateRandomCode8()
		_, err := uc.repo.GetByCode(ctx, code)
		if err != nil && errors.Is(err, domain.ErrNotFound) {
			org.Code = code
			break
		}
		if i == maxAttempts-1 {
			return "", errors.New("failed to generate unique organization code")
		}
	}
	if err := uc.repo.Update(ctx, org.ID, &org); err != nil {
		return "", err
	}
	// TODO: Implement audit log for code changes
	return org.Code, nil
}
