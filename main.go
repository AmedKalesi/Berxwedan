package main

import (
	"fmt"
	"log"
	"os"
	"strings"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/joho/godotenv"
)

var bot *tgbotapi.BotAPI
var groqClient *GroqClient

func init() {
	// .env dosyasını yükle
	godotenv.Load()
}

func main() {
	var err error

	// Telegram Bot Token
	botToken := os.Getenv("TELEGRAM_BOT_TOKEN")
	if botToken == "" {
		log.Fatal("TELEGRAM_BOT_TOKEN çevre değişkeni gerekli")
	}

	// Groq API Key
	groqKey := os.Getenv("GROQ_API_KEY")
	if groqKey == "" {
		log.Fatal("GROQ_API_KEY çevre değişkeni gerekli")
	}

	// Telegram Bot başlat
	bot, err = tgbotapi.NewBotAPI(botToken)
	if err != nil {
		log.Fatal("Bot oluşturulamadı:", err)
	}

	// Groq istemcisi başlat
	groqClient = NewGroqClient(groqKey)

	log.Printf("✅ Bot başladı: @%s", bot.Self.UserName)

	// Update'leri dinle
	u := tgbotapi.NewUpdate(0)
	u.Timeout = 60

	updates := bot.GetUpdatesChan(u)

	for update := range updates {
		if update.Message == nil {
			continue
		}

		handleMessage(update.Message)
	}
}

func handleMessage(message *tgbotapi.Message) {
	log.Printf("[%s] %s: %s", message.Chat.FirstName, message.From.UserName, message.Text)

	cmd := strings.Fields(message.Text)
	if len(cmd) == 0 {
		return
	}

	command := strings.ToLower(cmd[0])

	var response string

	switch command {
	case "/destpeke":
		response = getWelcomeMessage(message.From.FirstName)

	case "/alîkarî":
		response = getHelpMessage()

	case "/ai":
		if len(cmd) < 2 {
			response = "❌ Lütfen sorunuzu yazın: /ai [soru]"
		} else {
			question := strings.Join(cmd[1:], " ")
			response = askGroqAI(message.Chat.ID, question)
		}

	default:
		response = fmt.Sprintf("❓ Bilinmeyen komut. Yardım için /alîkarî yazın.")
	}

	msg := tgbotapi.NewMessage(message.Chat.ID, response)
	msg.ParseMode = "HTML"

	_, err := bot.Send(msg)
	if err != nil {
		log.Println("Mesaj gönderilemedi:", err)
	}
}

func askGroqAI(chatID int64, question string) string {
	response, err := groqClient.Ask(question)
	if err != nil {
		log.Println("Groq hatası:", err)
		return "❌ Yapay zeka hata verdi. Lütfen tekrar deneyin."
	}

	if len(response) > 4096 {
		response = response[:4093] + "..."
	}

	return response
}
