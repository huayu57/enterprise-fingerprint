package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"
	"enterprise-fingerprint/internal/domain"
	"enterprise-fingerprint/internal/engine"
)

var (
	fingerprintEngine *engine.FingerprintEngine
	VERSION = "1.0.0"
)

func main() {
	// 初始化指纹引擎
	rulesPath := "/app/rules/fingerprints.json"
	if _, err := os.Stat(rulesPath); os.IsNotExist(err) {
		rulesPath = "./rules/fingerprints.json"
	}
	
	var err error
	fingerprintEngine, err = engine.NewFingerprintEngine(rulesPath)
	if err != nil {
		log.Fatalf("Failed to initialize fingerprint engine: %v", err)
	}
	
	log.Println("Fingerprint engine initialized successfully")

	// 设置路由
	http.HandleFunc("/health", healthHandler)
	http.HandleFunc("/fingerprint", fingerprintHandler)

	// 启动服务
	port := "8080"
	if envPort := os.Getenv("PORT"); envPort != "" {
		port = envPort
	}

	log.Printf("Server starting on port %s", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}

// 健康检查接口
func healthHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	health := domain.HealthStatus{
		Status:    "healthy",
		Timestamp: time.Now().Format(time.RFC3339),
		Version:   VERSION,
	}

	json.NewEncoder(w).Encode(health)
}

// 指纹识别接口
func fingerprintHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// 解析请求
	var inputs []domain.ScanInput
	if err := json.NewDecoder(r.Body).Decode(&inputs); err != nil {
		http.Error(w, fmt.Sprintf("Invalid request body: %v", err), http.StatusBadRequest)
		return
	}

	// 批量识别
	results := fingerprintEngine.BatchMatch(r.Context(), inputs)

	// 返回结果
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(results)
}
