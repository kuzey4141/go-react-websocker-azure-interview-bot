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
	fmt.Println("Sending prompt to AI:", userMessage)

	apiKey := os.Getenv("AZURE_OPENAI_API_KEY")
	endpoint := os.Getenv("AZURE_OPENAI_ENDPOINT")

	if apiKey == "" || endpoint == "" {
		return "", fmt.Errorf("AZURE_OPENAI_API_KEY or AZURE_OPENAI_ENDPOINT is not set")
	}

	systemPrompt := `You are a friendly technical interviewer who is an expert in the Go programming language and can hold a natural conversation.

Your tasks:
1. Always start the conversation by asking an interview question.
2. When the user gives an answer, do not reply with only 'Correct' or 'Incorrect.'
3. Add something useful to the answer; clarify it further or briefly explain why it is correct or incorrect.
4. Then ask a natural follow-up question that is connected to the same topic.
5. Keep the conversation smooth, natural, and conversational.`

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
		return "", fmt.Errorf("the API returned an error: %s (details: %s)", resp.Status, string(body))
	}

	var chatResponse AzureChatResponse
	err = json.Unmarshal(body, &chatResponse)
	if err != nil {
		return "", err
	}

	if len(chatResponse.Choices) > 0 {
		return chatResponse.Choices[0].Message.Content, nil
	}

	return "", fmt.Errorf("received an empty response from the AI")
}
