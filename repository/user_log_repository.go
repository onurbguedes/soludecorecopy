package repository

import (
	"context"
	"errors"

	"time"

	"github.com/gabrielfmcoelho/platform-core/domain"
	"gorm.io/gorm"
)

type userLogRepository struct {
	db *gorm.DB
}

func NewUserLogRepository(db *gorm.DB) domain.UserLogRepository {
	return &userLogRepository{
		db: db,
	}
}

// Create cria um novo log de usuário no banco
func (r *userLogRepository) Create(ctx context.Context, userLog *domain.UserLog) error {
	if err := r.db.WithContext(ctx).Create(userLog).Error; err != nil {
		return err
	}
	return nil
}

// Fetch retorna todos os logs de usuário
func (r *userLogRepository) Fetch(ctx context.Context) ([]domain.UserLog, error) {
	var logs []domain.UserLog
	if err := r.db.WithContext(ctx).Find(&logs).Error; err != nil {
		return nil, err
	}
	return logs, nil
}

// GetByUserID retorna todos os logs de um usuário específico
func (r *userLogRepository) GetByUserID(ctx context.Context, userID uint) ([]domain.UserLog, error) {
	var logs []domain.UserLog
	if err := r.db.WithContext(ctx).Where("user_id = ?", userID).Find(&logs).Error; err != nil {
		return nil, err
	}
	return logs, nil
}

// GetByDate retorna todos os logs de um usuário específico em uma data específica
func (r *userLogRepository) GetByDate(ctx context.Context, userID uint, date time.Time) ([]domain.UserLog, error) {
	var logs []domain.UserLog
	if err := r.db.WithContext(ctx).Where("user_id = ? AND created_at BETWEEN ? AND ?", userID, date, date.AddDate(0, 0, 1)).Find(&logs).Error; err != nil {
		return nil, err
	}
	return logs, nil
}

// GetUserStatistics retorna a data do último acesso e a contagem de acessos nos últimos 30 dias
func (r *userLogRepository) GetUserStatistics(ctx context.Context, userID uint) (lastAccess time.Time, accessCount30 int64, err error) {
	// Último acesso
	var lastLog domain.UserLog
	if err := r.db.WithContext(ctx).Where("user_id = ?", userID).Order("created_at desc").First(&lastLog).Error; err != nil {
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return time.Time{}, 0, err
		}
		// Se não houver logs, o lastAccess é zero e o erro é ignorado
	}
	lastAccess = lastLog.CreatedAt

	// Contagem de acessos nos últimos 30 dias
	thirtyDaysAgo := time.Now().AddDate(0, 0, -30)
	if err := r.db.WithContext(ctx).Model(&domain.UserLog{}).
		Where("user_id = ? AND created_at >= ?", userID, thirtyDaysAgo).
		Count(&accessCount30).Error; err != nil {
		return time.Time{}, 0, err
	}

	return lastAccess, accessCount30, nil
}

// DeleteByID deleta um log de usuário específico pelo ID
func (r *userLogRepository) DeleteByID(ctx context.Context, id uint) error {
	if err := r.db.WithContext(ctx).Delete(&domain.UserLog{}, id).Error; err != nil {
		return err
	}
	return nil
}
