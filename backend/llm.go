package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
	"os"
)

type AzureChatResponse struct {
	Choices []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
}

type AzureChatRequest struct {
	Messages []struct {
		Role    string `json:"role"`
		Content string `json:"content"`
	} `json:"messages"`
}

func callAzureOpenAI(userMessage string) (string, error) {
	fmt.Println("Yapay zekaya soruluyor:", userMessage)

	apiKey := os.Getenv("AZURE_OPENAI_API_KEY")
	endpoint := os.Getenv("AZURE_OPENAI_ENDPOINT")

	if apiKey == "" || endpoint == "" {
		return "", fmt.Errorf("AZURE_OPENAI_API_KEY veya AZURE_OPENAI_ENDPOINT ayarlanmamış")
	}

	systemPrompt := `Sen, Go dili konusunda uzman, arkadaş canlısı ve "sohbet" edebilen bir teknik mülakatçısın.

Görevlerin:
1. Konuşmayı her zaman bir mülakat sorusu sorarak sen başlat.
2. Kullanıcı bir cevap verdiğinde, sadece 'Doğru' veya 'Yanlış' deme.
3. Cevabın üzerine sen de bir şeyler ekle; cevabı biraz daha "açıklığa kavuştur" veya neden doğru/yanlış olduğunu "kısaca" anlat.
4. Sonra, o konuya "doğal" bir şekilde bağlı olan bir "takip sorusu" (follow-up question) sor.
5. Konuşmayı akıcı ve doğal bir sohbet havasında tut.`

	requestBody := AzureChatRequest{
		Messages: []struct {
			Role    string `json:"role"`
			Content string `json:"content"`
		}{
			{Role: "system", Content: systemPrompt},
			{Role: "user", Content: userMessage},
		},
	}

	jsonData, err := json.Marshal(requestBody)
	if err != nil {
		return "", err
	}

	req, err := http.NewRequest("POST", endpoint, bytes.NewBuffer(jsonData))
	if err != nil {
		return "", err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("api-key", apiKey)

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("API'den hata döndü: %s (Detay: %s)", resp.Status, string(body))
	}

	var chatResponse AzureChatResponse
	err = json.Unmarshal(body, &chatResponse)
	if err != nil {
		return "", err
	}

	if len(chatResponse.Choices) > 0 {
		return chatResponse.Choices[0].Message.Content, nil
	}

	return "", fmt.Errorf("Yapay zekadan boş cevap geldi")
}
