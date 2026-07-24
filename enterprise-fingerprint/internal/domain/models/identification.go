package models

import (
	"time"
	"github.com/google/uuid"
)

// 值对象 - IP
type IP struct {
	value string
}

func NewIP(value string) IP {
	return IP{value: value}
}

func (ip IP) String() string {
	return ip.value
}

// 值对象 - Port
type Port struct {
	value int
}

func NewPort(value int) (Port, error) {
	if value < 1 || value > 65535 {
		return Port{}, nil
	}
	return Port{value: value}, nil
}

func (p Port) Value() int {
	return p.value
}

// 值对象 - Banner
type Banner struct {
	content string
	source  string
}

func NewBanner(content, source string) Banner {
	return Banner{content: content, source: source}
}

func (b Banner) Content() string {
	return b.content
}

// 扫描结果
type ScanResult struct {
	IP     IP
	Port   Port
	Banner Banner
}

// 指纹结果
type Fingerprint struct {
	Protocol   string
	Product    string
	Version    string
	OSHint     string
	Confidence float64
}

// 识别ID
type IdentificationID struct {
	value string
}

func NewIdentificationID() IdentificationID {
	return IdentificationID{value: uuid.New().String()}
}

func (id IdentificationID) String() string {
	return id.value
}

// 识别结果 - 聚合根
type Identification struct {
	ID          IdentificationID
	ScanResult  ScanResult
	Fingerprint Fingerprint
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

func NewIdentification(scanResult ScanResult) *Identification {
	return &Identification{
		ID:          NewIdentificationID(),
		ScanResult:  scanResult,
		Fingerprint: Fingerprint{},
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}
}
