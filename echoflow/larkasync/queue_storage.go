package larkasync

import (
	"database/sql"
	"echoflow/larkasync/lark"
	"echoflow/utils"
	"encoding/json"
	"fmt"
	"log"
	"time"

	_ "modernc.org/sqlite"
)

func init() {
	// 打开数据库（如果不存在，将自动创建）
	database, err := sql.Open("sqlite", "./queue.db")
	if err != nil {
		log.Fatalf("无法打开数据库: %v", err)
	}

	// 检查  待处理飞书消息表 是否存在，不存在则创建
	tableName := "lark_messages"
	if !tableExists(database, tableName) {
		createTableSQL := fmt.Sprintf(`
		CREATE TABLE %s (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			msgid TEXT NOT NULL,
			chatid TEXT NOT NULL,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			chat_type TEXT NOT NULL,
			sender TEXT NOT NULL,
			content TEXT NOT NULL,
			event TEXT NOT NULL
		);`, tableName)

		_, err := database.Exec(createTableSQL)
		if err != nil {
			log.Fatalf("无法创建表: %v", err)
		}

		// 创建索引
		_, err = database.Exec(fmt.Sprintf("CREATE INDEX idx_msgid ON %s (msgid);", tableName))
		if err != nil {
			log.Fatalf("无法创建索引: %v", err)
		}

		fmt.Printf("表 %s 已成功创建\n", tableName)
	} else {
		fmt.Printf("表 %s 已存在\n", tableName)
	}

	// 检查  链接地址表 是否存在，不存在则创建
	tableName = "links"
	if !tableExists(database, tableName) {
		createTableSQL := fmt.Sprintf(`
		CREATE TABLE %s (
    		title TEXT NOT NULL PRIMARY KEY,
    		url TEXT NOT NULL
		);`, tableName)

		_, err := database.Exec(createTableSQL)
		if err != nil {
			log.Fatalf("无法创建表: %v", err)
		} else {
			fmt.Printf("表 %s 已成功创建\n", tableName)
		}
	} else {
		fmt.Printf("表 %s 已存在\n", tableName)
	}
}

// 检查表是否存在
func tableExists(db *sql.DB, tableName string) bool {
	query := `SELECT name FROM sqlite_master WHERE type='table' AND name=?`
	row := db.QueryRow(query, tableName)
	var name string
	err := row.Scan(&name)
	return err == nil && name == tableName
}

// 保存消息到数据库
func SaveMessage(msg lark.Message) error {
	// 打开数据库
	database, err := sql.Open("sqlite", "./queue.db")
	if err != nil {
		return fmt.Errorf("无法打开数据库: %v", err)
	}
	defer database.Close()

	// 插入消息
	insertSQL := `INSERT INTO lark_messages (msgid,chatid, created_at, chat_type, sender, content, event) VALUES (?, ?, ?, ?, ?, ?,?)`
	_, err = database.Exec(insertSQL, msg.ID, msg.ChatID, msg.ReceivedTime.Format(time.RFC3339Nano), msg.ChatType, msg.SenderId, msg.Content, utils.ToJSON(msg.Event))
	if err != nil {
		return fmt.Errorf("无法插入消息: %v", err)
	}

	return nil
}

// 删除指定消息
func DeleteMessage(msgID string) error {
	// 打开数据库
	database, err := sql.Open("sqlite", "./queue.db")
	if err != nil {
		return fmt.Errorf("无法打开数据库: %v", err)
	}
	defer database.Close()

	// 删除消息
	deleteSQL := `DELETE FROM lark_messages WHERE msgid = ?`
	_, err = database.Exec(deleteSQL, msgID)
	if err != nil {
		return fmt.Errorf("无法删除消息: %v", err)
	}

	return nil
}


// 把存储的消息全读取到Channel内存中，解决重启后，内存中数据丢失的问题
func LoadMessagesToChannelQueue(LarkMessageChannel *ChannelQueue) error {
	// 打开数据库
	database, err := sql.Open("sqlite", "./queue.db")
	if err != nil {
		return fmt.Errorf("无法打开数据库: %v", err)
	}
	defer database.Close()

	// 查询所有消息
	querySQL := `SELECT msgid,chatid, created_at, chat_type, sender, content, event FROM lark_messages`
	rows, err := database.Query(querySQL)
	if err != nil {
		return fmt.Errorf("无法查询消息: %v", err)
	}
	defer rows.Close()

	for rows.Next() {
		var msg lark.Message
		var event string
		err = rows.Scan(&msg.ID, &msg.ChatID, &msg.ReceivedTime, &msg.ChatType, &msg.SenderId, &msg.Content, &event)
		if err != nil {
			return fmt.Errorf("无法扫描消息: %v", err)
		}

		err := json.Unmarshal([]byte(event), &msg.Event)
		if err != nil {
			log.Printf("Error unmarshaling JSON: %v", err)
			return nil
		}

		// 将消息发送到通道
		LarkMessageChannel.AddMessage(msg)
	}

	return nil
}

