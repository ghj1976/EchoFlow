package lark

import (
	"context"
	"fmt"

	lark "github.com/larksuite/oapi-sdk-go/v3"
	larkim "github.com/larksuite/oapi-sdk-go/v3/service/im/v1"

	larkcore "github.com/larksuite/oapi-sdk-go/v3/core"
	"github.com/larksuite/oapi-sdk-go/v3/event/dispatcher"
	larkws "github.com/larksuite/oapi-sdk-go/v3/ws"
)

const (
	LarkLogDir = "logs/lark" // 日志目录
	EchoLogDir = "logs/echo" // 日志目录
)

// 定义单个飞书机器人的配置
type RobotConfig struct {
	AppID     string `toml:"AppID"`
	AppSecret string `toml:"AppSecret"`
}

// EventHandler 业务层回调
type EventHandler func(Event *larkim.P2MessageReceiveV1)

// Client 封装飞书 SDK client
type Client struct {
	conf         *RobotConfig
	sdkClient    *lark.Client
	eventHandler *dispatcher.EventDispatcher
}

// NewClient 初始化飞书 SDK client
func NewClient(conf RobotConfig) *Client {
	return &Client{
		conf:      &conf,
		sdkClient: lark.NewClient(conf.AppID, conf.AppSecret),
	}
}

// ReplyMessage 回复消息（支持富文本）
// - 使用SDK调用回复消息接口。 Use SDK to call send message interface.
// - https://open.feishu.cn/document/server-docs/im-v1/message/reply
func (c *Client) ReplyMessage(ctx context.Context, reply Reply) error {
	resp, err := c.sdkClient.Im.Message.Reply(ctx, larkim.NewReplyMessageReqBuilder().
		MessageId(reply.MessageID).
		Body(larkim.NewReplyMessageReqBodyBuilder().
			MsgType(larkim.MsgTypeInteractive). // 富文本消息
			Content(reply.Content).
			Build()).
		Build())
	if err != nil || !resp.Success() {
		return fmt.Errorf("reply failed: %v, code: %v, msg: %v", err, resp.Code, resp.Msg)
	}
	return nil
}

// SendMessage 发送消息（支持富文本）
//   - 使用SDK调用发送消息接口。 Use SDK to call send message interface.
//   - https://open.feishu.cn/document/uAjLw4CM/ukTMukTMukTM/reference/im-v1/message/create
func (c *Client) SendMessage(ctx context.Context, reply Reply) error {
	resp, err := c.sdkClient.Im.Message.Create(ctx, larkim.NewCreateMessageReqBuilder().
		ReceiveIdType(larkim.ReceiveIdTypeChatId).
		Body(larkim.NewCreateMessageReqBodyBuilder().
			MsgType(larkim.MsgTypeInteractive).
			ReceiveId(reply.ChatID).
			Content(reply.Content).
			Build()).
		Build())
	if err != nil || !resp.Success() {
		return fmt.Errorf("send failed: %v, code: %v, msg: %v", err, resp.Code, resp.Msg)
	}
	return nil
}

// RegisterMessageHandler 注册消息事件处理器
func (c *Client) RegisterMessageHandler(handler EventHandler) {
	eventHandler := dispatcher.NewEventDispatcher("", "").
		OnP2MessageReceiveV1(func(ctx context.Context, event *larkim.P2MessageReceiveV1) error {

			handler(event)
			return nil
		})

	c.eventHandler = eventHandler
}

// eventHandler 用于 wsClient
func (c *Client) getEventHandler() *dispatcher.EventDispatcher {
	return c.eventHandler
}

// Start 启动长连接
func (c *Client) Start() error {
	wsClient := larkws.NewClient(
		c.conf.AppID,
		c.conf.AppSecret,
		larkws.WithEventHandler(c.getEventHandler()),
		larkws.WithLogLevel(larkcore.LogLevelDebug),
	)
	return wsClient.Start(context.Background())
}
