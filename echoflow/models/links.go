package models

import (
	"database/sql"
	"fmt"

	_ "modernc.org/sqlite"
)

// 分页获得
func GetLinks(currPage, pageSize int) (map[string]string, int, error) {
	links := make(map[string]string)

	// 打开数据库
	database, err := sql.Open("sqlite", "./queue.db")
	if err != nil {
		return links, 0, fmt.Errorf("无法打开数据库: %v", err)
	}
	defer database.Close()

	queryCountSQL := `SELECT COUNT(*) FROM links`
	var total int
	err = database.QueryRow(queryCountSQL).Scan(&total)
	if err != nil {
		return links, total, fmt.Errorf("无法查询链接总数: %v", err)
	}

	querySQL := `SELECT title,url FROM links order by title limit ?, ?`
	// 计算偏移量
	offset := (currPage - 1) * pageSize
	// 执行查询
	stmt, err := database.Prepare(querySQL)
	if err != nil {
		return links, total, fmt.Errorf("无法准备查询: %v", err)
	}
	defer stmt.Close()
	// 执行查询
	rows, err := stmt.Query(offset, pageSize)
	if err != nil {
		return links, total, fmt.Errorf("无法查询链接: %v", err)
	}
	defer rows.Close()

	for rows.Next() {
		var title, url string
		err = rows.Scan(&title, &url)
		if err != nil {
			return links, total, fmt.Errorf("无法扫描链接: %v", err)
		}
		links[title] = url
	}

	return links, total, nil
}
