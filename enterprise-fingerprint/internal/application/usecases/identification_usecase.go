package usecases

import (
	"context"
	"enterprise-fingerprint/internal/domain/models"
	"enterprise-fingerprint/internal/domain/services"
)

// 识别用例
type IdentificationUseCase struct {
	identificationService services.IdentificationService
	fingerprintEngine     services.FingerprintEngine
	repository            services.IdentificationRepository
}

func NewIdentificationUseCase(
	identificationService services.IdentificationService,
	fingerprintEngine services.FingerprintEngine,
	repository services.IdentificationRepository,
) *IdentificationUseCase {
	return &IdentificationUseCase{
		identificationService: identificationService,
		fingerprintEngine:     fingerprintEngine,
		repository:            repository,
	}
}

func (uc *IdentificationUseCase) Identify(ctx context.Context, scan models.ScanResult) (*models.Identification, error) {
	// 创建识别结果
	identification := models.NewIdentification(scan)
	
	// 指纹匹配
	fingerprint, err := uc.fingerprintEngine.Match(ctx, scan.Banner.Content())
	if err != nil {
		return nil, err
	}
	
	// 端口协议预判
	if fingerprint.Protocol == "" {
		fingerprint.Protocol = uc.fingerprintEngine.GetProtocol(scan.Port.Value())
	}
	
	identification.Fingerprint = *fingerprint
	
	// 持久化
	if err := uc.repository.Save(ctx, identification); err != nil {
		return identification, err // 不影响主流程
	}
	
	return identification, nil
}

func (uc *IdentificationUseCase) BatchIdentify(ctx context.Context, scans []models.ScanResult) ([]*models.Identification, error) {
	results := make([]*models.Identification, 0, len(scans))
	
	for _, scan := range scans {
		result, err := uc.Identify(ctx, scan)
		if err != nil {
			continue // 继续处理其他
		}
		results = append(results, result)
	}
	
	return results, nil
}
