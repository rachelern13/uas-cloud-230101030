package ai

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"
)

type ChatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type LlamaRequest struct {
	Model    string        `json:"model"`
	Messages []ChatMessage `json:"messages"`
}

type LlamaResponse struct {
	Choices []struct {
		Message ChatMessage `json:"message"`
	} `json:"choices"`
}

var userHistories = make(map[string][]ChatMessage)
var mu sync.Mutex

func InitAi() {
	fmt.Println("AI Engine (Native HTTP) berhasil diinisialisasi.")
}

func TanyaAi(userID string, userInput string) string {
	instruksiSistem := "Anda adalah FikomBot, asisten virtual resmi Fakultas Ilmu Komputer UDB Surakarta"

	mu.Lock()
	chatHistory := userHistories[userID]
	mu.Unlock()

	var messages []ChatMessage
	messages = append(messages, ChatMessage{Role: "system", Content: instruksiSistem})
	messages = append(messages, chatHistory...)
	messages = append(messages, ChatMessage{Role: "user", Content: userInput})

	reqBody := LlamaRequest{
		Model:    "qwen2.5-0.5b",
		Messages: messages,
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return "Mohon maaf, gagal memproses data permintaan."
	}

	clientHttp := &http.Client{Timeout: 30 * time.Second}
	resp, err := clientHttp.Post("http://localhost:8080/v1/chat/completions", "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		fmt.Println("--> [EROR KONEKSI LLAMA SERVER]: Apakah llama-server sudah dijalankan?", err)
		return "Mohon maaf, gagal terhubung ke server AI lokal."
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "Mohon maaf, gagal membaca respons dari AI."
	}

	var llamaResp LlamaResponse
	if err := json.Unmarshal(body, &llamaResp); err != nil {
		fmt.Println("--> [EROR PARSING RESPONSE]:", err)
		return "Mohon maaf, format jawaban dari AI tidak dikenali."
	}

	var jawabanAi string
	if len(llamaResp.Choices) > 0 {
		jawabanAi = llamaResp.Choices[0].Message.Content
	} else {
		jawabanAi = "Mohon maaf, AI tidak memberikan respon."
	}

	mu.Lock()
	if len(userHistories[userID]) > 10 {
		userHistories[userID] = userHistories[userID][2:]
	}
	userHistories[userID] = append(userHistories[userID], 
		ChatMessage{Role: "user", Content: userInput},
		ChatMessage{Role: "assistant", Content: jawabanAi},
	)
	mu.Unlock()

	return jawabanAi
}