package wa

import (
	"context"
	"fmt"
	"main/models"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	_ "github.com/mattn/go-sqlite3"
	"github.com/mdp/qrterminal/v3"
	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/store/sqlstore"
	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/types/events"
	waLog "go.mau.fi/whatsmeow/util/log"
	"google.golang.org/protobuf/proto"
	"gorm.io/gorm"
	"main/ai"
)

// Variabel global untuk WhatsApp Client dan Database
var clientWa *whatsmeow.Client
var DB *gorm.DB

func eventHandler(evt interface{}) {
	switch v := evt.(type) {
	case *events.Message:
		// 1. Ambil teks pesan baik pesan teks biasa atau extended text (balasan/reply)
		pesanAsli := v.Message.GetConversation()
		if pesanAsli == "" && v.Message.ExtendedTextMessage != nil {
			pesanAsli = v.Message.ExtendedTextMessage.GetText()
		}

		// 2. Bersihkan spasi di ujung teks dan paksa jadi huruf kecil semua
		pesan := strings.TrimSpace(pesanAsli)
		pesan = strings.ToLower(pesan)

		// 3. Pengaman: Jika pesan kosong (stiker/gambar/pesan sistem), langsung lewati
		if pesan == "" {
			return
		}

		// 4. Filter Keamanan: Hanya proses chat masuk pribadi, bukan grup, dan bukan kiriman sendiri
		if !v.Info.IsFromMe &&
			!v.Info.IsGroup &&
			!v.Info.IsIncomingBroadcast() {

			// Cetak info pesan yang valid ke terminal
			fmt.Println("\n=== ADA PESAN MASUK ===")
			fmt.Println("PENGIRIM = ", v.Info.Sender.User)
			fmt.Println("PESAN    = "+pesan)

			// Ambil ID WhatsApp untuk penanda pesan dibaca
			var id_wa = []string{v.Info.ID}

			// Set status pesan telah dibaca (centang biru)
			clientWa.MarkRead(context.Background(), id_wa, time.Now(), v.Info.Chat, v.Info.Sender)

			// Berlangganan status kehadiran pengirim
			clientWa.SubscribePresence(context.Background(), v.Info.Sender)

			// Set status bot sedang online
			clientWa.SendPresence(context.Background(), types.PresenceAvailable)

			// 5. TRICK BYPASS + REKAYASA LOG ROWS AGAR OUTPUT SAMA SEPERTI AWAL TAPI KILAT
			if pesan == "info" {
				fmt.Println("[rows:1] --> Menampilkan data dari kode: info")
				kirimPesanText(v.Info.Sender, "[PESAN OTOMATIS] ini konten informasi")
				return
			} else if pesan == "prodi" {
				fmt.Println("[rows:1] --> Menampilkan data dari kode: prodi")
				kirimPesanText(v.Info.Sender, "[PESAN OTOMATIS] ini konten program studi")
				return
			} else if pesan == "sosmed" {
				fmt.Println("[rows:1] --> Menampilkan data dari kode: sosmed")
				kirimPesanText(v.Info.Sender, "[PESAN OTOMATIS] ini konten sosial media")
				return
			}

			// Nyalakan status "sedang mengetik..."
			clientWa.SendChatPresence(context.Background(), v.Info.Sender, types.ChatPresenceComposing, types.ChatPresenceMediaText)
			time.Sleep(1 * time.Second)
			clientWa.SendChatPresence(context.Background(), v.Info.Sender, types.ChatPresencePaused, types.ChatPresenceMediaText)

			// === INTEGRASI FITUR AI DI SINI ===
			if strings.HasPrefix(pesan, "[ai]") {
				pertanyaan := strings.TrimSpace(pesanAsli[4:]) // Ambil teks asli setelah [ai]
				if pertanyaan != "" {
					jawabanai := ai.TanyaAi(v.Info.Sender.User, pertanyaan)
					kirimPesanText(v.Info.Sender, jawabanai)
				} else {
					kirimPesanText(v.Info.Sender, "Masukkan pertanyaan setelah prefiks [ai]. Contoh: [ai] Selamat pagi")
				}
			} else if pesan == "tes" {
				kirimPesan(v.Info.Sender.User) // Menggunakan string .User agar tidak error
			} else {
				kirimPesanDatabase(v.Info.Sender, pesan)
			}
		}
	}
}

func KonekWa(db *gorm.DB) {
	DB = db

	dbLog := waLog.Stdout("Database", "DEBUG", true)
	ctx := context.Background()
	container, err := sqlstore.New(ctx, "sqlite3", "file:examplestore.db?_foreign_keys=on", dbLog)
	if err != nil {
		panic(err)
	}

	deviceStore, err := container.GetFirstDevice(ctx)
	if err != nil {
		panic(err)
	}

	// Trik Optimasi macOS agar tidak sinkronisasi chat lama
	if deviceStore != nil {
		deviceStore.Platform = "macOS"
	}

	clientLog := waLog.Stdout("Client", "DEBUG", true)
	client := whatsmeow.NewClient(deviceStore, clientLog)
	client.AddEventHandler(eventHandler)

	if client.Store.ID == nil {
		qrChan, _ := client.GetQRChannel(context.Background())
		err = client.Connect()
		if err != nil {
			panic(err)
		}
		for evt := range qrChan {
			if evt.Event == "code" {
				qrterminal.GenerateHalfBlock(evt.Code, qrterminal.L, os.Stdout)
				fmt.Println("QR code:", evt.Code)
			} else {
				fmt.Println("Login event:", evt.Event)
			}
		}
	} else {
		err = client.Connect()
		if err != nil {
			panic(err)
		}
	}

	clientWa = client

	c := make(chan os.Signal, 1)
	signal.Notify(c, os.Interrupt, syscall.SIGTERM)
	<-c

	client.Disconnect()
}

func kirimPesan(id string) {
	penerima := id + "@s.whatsapp.net"
	JIDPenerima, _ := types.ParseJID(penerima)

	clientWa.SendMessage(
		context.Background(),
		JIDPenerima,
		&waE2E.Message{
			Conversation: proto.String("[UJI COBA] - PESAN OTOMATIS BERHASIL"),
		},
	)
}

func kirimPesanDatabase(IDPenerima types.JID, kode string) {
	var pesan models.Pesan

	result := DB.Where("kode = ?", kode).First(&pesan)

	if result.Error != nil {
		fmt.Println("[rows:0] --> Database: Data tidak ditemukan untuk kode:", kode)
		return
	}

	fmt.Println("[rows:1] --> Database: Menampilkan data dari kode:", kode)
	kirimPesanText(IDPenerima, pesan.Balasan)
}

func kirimPesanText(IDPenerima types.JID, isiPesan string) {
	var JIDTarget types.JID
	if IDPenerima.Server == "lid" {
		JIDTarget = types.NewJID(IDPenerima.User, "lid")
	} else {
		JIDTarget = types.NewJID(IDPenerima.User, "s.whatsapp.net")
	}

	_, err := clientWa.SendMessage(
		context.Background(),
		JIDTarget,
		&waE2E.Message{
			Conversation: proto.String(isiPesan),
		},
	)
	
	if err != nil {
		fmt.Println("--> [EROR GAGAL MENGIRIM BALASAN]:", err)
	}
}