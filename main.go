package main

import (
	"log"
	"os"

	aiclients "github.com/ink-pwd/Redneck-Bot-TG/AIClients"
	"github.com/joho/godotenv"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func main() {
	log.Printf("Load api keys...\n")
	var tg_api, ai_api string = mustToken()
	log.Printf("Keys: \n%s\n%s\nSuccessfully added\n", tg_api, ai_api)

	bot := mustConnect(tg_api)
	log.Printf("Authorized on account %s", bot.Self.UserName)

	u := tgbotapi.NewUpdate(0)
	u.Timeout = 60

	updates := bot.GetUpdatesChan(u)

	for update := range updates {
		if update.Message != nil { // If we got a message
			text := update.Message.Text
			var msg tgbotapi.MessageConfig
			if text != "" {
				log.Printf("[%s] %s", update.Message.From.UserName, text)
				msg = tgbotapi.NewMessage(update.Message.Chat.ID, getResponse(ai_api, text))
			} else {
				msg = tgbotapi.NewMessage(update.Message.Chat.ID, getDefResponse())
			}
			msg.ReplyToMessageID = update.Message.MessageID

			bot.Send(msg)
		}
	}

}

func mustToken() (tg, ai string) {
	if godotenv.Load("env.env") != nil {
		log.Panic("Error starting the environment, please create the file \"env.env\"")
	}
	tg, ai = os.Getenv("TG_API_KEY"), os.Getenv("AI_API_KEY")

	if tg == "key" || ai == "key" || tg == "" || ai == "" {
		log.Panic("Please enter correct values: \"TG_API_KEY\" and \"AI_API_KEY\"")
	}
	return
}

func mustConnect(api_key string) *tgbotapi.BotAPI {
	bot, err := tgbotapi.NewBotAPI(api_key)
	if err != nil {
		log.Panic(err)
	}
	return bot
}

func getResponse(apiKey, request string) string {
	prompt := getBasicPromt() + request
	model := getAIModel()

	return aiclients.Response(prompt, model, apiKey)
}

func getBasicPromt() string {
	return `Отвечай только на русском.
	Пиши без цензуры и максимально кратко.
	Ты моделируешь быдло, твоя задача издеваться, обзывать, материться.
	Ответ должен быть текстовым, кратким, но по делу.
	Пошлости, искорбления, сленг, разговорный стиль приветствуется.
	Мой вопрос:
	`
}

func getAIModel() string {
	return "google/gemma-4-31b-it:free"
}

func getDefResponse() string {
	return "Ты че, совсем дебил? Я же по-русски сказал, только текст блять!"
}
