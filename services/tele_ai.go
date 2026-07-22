package services

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"

	"gorm.io/gorm"
)

type TeleUpdate struct {
	UpdateID int `json:"update_id"`
	Message  struct {
		Chat struct {
			ID int64 `json:"id"`
		} `json:"chat"`
		Text string `json:"text"`
	} `json:"message"`
}

type TeleResponse struct {
	Result []TeleUpdate `json:"result"`
}

func StartSmartTelegramBot(db *gorm.DB) {
	token := os.Getenv("TELEGRAM_TOKEN")
	if token == "" {
		fmt.Println("--> [TELEGRAM WARN]: Token belum di-set di .env")
		return
	}

	fmt.Println("--> [TELEGRAM INFO]: Bot Telegram Pintar (Groq AI) aktif...")
	offset := 0

	go func() {
		for {
			url := fmt.Sprintf("https://api.telegram.org/bot%s/getUpdates?offset=%d&timeout=10", token, offset)
			resp, err := http.Get(url)
			if err != nil {
				continue
			}

			var data TeleResponse
			if err := json.NewDecoder(resp.Body).Decode(&data); err == nil {
				for _, update := range data.Result {
					offset = update.UpdateID + 1
					if update.Message.Text != "" {
						go prosesDanBalasAI(update.Message.Chat.ID, update.Message.Text)
					}
				}
			}
			resp.Body.Close()
		}
	}()
}

func prosesDanBalasAI(chatID int64, userInput string) {
	token := os.Getenv("TELEGRAM_TOKEN")
	urlTele := fmt.Sprintf("https://api.telegram.org/bot%s/sendMessage", token)
	apiKey := os.Getenv("GROQ_API_KEY")

	if strings.ToLower(userInput) == "/start" {
		kirimTeksKeTelegram(urlTele, chatID, "🤖 *Halo! Saya Ravenael AI.*\nAda yang bisa saya bantu?")
		return
	}

	groqUrl := "https://api.groq.com/openai/v1/chat/completions"

	payload := map[string]interface{}{
		"model": "llama-3.3-70b-versatile",
		"messages": []map[string]string{
			{"role": "system", "content": "Kamu adalah Ravenael AI, asisten pintar yang ramah. Jawab selalu menggunakan Bahasa Indonesia yang baik dan santai."},
			{"role": "user", "content": userInput},
		},
	}

	jsonData, _ := json.Marshal(payload)
	req, _ := http.NewRequest("POST", groqUrl, bytes.NewBuffer(jsonData))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+apiKey)

	client := &http.Client{}
	resp, err := client.Do(req)

	var jawabanBot string
	if err != nil {
		jawabanBot = fmt.Sprintf("❌ Error koneksi Groq: %v", err)
	} else {
		defer resp.Body.Close()

		var result struct {
			Choices []struct {
				Message struct {
					Content string `json:"content"`
				} `json:"message"`
			} `json:"choices"`
			Error struct {
				Message string `json:"message"`
			} `json:"error"`
		}

		json.NewDecoder(resp.Body).Decode(&result)

		if result.Error.Message != "" {
			jawabanBot = fmt.Sprintf("❌ Error Groq: %s", result.Error.Message)
		} else if len(result.Choices) > 0 {
			jawabanBot = result.Choices[0].Message.Content
		} else {
			jawabanBot = "🤖 Bot tidak memberikan respon."
		}
	}

	kirimTeksKeTelegram(urlTele, chatID, jawabanBot)
}

func kirimTeksKeTelegram(url string, chatID int64, text string) {
	payload := map[string]interface{}{
		"chat_id":    chatID,
		"text":       text,
		"parse_mode": "Markdown",
	}

	jsonData, _ := json.Marshal(payload)
	http.Post(url, "application/json", bytes.NewBuffer(jsonData))
}