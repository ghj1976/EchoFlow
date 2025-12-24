package lark

import (
	"context"
	"fmt"

	larkcore "github.com/larksuite/oapi-sdk-go/v3/core"

	larkcontact "github.com/larksuite/oapi-sdk-go/v3/service/contact/v3"
)

// 查询用户名字
// SDK 使用文档：https://open.feishu.cn/document/uAjLw4CM/ukTMukTMukTM/server-side-sdk/golang-sdk-guide/preparations
func (client *Client) GetUserNameByUnionID(union_id string) (string, error) {

	// 创建请求对象
	req := larkcontact.NewGetUserReqBuilder().
		UserId(union_id).
		UserIdType(`union_id`).
		DepartmentIdType(`open_department_id`).
		Build()

	fmt.Println(larkcore.Prettify(req))

	fmt.Println(union_id)

	// 调用 SDK 获取用户信息
	resp, err := client.sdkClient.Contact.V3.User.Get(context.Background(), req)
	if err != nil {
		fmt.Printf("获取用户信息失败: %v\n", err)
		return "", fmt.Errorf("获取用户信息失败: %v", err)
	}
	if !resp.Success() {
		fmt.Printf("logId: %s, error response: \n%s", resp.RequestId(), larkcore.Prettify(resp.CodeError))
		return "", fmt.Errorf("获取用户信息失败: %s", resp.Msg)
	}
	fmt.Println(larkcore.Prettify(resp))

	// 检查整个指针链
	if resp == nil || resp.Data == nil || resp.Data.User == nil || resp.Data.User.Name == nil {
		return "", nil // 或者返回默认字符串
	}
	// 输出用户姓名
	return *resp.Data.User.Name, nil

}
