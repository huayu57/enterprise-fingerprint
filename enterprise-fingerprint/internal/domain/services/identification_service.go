package services

import (
	"context"
	"enterprise-fingerprint/internal/domain/models"
)

// 识别服务接口
type IdentificationService interface {
	Identify(ctx context.Context, scan models.ScanResult) (*models.Identification, error)
	BatchIdentify(ctx context.Context, scans []models.ScanResult) ([]*models.Identification, error)
}

// 仓储接口
type IdentificationRepository interface {
	Save(ctx context.Context, identification *models.Identification) error
	FindByID(ctx context.Context, id models.IdentificationID) (*models.Identification, error)
}

// 指纹引擎接口
type FingerprintEngine interface {
	Match(ctx context.Context, banner string) (*models.Fingerprint, error)
	GetProtocol(port int) string
}
