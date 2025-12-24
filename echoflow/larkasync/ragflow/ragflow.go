package ragflow

import (
	"bufio"
	"bytes"
	"echoflow/utils"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// 定义单个 RAGFlow 环境的配置
type EnvConfig struct {
	APIKey     string `toml:"APIKEY"`
	ChatID     string `toml:"ChatID"`
	APIBaseURL string `toml:"APIBaseURL"`
}

// ChatRequest 定义请求数据结构
type ChatRequest struct {
	Question  string `json:"question"`   // 跟AI对话的问题
	Stream    bool   `json:"stream"`     // 是否使用流式响应
	SessionID string `json:"session_id"` // 会话 ID，若不提供则生成新的会话。
	UserID    string `json:"user_id"`    // 可选的用户自定义 ID。 仅当未提供 session_id 时有效。
}

// ReferenceChunk 定义返回数据中的参考块结构
type ReferenceChunk struct {
	ID               string  `json:"id"`
	Content          string  `json:"content"`
	DocumentID       string  `json:"document_id"`
	DocumentName     string  `json:"document_name"`
	DatasetID        string  `json:"dataset_id"`
	Similarity       float64 `json:"similarity"`
	VectorSimilarity float64 `json:"vector_similarity"`
	TermSimilarity   float64 `json:"term_similarity"`
}

// Reference 定义返回数据中的参考信息
type Reference struct {
	Total   int              `json:"total"`
	Chunks  []ReferenceChunk `json:"chunks"`
	DocAggs []struct {
		DocName string `json:"doc_name"`
		DocID   string `json:"doc_id"`
		Count   int    `json:"count"`
	} `json:"doc_aggs"`
}

// InnerData 定义返回数据的核心结构
type InnerData struct {
	Answer      string    `json:"answer"`
	Reference   Reference `json:"reference"`
	AudioBinary string    `json:"audio_binary"`
	ID          string    `json:"id"`
	SessionID   string    `json:"session_id"`
	Prompt      string    `json:"prompt"`
}

// NestedData 定义嵌套的 data 结构
type NestedData struct {
	Code    int       `json:"code"`
	Message string    `json:"message"`
	Data    InnerData `json:"data"`
}

// ChatResponse 定义完整返回数据结构
type ChatResponse struct {
	Code int `json:"code"`
	Data any `json:"data"`
}

func RAGFlowChat(env EnvConfig, userid, msg, sessionID, logkey string) (*InnerData, error) {
	// 替换为实际的chat_id和API地址
	apiURL := fmt.Sprintf("%s/api/v1/chats/%s/completions", env.APIBaseURL, env.ChatID)
	fmt.Println(apiURL)
	// 构造请求体
	requestBody := ChatRequest{
		Question:  msg,
		Stream:    true,
		SessionID: sessionID,
		UserID:    userid,
	}

	mapReq := utils.LogEntry{
		Time: time.Now(),
		Key:  logkey,
		ID:   sessionID,
		Body: map[string]any{
			"sessionID": sessionID,
			"userid":    userid,
			"url":       apiURL,
			"body":      requestBody,
		},
	}

	// 记录接受到的消息到日志文件
	if logErr := utils.LogToFile("./logs/ragflow", "reqs.log", mapReq.ToJSON()); logErr != nil {
		fmt.Printf("记录错误日志失败: %v\n", logErr)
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
		fmt.Printf("HTTP request failed with status code %d\n", resp.StatusCode)
		// body, _ := io.ReadAll(resp.Body)
		// fmt.Printf("Response: %s\n", string(body))
		return nil, fmt.Errorf("HTTP request failed with status code %d", resp.StatusCode)
	}

	// 读取响应体
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("error reading response body: %v", err)
	}
	fmt.Println(string(body))

	respBody, err := getSecondLastCompleteJSON(string(body))
	if err != nil {
		return nil, fmt.Errorf("error getting second last complete JSON: %v", err)
	}

	// 解析JSON响应
	var chatResponse ChatResponse
	err = json.Unmarshal([]byte(respBody), &chatResponse)
	if err != nil {
		return nil, fmt.Errorf("error unmarshaling response body: %v", err)
	}

	mapResp := utils.LogEntry{
		Time: time.Now(),
		Key:  logkey,
		ID:   sessionID,
		Body: map[string]any{
			"userid": userid,
			"code":   chatResponse.Code,
			"data":   chatResponse.Data,
		},
	}

	// 记录接受到的消息到日志文件
	if logErr := utils.LogToFile("./logs/ragflow", "resp.log", mapResp.ToJSON()); logErr != nil {
		fmt.Printf("记录错误日志失败: %v\n", logErr)
	}

	if chatResponse.Code != 0 {
		fmt.Println(utils.ToJSON(chatResponse))
		return nil, fmt.Errorf("API error: outer code %d ", chatResponse.Code)
	}

	// Handle both response formats
	var innerData InnerData
	switch data := chatResponse.Data.(type) {
	case string:
		// Handle string format (original format)
		newData := strings.Replace(data, "data:", "", 1)

		// 解析嵌套的 data 部分
		var nestedData NestedData
		if err := json.Unmarshal([]byte(newData), &nestedData); err != nil {
			return nil, fmt.Errorf("failed to unmarshal nested data: %v", err)
		}
		innerData = nestedData.Data
	case map[string]any:
		// Handle direct object format
		dataBytes, err := json.Marshal(data)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal data object: %v", err)
		}
		if err := json.Unmarshal(dataBytes, &innerData); err != nil {
			return nil, fmt.Errorf("failed to unmarshal direct data: %v", err)
		}
	default:
		return nil, fmt.Errorf("unexpected data type in response")
	}

	return &innerData, nil

}

func getSecondLastCompleteJSON(data string) (string, error) {
	reader := bufio.NewReader(strings.NewReader(data))
	var validJSONs []string // Store all successfully parsed JSON strings

	for {
		lineBytes, err := reader.ReadBytes('\n')     // Read until newline
		line := strings.TrimSpace(string(lineBytes)) // Trim spaces and newlines

		if err != nil && err != io.EOF {
			return "", fmt.Errorf("error reading data: %w", err)
		}

		if strings.HasPrefix(line, "data:") {
			jsonStr := strings.TrimPrefix(line, "data:")
			var temp any
			// Only consider truly valid JSON objects
			if err := json.Unmarshal([]byte(jsonStr), &temp); nil == err {
				validJSONs = append(validJSONs, jsonStr)
			}
		}

		if err == io.EOF {
			break // End of file
		}
	}

	// Check if there are at least two valid JSONs
	if len(validJSONs) < 2 {
		return "", fmt.Errorf("not enough complete JSON messages found (need at least 2)")
	}

	// Return the second-to-last valid JSON
	return validJSONs[len(validJSONs)-2], nil
}
