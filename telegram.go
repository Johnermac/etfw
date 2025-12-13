package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/joho/godotenv"
)

var telegramClient = &http.Client{
    Timeout: 10 * time.Second,
}

func SendTelegram(message string) error {
    godotenv.Load()
    token := os.Getenv("TELEGRAM_BOT_TOKEN")
    chatID := os.Getenv("TELEGRAM_CHAT_ID")

    if token == "" || chatID == "" {
        return fmt.Errorf("telegram env vars missing")
    }

    url := fmt.Sprintf(
        "https://api.telegram.org/bot%s/sendMessage",
        token,
    )

    payload := map[string]string{
        "chat_id": chatID,
        "text":    message,
    }

    body, _ := json.Marshal(payload)

    req, err := http.NewRequest("POST", url, bytes.NewBuffer(body))
    if err != nil {
        return err
    }

    req.Header.Set("Content-Type", "application/json")

    resp, err := telegramClient.Do(req)
    if err != nil {
        return err
    }
    defer resp.Body.Close()

    if resp.StatusCode != 200 {
        return fmt.Errorf("telegram bad status: %d", resp.StatusCode)
    }

    return nil
}

func FormatAlert(
    symbol string,
    threshold float64,
    price float64,
    peak float64,
) string {

    return fmt.Sprintf(
        "%s drawdown alert\n"+
            "Threshold: %.0f%%\n"+
            "Current: %.2f\n"+
            "Peak: %.2f",
        symbol,
        threshold,
        price,
        peak,
    )
}
