package main

import (
	"strconv"

	"github.com/joho/godotenv"
)

func main() {
	environs := TryAny("Loading environment variables", func() (map[string]string, error) { return godotenv.Read(".env") })
	bot := NewPaymenttoryBot(environs["BOT_TOKEN"])
	timeout := TryOrDefault(strconv.Atoi, environs["BOT_TIMEOUT"], 30)
	bot.Poll(timeout)
}