// FromJSON converts a JSON string to a map or a specific struct
func FromJSON(jsonStr string) map[string]interface{} {
	var result map[string]interface{}
	err := json.Unmarshal([]byte(jsonStr), &result)
	if err != nil {
		log.Printf("Error unmarshaling JSON: %v", err)
		return nil
	}
	return result
}

func SaveLink(title, url string) error {
	// 打开数据库
	database, err := sql.Open("sqlite", "./queue.db")
	if err != nil {
		return fmt.Errorf("无法打开数据库: %v", err)
	}
	defer database.Close()

	// 插入链接
	insertSQL := `REPLACE INTO links (title, url) VALUES (?, ?)`
	_, err = database.Exec(insertSQL, title, url)
	if err != nil {
		return fmt.Errorf("无法插入链接: %v", err)
	}

	return nil
}

func GetAllLinks() (map[string]string, error) {
	// 打开数据库
	database, err := sql.Open("sqlite", "./queue.db")
	if err != nil {
		return nil, fmt.Errorf("无法打开数据库: %v", err)
	}
	defer database.Close()

	links := make(map[string]string)

	querySQL := `SELECT title,url FROM links`
	rows, err := database.Query(querySQL)
	if err != nil {
		return nil, fmt.Errorf("无法查询链接: %v", err)
	}
	defer rows.Close()

	for rows.Next() {
		var title, url string
		err = rows.Scan(&title, &url)
		if err != nil {
			return nil, fmt.Errorf("无法扫描链接: %v", err)
		}
		links[title] = url
	}

	return links, nil
}

func GetLinks(titles []string) (map[string]string, error) {
	// 打开数据库
	database, err := sql.Open("sqlite", "./queue.db")
	if err != nil {
		return nil, fmt.Errorf("无法打开数据库: %v", err)
	}
	defer database.Close()

	links := make(map[string]string)

	for _, title := range titles {
		var url, tt string
		querySQL := `SELECT url,title FROM links WHERE title = ?`
		err = database.QueryRow(querySQL, title).Scan(&url, &tt)
		if err != nil {
			continue
		}
		links[tt] = url
	}

	return links, nil
}

func GetLink(title string) (string, error) {
	// 打开数据库
	database, err := sql.Open("sqlite", "./queue.db")
	if err != nil {
		return "", fmt.Errorf("无法打开数据库: %v", err)
	}
	defer database.Close()

	var url string
	querySQL := `SELECT url FROM links WHERE title = ?`
	err = database.QueryRow(querySQL, title).Scan(&url)
	if err != nil {
		return "", fmt.Errorf("无法查询链接: %v", err)
	}

	return url, nil
}

func DeleteLink(title string) error {
	// 打开数据库
	database, err := sql.Open("sqlite", "./queue.db")
	if err != nil {
		return fmt.Errorf("无法打开数据库: %v", err)
	}
	defer database.Close()

	// 删除链接
	deleteSQL := `DELETE FROM links WHERE title = ?`
	_, err = database.Exec(deleteSQL, title)
	if err != nil {
		return fmt.Errorf("无法删除链接: %v", err)
	}

	return nil
}

// CheckStaleMessages loads and processes messages that have been in the queue for more than 30 minutes
func CheckStaleMessages(LarkMessageChannel *ChannelQueue) error {
    // 打开数据库
    database, err := sql.Open("sqlite", "./queue.db")
    if err != nil {
        return fmt.Errorf("无法打开数据库: %v", err)
    }
    defer database.Close()

    // 查询超过30分钟的消息
    querySQL := `
        SELECT msgid, chatid, created_at, chat_type, sender, content, event 
        FROM lark_messages 
        WHERE datetime(created_at) <= datetime('now', '-30 minutes')
    `
    rows, err := database.Query(querySQL)
    if err != nil {
        return fmt.Errorf("无法查询过期消息: %v", err)
    }
    defer rows.Close()

    count := 0
    for rows.Next() {
        var msg lark.Message
        var event string
        err = rows.Scan(&msg.ID, &msg.ChatID, &msg.ReceivedTime, &msg.ChatType, &msg.SenderId, &msg.Content, &event)
        if err != nil {
            return fmt.Errorf("无法扫描消息: %v", err)
        }

        err := json.Unmarshal([]byte(event), &msg.Event)
        if err != nil {
            log.Printf("Error unmarshaling JSON: %v", err)
            continue
        }

        // 将消息重新加入通道
        LarkMessageChannel.AddMessage(msg)
        count++
    }

    if count > 0 {
        log.Printf("已重新加载 %d 条超时消息到队列", count)
    }

    return nil
}
