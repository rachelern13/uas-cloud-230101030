package services

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
	"sync"

	"github.com/openai/openai-go"
	"github.com/openai/openai-go/option"
	"gorm.io/gorm"
)

// Struktur untuk menangkap data dari Telegram API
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

// Memory map untuk menyimpan riwayat percakapan per user Telegram
var (
	chatMemories = make(map[int64][]openai.ChatCompletionMessageParamUnion)
	memoryMutex  sync.Mutex
)

// Fungsi utama Listener Telegram yang akan dipanggil di main.go
func StartSmartTelegramBot(db *gorm.DB) {
	token := os.Getenv("TELEGRAM_TOKEN")
	if token == "" {
		fmt.Println("--> [TELEGRAM WARN]: Token belum di-set di .env, bot batal jalan.")
		return
	}

	fmt.Println("--> [TELEGRAM INFO]: Bot Telegram Pintar (Ravenael AI) aktif & standby...")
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
						// Jalankan pengolahan AI di goroutine terpisah agar responsif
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
	url := fmt.Sprintf("https://api.telegram.org/bot%s/sendMessage", token)

	client := openai.NewClient(
		option.WithBaseURL("http://127.0.0.1:8111/v1/"),
		option.WithAPIKey("saksake-karena-gak-butuh-api-key"),
	)

	ctx := context.Background()

	memoryMutex.Lock()
	history := chatMemories[chatID]

	if strings.ToLower(userInput) == "/start" {
		history = []openai.ChatCompletionMessageParamUnion{}
		chatMemories[chatID] = history
		memoryMutex.Unlock()

		kirimTeksKeTelegram(url, chatID, "🤖 *Halo! Saya Ravenael AI.*\nAda yang bisa saya bantu hari ini? Silakan ajak saya mengobrol!")
		return
	}

	// Tambahkan pesan baru dari user ke riwayat
	history = append(history, openai.UserMessage(userInput))
	chatMemories[chatID] = history
	memoryMutex.Unlock()

	// --- MODIFIKASI DI SINI: PAKSA AI PAKAI BAHASA INDONESIA VIA SYSTEM PROMPT ---
	var finalMessages []openai.ChatCompletionMessageParamUnion
	
	// Kita selipkan instruksi utama di paling atas setiap kali request ke server AI
	systemPrompt := "Kamu adalah Ravenael AI, asisten pintar yang ramah. Kamu WAJIB menjawab seluruh pertanyaan menggunakan Bahasa Indonesia yang baik, santai, jelas, dan mudah dipahami."
	finalMessages = append(finalMessages, openai.SystemMessage(systemPrompt))
	
	// Masukkan seluruh history chat setelah system prompt
	finalMessages = append(finalMessages, history...)
	// ----------------------------------------------------------------------------

	// Kirim finalMessages (yang sudah dipaksa Bahasa Indonesia) ke server AI
	completion, err := client.Chat.Completions.New(ctx, openai.ChatCompletionNewParams{
		Model:    openai.ChatModel("diisi-saksake"),
		Messages: finalMessages, // <-- Ubah variabelnya jadi finalMessages
	})

	var jawabanBot string
	if err != nil {
		jawabanBot = "❌ Maaf, sistem AI lokal sedang sibuk atau belum dinyalakan. Coba lagi nanti ya."
	} else if len(completion.Choices) > 0 {
		jawabanBot = completion.Choices[0].Message.Content
	} else {
		jawabanBot = "🤖 Bot tidak memberikan respon."
	}

	// Simpan jawaban bot ke history asli (tanpa menduplikasi system prompt)
	memoryMutex.Lock()
	chatMemories[chatID] = append(chatMemories[chatID], openai.AssistantMessage(jawabanBot))
	memoryMutex.Unlock()

	kirimTeksKeTelegram(url, chatID, jawabanBot)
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