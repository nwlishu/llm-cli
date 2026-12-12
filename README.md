# llm-cli

A command-line tool for chatting with Llama 3 via Groq API, built with Go.

## Features

- Chat with Llama 3.3 70B from the terminal
- Type `exit` to quit

## Flow

<img src="images/flow.png" width="600">

## Project Structure

```
llm-cli/
├── cmd/
│   └── main.go               # Entry point
├── internal/
│   ├── llm/
│   │   ├── client.go         # Groq API client
│   │   └── types.go          # Request/Response structs
│   └── cli/
│       └── handler.go        # Input loop
├── .env                      # API key (not committed)
├── .gitignore
└── go.mod
```

## Setup

1. Get a free API key at [console.groq.com](https://console.groq.com)

2. Create `.env` file:
```
GROQ_API_KEY=your_api_key_here
```

3. Install dependencies:
```bash
go get github.com/joho/godotenv
```

## Usage

```bash
go run cmd/main.go
```

Then type your message and press Enter. Type `exit` to quit.
