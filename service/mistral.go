package service

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"strings"
)

type MistralRequest struct {
	Model  string `json:"model"`
	Prompt string `json:"prompt"`
	Stream bool   `json:"stream"`
}

func SendToMistral(ctx context.Context, events []string) (string, error) {
	text := strings.Join(events, "\n")

	prompt := `Ты новостной редактор.
Суммаризируй события за последний час.

Требования:
- 5–7 пунктов
- одно предложение на пункт
- без вводных фраз
- без повторов
- нейтральный тон
- на русском языке

Формат:
• ...

Текст:
` + text

	reqBody := MistralRequest{
		Model:  "mistral",
		Prompt: prompt,
		Stream: false,
	}

	data, _ := json.Marshal(reqBody)

	req, err := http.NewRequestWithContext(
		ctx,
		"POST",
		"http://localhost:11434/api/generate",
		bytes.NewBuffer(data),
	)
	if err != nil {
		return "", err
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	var res struct {
		Response string `json:"response"`
	}
	err = json.NewDecoder(resp.Body).Decode(&res)
	return res.Response, err
}
