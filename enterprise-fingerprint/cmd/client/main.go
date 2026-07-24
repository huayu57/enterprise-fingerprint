package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"time"
	"enterprise-fingerprint/internal/domain"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: client <input.json> [server_url]")
		fmt.Println("Example: client scan_data.json http://localhost:8080")
		os.Exit(1)
	}

	inputFile := os.Args[1]
	serverURL := "http://localhost:8080"
	if len(os.Args) > 2 {
		serverURL = os.Args[2]
	}

	// 读取输入文件
	data, err := os.ReadFile(inputFile)
	if err != nil {
		log.Fatalf("Failed to read input file: %v", err)
	}

	var inputs []domain.ScanInput
	if err := json.Unmarshal(data, &inputs); err != nil {
		log.Fatalf("Failed to parse input file: %v", err)
	}

	log.Printf("Loaded %d scan results from %s", len(inputs), inputFile)

	// 发送请求到服务器
	client := &http.Client{
		Timeout: 30 * time.Second,
	}

	requestBody, err := json.Marshal(inputs)
	if err != nil {
		log.Fatalf("Failed to marshal request: %v", err)
	}

	startTime := time.Now()
	resp, err := client.Post(serverURL+"/fingerprint", "application/json", bytes.NewBuffer(requestBody))
	if err != nil {
		log.Fatalf("Failed to connect to server: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		log.Fatalf("Server returned error: %d - %s", resp.StatusCode, string(body))
	}

	// 解析响应
	var results []domain.IdentifyResult
	if err := json.NewDecoder(resp.Body).Decode(&results); err != nil {
		log.Fatalf("Failed to parse response: %v", err)
	}

	duration := time.Since(startTime)

	// 显示结果
	fmt.Printf("\n识别完成！处理时间: %v\n", duration)
	fmt.Printf("总计处理: %d 条结果\n\n", len(results))

	// 格式化输出
	output, err := json.MarshalIndent(results, "", "  ")
	if err != nil {
		log.Printf("Failed to format output: %v", err)
	}

	fmt.Println(string(output))

	// 统计信息
	stats := make(map[string]int)
	for _, result := range results {
		stats[result.Protocol]++
	}

	fmt.Printf("\n统计信息:\n")
	for protocol, count := range stats {
		fmt.Printf("  %s: %d\n", protocol, count)
	}
}
