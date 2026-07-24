package engine

import (
	"context"
	"encoding/json"
	"os"
	"regexp"
	"strings"
	"enterprise-fingerprint/internal/domain"
)

// 指纹规则
type FingerprintRule struct {
	Protocol     string       `json:"protocol"`
	Product      string       `json:"product"`
	Regex        string       `json:"regex"`
	VersionGroup int          `json:"version_group"`
	Confidence   float64      `json:"confidence"`
	OSPatterns   []OSPattern  `json:"os_patterns"`
}

type OSPattern struct {
	Regex  string `json:"regex"`
	OSHint string `json:"os_hint"`
}

// 指纹引擎实现
type FingerprintEngine struct {
	rules   []FingerprintRule
	portMap map[int]string
}

func NewFingerprintEngine(rulesPath string) (*FingerprintEngine, error) {
	engine := &FingerprintEngine{
		portMap: make(map[int]string),
	}
	
	// 从外部文件加载规则
	if err := engine.loadRulesFromFile(rulesPath); err != nil {
		return nil, err
	}
	
	engine.initPortMap()
	return engine, nil
}

func (e *FingerprintEngine) loadRulesFromFile(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	
	return json.Unmarshal(data, &e.rules)
}

func (e *FingerprintEngine) initPortMap() {
	e.portMap[22] = "SSH"
	e.portMap[2222] = "SSH"
	e.portMap[80] = "HTTP"
	e.portMap[443] = "HTTP"
	e.portMap[8080] = "HTTP"
	e.portMap[3306] = "MySQL"
	e.portMap[6379] = "Redis"
	e.portMap[21] = "FTP"
}

func (e *FingerprintEngine) Match(ctx context.Context, banner string) (*domain.IdentifyResult, error) {
	// 默认结果
	result := &domain.IdentifyResult{
		Protocol:   "unknown",
		Product:    "",
		Version:    "",
		OSHint:     "",
		Confidence: 0.0,
	}
	
	if banner == "" {
		return result, nil
	}
	
	bannerLower := strings.ToLower(banner)

	// 尝试匹配所有规则
	for _, rule := range e.rules {
		re, err := regexp.Compile(rule.Regex)
		if err != nil {
			continue // 跳过无效正则，不崩溃
		}

		if re.MatchString(bannerLower) {
			// 找到匹配
			matches := re.FindStringSubmatch(bannerLower)
			
			result.Protocol = rule.Protocol
			result.Product = rule.Product
			result.Confidence = rule.Confidence

			// 提取版本号
			if rule.VersionGroup > 0 && len(matches) > rule.VersionGroup {
				result.Version = matches[rule.VersionGroup]
			}

			// 匹配OS提示
			for _, osPattern := range rule.OSPatterns {
				if strings.Contains(bannerLower, strings.ToLower(osPattern.Regex)) {
					result.OSHint = osPattern.OSHint
					break
				}
			}

			return result, nil
		}
	}

	return result, nil
}

func (e *FingerprintEngine) GetProtocol(port int) string {
	if protocol, ok := e.portMap[port]; ok {
		return protocol
	}
	return "unknown"
}

func (e *FingerprintEngine) BatchMatch(ctx context.Context, inputs []domain.ScanInput) []domain.IdentifyResult {
	results := make([]domain.IdentifyResult, len(inputs))

	for i, input := range inputs {
		// 优先尝试指纹匹配
		fingerprint, _ := e.Match(ctx, input.Banner)
		
		// 如果指纹匹配失败，使用端口推断
		if fingerprint.Protocol == "unknown" {
			fingerprint.Protocol = e.GetProtocol(input.Port)
		}

		results[i] = domain.IdentifyResult{
			IP:         input.IP,
			Port:       input.Port,
			Protocol:   fingerprint.Protocol,
			Product:    fingerprint.Product,
			Version:    fingerprint.Version,
			OSHint:     fingerprint.OSHint,
			Confidence: fingerprint.Confidence,
		}
	}

	return results
}
