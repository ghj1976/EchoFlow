package larkasync

import (
	"database/sql"
	"echoflow/larkasync/lark"
	"echoflow/larkasync/ragflow"
	"echoflow/utils"
	"fmt"
	"log"
	"os"
	"time"

	_ "modernc.org/sqlite"
)

func init() {
	// 打开数据库（如果不存在，将自动创建）
	database, err := sql.Open("sqlite", "./history.db")
	if err != nil {
		log.Fatalf("无法打开数据库: %v", err)
		os.Exit(-1)
	}

	// 检查表是否存在，不存在则创建
	tableName := "history_messages"
	if !tableExists(database, tableName) {
		createTableSQL := fmt.Sprintf(`
		CREATE TABLE %s (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			msgid TEXT NOT NULL,
			chatid TEXT NOT NULL,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			chat_type TEXT NOT NULL,
			sender TEXT NOT NULL,
			input TEXT NOT NULL,
			lark_event TEXT NOT NULL,
			reply_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			output TEXT NOT NULL,
			ragflow TEXT NOT NULL
		);`, tableName)

		_, err := database.Exec(createTableSQL)
		if err != nil {
			log.Fatalf("无法创建表: %v", err)
			os.Exit(-1)
		}
		fmt.Printf("表 %s 已成功创建\n", tableName)
	} else {
		fmt.Printf("表 %s 已存在\n", tableName)
	}
}

type EchoMessage struct {
	lark.Message
	ReplyTime time.Time         `json:"reply_time"`
	Output    string            `json:"output"`
	Ragflow   ragflow.InnerData `json:"ragflow"`
}

// 保存消息到数据库
func SaveHistoryMessage(msg EchoMessage) error {
	// 打开数据库
	database, err := sql.Open("sqlite", "./history.db")
	if err != nil {
		return fmt.Errorf("无法打开数据库: %v", err)

	}
	defer database.Close()

	// 插入消息
	insertSQL := `INSERT INTO history_messages (msgid,chatid, created_at, chat_type, sender, input, lark_event,reply_at,output,ragflow) VALUES (?, ?, ?, ?, ?, ?, ?,?,?,?)`
	_, err = database.Exec(insertSQL, msg.ID, msg.ChatID, msg.ReceivedTime.Format(time.RFC3339Nano),
		msg.ChatType, msg.SenderId, msg.Content, utils.ToJSON(msg.Event), msg.ReplyTime.Format(time.RFC3339Nano),
		msg.Output, utils.ToJSON(msg.Ragflow))
	if err != nil {
		return fmt.Errorf("无法插入消息: %v", err)

	}

	return nil
}
