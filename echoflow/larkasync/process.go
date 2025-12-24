package larkasync

/*
代码参考：
https://open.feishu.cn/document/develop-an-echo-bot/explanation-of-example-code
*/

import (
	"context"
	"echoflow/larkasync/lark"
	"echoflow/larkasync/ragflow"
	"echoflow/utils"
	"fmt"
	"log"
	"regexp"
	"strconv"
	"time"

	larkim "github.com/larksuite/oapi-sdk-go/v3/service/im/v1"
)

var (
	larkConfig    *lark.RobotConfig
	ragflowConfig *ragflow.EnvConfig
)

// 来自飞书的，待处理消息队列
var messageQueue = NewChannelQueue(100)

func ConnLark() {
	// 加载配置
	larkConfig, ragflowConfig, _ = LoadConfig()

	// 首次运行
	err := CheckStaleMessages(messageQueue)
	if err != nil {
		fmt.Printf("检查超时消息失败: %v", err)
	}

	// 设置定时任务，每10分钟检查一次
	ticker := time.NewTicker(10 * time.Minute)
	go func() {
		for range ticker.C {
			err := CheckStaleMessages(messageQueue)
			if err != nil {
				fmt.Printf("检查超时消息失败: %v", err)
			}
		}
	}()

	// LoadMessagesToChannelQueue(messageQueue) // 从数据库加载消息到队列

	client := lark.NewClient(*larkConfig)
	client.RegisterMessageHandler(func(event *larkim.P2MessageReceiveV1) {

		msg, err := lark.GetMessageByLarkEvent(event) // 获取消息
		if err != nil {                               // 解析消息失败,直接跳过
			return
		}

		// log.Println("AppID:", event.EventV2Base.Header.AppID)
		// log.Println("TenantKey:", event.EventV2Base.Header.TenantKey)

		log.Println("1111222")
		neadDo := false
		if *event.Event.Message.ChatType == "group" {
			// log.Println("群消息:", msg)
			log.Println("群消息:", msg.Content)
			for _, at := range event.Event.Message.Mentions {
				// 判断是不是@本机器人
				if *at.TenantKey == event.EventV2Base.Header.TenantKey {
					// if *at.Name == larkConfig.BotName {
					log.Println("这是@本机器人的消息，需要处理")
					neadDo = true
					break
				}
				// log.Println("at4:", *at.TenantKey)
				// log.Println("at5:", *at.Name)
				// log.Println("at6:", *at.Key)
			}

		} else {
			neadDo = true
			log.Println("非群聊消息内容:", msg.Content)
		}
		// log.Println("33334444")
		if !neadDo {
			log.Println("不需要处理，跳过")
			return
		}

		// 保存消息到数据库,以防消息丢失
		SaveMessage(*msg)

		// 记录接受到的消息到日志文件
		if logErr := utils.LogToFile("./logs/lark", "reqs.log", msg.ToJSON()); logErr != nil {
			fmt.Printf("记录错误日志失败: %v\n", logErr)
		}
		// 将消息放入队列中
		messageQueue.AddMessage(*msg)

	})
	// 启动异步消息处理 Goroutine
	go processMessages(client, ragflowConfig)

	client.Start()

}

// 异步处理消息
func processMessages(client *lark.Client, ragflowConfig *ragflow.EnvConfig) {
	for {
		message := messageQueue.GetMessage()

		go func(msg lark.Message) {
			// 构建sessionName
			var sessionName string
			// 消息来源 p2p or group
			chatType := msg.ChatType

			// 获取用户姓名
			name, err := client.GetUserNameByUnionID(msg.SenderId)
			fmt.Printf("用户姓名: %s \t %v", name, err)
			msg.Name = name

			if chatType == "group" {
				// 获取群聊名称
				groupName, err := client.GetGroupNameByChatID(msg.ChatID)
				if err != nil {
					fmt.Printf("获取群聊名称失败: %v\n", err)
					return
				}
				sessionName = fmt.Sprintf("%s_%s_%s_%s", chatType, groupName, name, time.Now().Format("20060102150405"))
			} else {
				sessionName = fmt.Sprintf("%s_%s_%s", chatType, name, time.Now().Format("20060102150405"))
			}

			// 默认每次都是一个新的Session，需要历史会话的后面再看哪些场景需要。
			sessionID, err := ragflow.CreateSessionWithChatAssistant(*ragflowConfig, sessionName, msg.SenderId)
			if err != nil {
				sessionID = "7a1ce95023d311f09bd58ad6d9669e80"
			}
			fmt.Printf("sessionID: %s  \t %s \t %v", sessionID, sessionName, err)

			// 这里可以根据需要构建回复的消息内容
			respRAGFlow, err := ragflow.RAGFlowChat(*ragflowConfig, msg.SenderId, msg.Content, sessionID, sessionName)
			if err != nil {
				fmt.Println("Error:", err)
				return
			}
			respMsg := respRAGFlow.Answer

			respFromDoc := ""
			if respRAGFlow.Reference.DocAggs != nil {
				respFromDoc += "知识库：\n"
				for _, doc := range respRAGFlow.Reference.DocAggs {

					// 来自 zhiku 的文档
					numid := ExtractXHTechNumber(doc.DocName)
					if numid > 0 {
						respFromDoc += fmt.Sprintf("- [%s](http://zhiku.ctcfin.com/pages/viewpage.action?pageId=%d)\n", doc.DocName, numid)
						continue
					}

					// 其他知识库文档
					link, err := GetLink(doc.DocName)
					if err != nil {
						respFromDoc += fmt.Sprintf("- %s\n", doc.DocName)
					} else {
						respFromDoc += fmt.Sprintf("- [%s](%s)\n", doc.DocName, link)
					}
				}
			}

			reply, err := msg.BuildRAGReply(respMsg, respFromDoc)
			if err != nil {
				fmt.Println("Error:", err)
				return
			}

			client.ReplyMessage(context.Background(), *reply) // 回复消息

			// 记录日志到数据库
			echoMsg := EchoMessage{
				ReplyTime: time.Now(),
				Message:   msg,
				Output:    respMsg,
				Ragflow:   *respRAGFlow,
			}
			SaveHistoryMessage(echoMsg) // 保存消息到数据库
			DeleteMessage(msg.ID)       // 删除数据库队列中消息

		}(message)
	}
}

func ExtractXHTechNumber(input string) int64 {
	// 定义正则表达式匹配 xhtech/后面跟着的数字
	re := regexp.MustCompile(`^xhtech/(\d+)`)
	matches := re.FindStringSubmatch(input)

	if len(matches) < 2 {
		return 0
	}

	// 将匹配到的字符串转换为数字
	number, err := strconv.ParseInt(matches[1], 10, 64)
	if err != nil {
		return 0
	}

	return number
}
