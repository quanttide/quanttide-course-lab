// Package config 提供集中化环境变量配置。
package config

import "os"

// Config 是服务端全部配置。
type Config struct {
	ListenAddr string // 监听地址，默认 ":8080"
	LLMAPIKey  string // 大模型密钥：LLM_API_KEY，缺省回退 DEEPSEEK_API_KEY
	LLMBaseURL string // OpenAI 兼容基址，默认 DeepSeek
	LLMModel   string // 模型名，默认 deepseek-chat
}

// Load 从环境变量加载配置，缺失时使用默认值。
func Load() *Config {
	return &Config{
		ListenAddr: getEnv("LISTEN_ADDR", ":8080"),
		LLMAPIKey:  firstEnv("LLM_API_KEY", "DEEPSEEK_API_KEY"),
		LLMBaseURL: getEnv("LLM_BASE_URL", "https://api.deepseek.com/v1"),
		LLMModel:   getEnv("LLM_MODEL", "deepseek-chat"),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func firstEnv(keys ...string) string {
	for _, k := range keys {
		if v := os.Getenv(k); v != "" {
			return v
		}
	}
	return ""
}
