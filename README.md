# Redneck-Bot-TG

Telegram bot powered by OpenRouter AI models.

## Features

* Telegram bot integration
* OpenRouter API support
* Custom system prompt
* Environment variable configuration
* Lightweight Go implementation

## Technologies

* Go
* Telegram Bot API
* OpenRouter
* Godotenv

## Configuration

Create `env.env` in the project root:

```env
TG_API_KEY=your_telegram_token
AI_API_KEY=your_openrouter_api_key
```

## Run

```bash
go mod tidy
go run main.go
```

## Project Structure

```text
.
├── AIClients/
│   └── openrouter.go
├── main.go
├── go.mod
├── go.sum
└── env.env
```

## Behavior

The bot receives messages from Telegram, sends the request to an AI model through OpenRouter, and returns the generated response back to the chat.

## Model

Default model:

```text
google/gemma-4-31b-it:free
```

## License

MIT
