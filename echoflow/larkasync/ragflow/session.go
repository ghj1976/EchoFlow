package ragflow

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

type GetSessionIDByUserIDResp struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    []struct {
		Chat       string `json:"chat"`
		CreateDate string `json:"create_date"`
		CreateTime int64  `json:"create_time"`
		ID         string `json:"id"`
		Messages   []struct {
			Content string `json:"content"`
			Role    string `json:"role"`
		} `json:"messages"`
		Name       string `json:"name"`
		UpdateDate string `json:"update_date"`
		UpdateTime int64  `json:"update_time"`
	} `json:"data"`
}

func GetSessionIDByUserID(env EnvConfig, userid string) (string, string, error) {
	// 替换为实际的chat_id和API地址
	apiURL := fmt.Sprintf("%s/api/v1/chats/%s/sessions?user_id=%s", env.APIBaseURL, env.ChatID, userid)
	fmt.Println(apiURL)

	// 构造HTTP请求
	req, err := http.NewRequest("GET", apiURL, nil)
	if err != nil {
		return "", "", fmt.Errorf("error creating HTTP request: %v", err)
	}

	// 添加请求头
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", env.APIKey))
	fmt.Println(req.Header)

	// 发送HTTP请求
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return "", "", fmt.Errorf("error sending HTTP request: %v", err)
	}
	defer resp.Body.Close()

	// 检查HTTP响应状态
	if resp.StatusCode != http.StatusOK {
		return "", "", fmt.Errorf("HTTP request failed with status code %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", "", fmt.Errorf("error reading response body: %v", err)
	}

	fmt.Println(string(body))

	// 解析JSON响应
	var respSession GetSessionIDByUserIDResp
	err = json.Unmarshal(body, &respSession)
	if err != nil {
		return "", "", fmt.Errorf("error unmarshaling response body: %v", err)
	}

	if respSession.Code != 0 {
		return "no", "", fmt.Errorf("API error: %s", respSession.Message)
	}

	if len(respSession.Data) == 0 {
		return "no", "", fmt.Errorf("API error: %s", "没有找到会话")
	}

	return respSession.Data[0].ID, respSession.Data[0].Name, nil
}

type CreateSessionWithChatAssistantRequest struct {
	Name   string `json:"name"`
	UserId string `json:"user_id"`
}

type CreateSessionWithChatAssistantResponse struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    struct {
		ChatID     string `json:"chat_id"`
		CreateDate string `json:"create_date"`
		CreateTime int64  `json:"create_time"`
		ID         string `json:"id"`
		Messages   []struct {
			Content string `json:"content"`
			Role    string `json:"role"`
		} `json:"messages"`
		Name       string `json:"name"`
		UpdateDate string `json:"update_date"`
		UpdateTime int64  `json:"update_time"`
	} `json:"data"`
}

func CreateSessionWithChatAssistant(env EnvConfig, name, userid string) (string, error) {
	// 替换为实际的chat_id和API地址
	apiURL := fmt.Sprintf("%s/api/v1/chats/%s/sessions", env.APIBaseURL, env.ChatID)
	fmt.Println(apiURL)
	// 构造请求体
	requestBody := CreateSessionWithChatAssistantRequest{
		Name:   name,
		UserId: userid,
	}

	// 将请求体编码为JSON
	jsonBody, err := json.Marshal(requestBody)
	if err != nil {
		return "", fmt.Errorf("error marshaling request body: %v", err)
	}
	fmt.Println(string(jsonBody))

	// 构造HTTP请求
	req, err := http.NewRequest("POST", apiURL, bytes.NewBuffer(jsonBody))
	if err != nil {
		return "", fmt.Errorf("error creating HTTP request: %v", err)
	}

	// 添加请求头
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", env.APIKey))
	fmt.Println(req.Header)

	// 发送HTTP请求
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("error sending HTTP request: %v", err)
	}
	defer resp.Body.Close()

	// 检查HTTP响应状态
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("HTTP request failed with status code %d", resp.StatusCode)
	}

	// 读取响应体
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("error reading response body: %v", err)
	}
	// fmt.Println(string(body))

	// 解析JSON响应
	var sessionResponse CreateSessionWithChatAssistantResponse
	err = json.Unmarshal(body, &sessionResponse)
	if err != nil {
		return "", fmt.Errorf("error unmarshaling response body: %v", err)
	}
	if sessionResponse.Code != 0 {
		return "", fmt.Errorf("API error: %s", sessionResponse.Message)
	}

	return sessionResponse.Data.ID, nil
}

// 更新session名字和归属用户
func UpdateSessionWithChatAssistant(env EnvConfig, sessionID, name, userid string) error {
	// 替换为实际的chat_id和API地址
	apiURL := fmt.Sprintf("%s/api/v1/chats/%s/sessions/%s", env.APIBaseURL, env.ChatID, sessionID)
	fmt.Println(apiURL)
	// 构造请求体
	requestBody := CreateSessionWithChatAssistantRequest{
		Name:   name,
		UserId: userid,
	}

	// 将请求体编码为JSON
	jsonBody, err := json.Marshal(requestBody)
	if err != nil {
		return fmt.Errorf("error marshaling request body: %v", err)
	}
	// fmt.Println(string(jsonBody))

	// 构造HTTP请求
	req, err := http.NewRequest("PUT", apiURL, bytes.NewBuffer(jsonBody))
	if err != nil {
		return fmt.Errorf("error creating HTTP request: %v", err)
	}

	// 添加请求头
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", env.APIKey))
	fmt.Println(req.Header)

	// 发送HTTP请求
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("error sending HTTP request: %v", err)
	}
	defer resp.Body.Close()

	// 检查HTTP响应状态
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("HTTP request failed with status code %d", resp.StatusCode)
	}

	// 读取响应体
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("error reading response body: %v", err)
	}
	fmt.Println(string(body))

	// 解析JSON响应
	var sessionResponse CreateSessionWithChatAssistantResponse
	err = json.Unmarshal(body, &sessionResponse)
	if err != nil {
		return fmt.Errorf("error unmarshaling response body: %v", err)
	}
	if sessionResponse.Code != 0 {
		return fmt.Errorf("API error: %s", sessionResponse.Message)
	}

	return nil
}
