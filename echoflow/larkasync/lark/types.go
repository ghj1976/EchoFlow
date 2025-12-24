package lark

import (
	"encoding/json"
	"fmt"
	"time"

	larkim "github.com/larksuite/oapi-sdk-go/v3/service/im/v1"
)

// 从飞书接受到的信息
// 这个信息需要能落库
type Message struct {
	ReceivedTime time.Time                  `json:"received_time"` // 接受时间
	ID           string                     `json:"id"`            // 消息的唯一标识
	ChatID       string                     `json:"chat_id"`       // 标识消息所属的群组或单聊会话
	ChatType     string                     `json:"chat_type"`     // 来自飞书的消息类型
	Content      string                     `json:"content"`       // 消息的内容
	SenderId     string                     `json:"sender"`        // 发送消息的用户 union_id
	Event        *larkim.P2MessageReceiveV1 `json:"event"`         // 这个是飞书的原始消息
	Name         string                     `json:"name"`          // 发送消息的用户姓名
}

// ToJSON serializes the LogEntry to a single-line JSON string
func (l *Message) ToJSON() string {
	bytes, err := json.Marshal(l)
	if err != nil {
		return ""
	}
	return string(bytes)
}

func GetMessageByLarkEvent(event *larkim.P2MessageReceiveV1) (*Message, error) {

	// 解析消息内容
	var respContent map[string]string
	err := json.Unmarshal([]byte(*event.Event.Message.Content), &respContent)

	// 检查消息类型是否为文本
	if err != nil {
		return nil, err // 解析失败，直接返回
	} else if *event.Event.Message.MessageType != "text" {
		return nil, fmt.Errorf("只接收text类型的消息")
	}

	msg := Message{
		ID:           *event.Event.Message.MessageId,
		ChatID:       *event.Event.Message.ChatId,
		ReceivedTime: time.Now(),
		ChatType:     *event.Event.Message.ChatType,
		Content:      respContent["text"],
		SenderId:     *event.Event.Sender.SenderId.UnionId,
		Event:        event,
	}
	return &msg, nil
}

type Reply struct {
	MessageID string // 回复的消息ID， 只有回复时需要
	ChatID    string // 聊天所在的群组或单聊会话ID， 发新消息时需要
	Content   string
}

// 构建回复
func (msg *Message) BuildReply(content string) Reply {
	return Reply{
		MessageID: msg.ID,
		ChatID:    msg.ChatID,
		Content:   content,
	}
}

// 构建 包含引用来源的回复
func (msg *Message) BuildRAGReply(content, docs string) (*Reply, error) {

	requestBody := map[string]any{

		"elements": []map[string]any{
			{
				"tag": "div",
				"text": map[string]any{
					"content": content,
					"tag":     "lark_md",
				},
			},
			{
				"tag":        "hr",
				"element_id": "custom_id",
				"margin":     "0px 0px 0px 0px",
			},
			{
				"tag": "div",
				"text": map[string]any{
					"content": docs,
					"tag":     "lark_md",
				},
			},
		},
	}
	jsonData, err := json.Marshal(requestBody)
	if err != nil {
		fmt.Println("Error marshalling JSON:", err)
		return nil, err
	}

	return &Reply{
		MessageID: msg.ID,
		ChatID:    msg.ChatID,
		Content:   string(jsonData),
	}, nil
}
