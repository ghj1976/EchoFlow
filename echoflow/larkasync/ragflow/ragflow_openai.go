package ragflow

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

type RAGFlowRequset struct {
	ReceivedTime time.Time   `json:"received_time"`
	ChatID       string      `json:"chat_id"`
	APIURL       string      `json:"api_url"`
	Body         RequestBody `json:"body"`
}

// RequestBody 定义请求体的结构
type RequestBody struct {
	Model    string      `json:"model"`
	Messages []RFMessage `json:"messages"`
	Stream   bool        `json:"stream"`
}

// Message 定义消息的结构
type RFMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// Response 定义响应的结构
type Response struct {
	ID      string   `json:"id"`
	Object  string   `json:"object"`
	Created int64    `json:"created"`
	Model   string   `json:"model"`
	Choices []Choice `json:"choices"`
	Usage   Usage    `json:"usage"`
}

// Choice 定义响应中Choices的结构
type Choice struct {
	Message      RFMessage `json:"message"`
	FinishReason string    `json:"finish_reason"`
	Index        int       `json:"index"`
}

// Usage 定义响应中Usage的结构
type Usage struct {
	PromptTokens     int `json:"prompt_tokens"`
	CompletionTokens int `json:"completion_tokens"`
	TotalTokens      int `json:"total_tokens"`
}

func RAGFlowChat_OpenAI(env EnvConfig, msg string) (*Response, error) {
	// 替换为实际的chat_id和API地址
	apiURL := fmt.Sprintf("%s/api/v1/chats_openai/%s/chat/completions", env.APIBaseURL, env.ChatID)
	fmt.Println(apiURL)
	// 构造请求体
	requestBody := RequestBody{
		Model: "gpt-4",
		Messages: []RFMessage{
			{Role: "user", Content: msg},
		},
		Stream: false,
	}

	// 将请求体编码为JSON
	jsonBody, err := json.Marshal(requestBody)
	if err != nil {
		return nil, fmt.Errorf("error marshaling request body: %v", err)
	}
	fmt.Println(string(jsonBody))

	// 构造HTTP请求
	req, err := http.NewRequest("POST", apiURL, bytes.NewBuffer(jsonBody))
	if err != nil {
		return nil, fmt.Errorf("error creating HTTP request: %v", err)
	}

	// 添加请求头
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", env.APIKey))
	fmt.Println(req.Header)

	// 发送HTTP请求
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("error sending HTTP request: %v", err)
	}
	defer resp.Body.Close()

	// 检查HTTP响应状态
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP request failed with status code %d", resp.StatusCode)
	}

	// 读取响应体
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("error reading response body: %v", err)
	}

	// 解析JSON响应
	var response Response
	err = json.Unmarshal(body, &response)
	if err != nil {
		return nil, fmt.Errorf("error unmarshaling response body: %v", err)
	}

	// // 输出解析后的数据
	// fmt.Printf("Response ID: %s\n", response.ID)
	// fmt.Printf("Model: %s\n", response.Model)
	// for _, choice := range response.Choices {
	// 	fmt.Printf("Message: %s\n", choice.Message.Content)
	// }
	// fmt.Printf("Total Tokens: %d\n", response.Usage.TotalTokens)

	return &response, nil

	// 返回第一个Choice的消息内容
	// return response.Choices[0].Message.Content
}
