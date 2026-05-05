package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
)

const GROQ_API_URL = "https://api.groq.com/openai/v1/chat/completions"

type GroqClient struct {
	apiKey string
}

type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type RequestBody struct {
	Model    string    `json:"model"`
	Messages []Message `json:"messages"`
	MaxTokens int      `json:"max_tokens"`
}

type ResponseBody struct {
	Choices []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
	Error *struct {
		Message string `json:"message"`
	} `json:"error"`
}

func NewGroqClient(apiKey string) *GroqClient {
	return &GroqClient{
		apiKey: apiKey,
	}
}

func (gc *GroqClient) Ask(question string) (string, error) {
	// İstek hazırla
	requestBody := RequestBody{
		Model: "mixtral-8x7b-32768", // Groq'un en hızlı modeli
		Messages: []Message{
			{
				Role:    "system",
				Content: "You are a helpful assistant. Please respond in Kurdish (Kurmancî) when asked in Kurdish, and in Turkish when asked in Turkish. Be concise and helpful.",
			},
			{
				Role:    "user",
				Content: question,
			},
		},
		MaxTokens: 500,
	}

	// JSON'a dönüştür
	jsonData, err := json.Marshal(requestBody)
	if err != nil {
		log.Println("JSON hatası:", err)
		return "", err
	}

	// HTTP isteği oluştur
	req, err := http.NewRequest("POST", GROQ_API_URL, bytes.NewBuffer(jsonData))
	if err != nil {
		log.Println("İstek oluşturma hatası:", err)
		return "", err
	}

	// Header'ları ayarla
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", gc.apiKey))
	req.Header.Set("Content-Type", "application/json")

	// İsteği gönder
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		log.Println("API isteği hatası:", err)
		return "", err
	}
	defer resp.Body.Close()

	// Yanıtı oku
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Println("Yanıt okuma hatası:", err)
		return "", err
	}

	// JSON'u parse et
	var respBody ResponseBody
	err = json.Unmarshal(body, &respBody)
	if err != nil {
		log.Println("JSON parse hatası:", err)
		log.Println("Ham yanıt:", string(body))
		return "", err
	}

	// Hata kontrolü
	if respBody.Error != nil {
		return "", fmt.Errorf("Groq API hatası: %s", respBody.Error.Message)
	}

	// Cevap al
	if len(respBody.Choices) > 0 {
		return respBody.Choices[0].Message.Content, nil
	}

	return "", fmt.Errorf("Boş cevap alındı")
}
