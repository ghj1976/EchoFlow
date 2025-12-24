package lark

// 飞书跟群聊有关的

import (
	"context"
	"fmt"

	larkcore "github.com/larksuite/oapi-sdk-go/v3/core"

	larkim "github.com/larksuite/oapi-sdk-go/v3/service/im/v1"
)

func (client *Client) GetGroupNameByChatID(chat_id string) (string, error) {
	// 创建请求对象
	req := larkim.NewGetChatReqBuilder().
		ChatId(chat_id).
		Build()

	fmt.Println(larkcore.Prettify(req))

	// 调用 SDK 获取用户信息
	resp, err := client.sdkClient.Im.Chat.Get(context.Background(), req)
	if err != nil {
		fmt.Printf("获取群聊信息失败: %v\n", err)
		return "", fmt.Errorf("获取群聊信息失败: %v", err)
	}
	if !resp.Success() {
		fmt.Printf("logId: %s, error response: \n%s", resp.RequestId(), larkcore.Prettify(resp.CodeError))
		return "", fmt.Errorf("获取群聊信息失败: %s", resp.Msg)
	}
	fmt.Println(larkcore.Prettify(resp))

	// 输出用户姓名
	return *resp.Data.Name, nil

}
