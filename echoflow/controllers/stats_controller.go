package controllers

import (
	"fmt"
	"time"

	"database/sql"

	"github.com/beego/beego/v2/server/web"

	_ "modernc.org/sqlite"
)

type StatsController struct {
	web.Controller
}

// 添加在StatsController中
func (c *StatsController) StatsPage() {
	c.TplName = "stats.tpl"
}

// 时间段类型
const (
	TimeRangeHourly  = "hourly"
	TimeRangeDaily   = "daily"
	TimeRangeWeekly  = "weekly"
	TimeRangeMonthly = "monthly"
)

// 统计结果结构体
type TimeRangeCount struct {
	TimeRange string `json:"time_range"`
	Count     int    `json:"count"`
}

// 获取统计数据
func (c *StatsController) Get() {
	// 获取查询参数
	startTimeStr := c.GetString("start_time")
	endTimeStr := c.GetString("end_time")
	timeRange := c.GetString("time_range", TimeRangeDaily)

	// 设置默认时间范围(最近7天)
	if startTimeStr == "" || endTimeStr == "" {
		endTime := time.Now()
		// 获取当前时间的0点0分0秒
		today := time.Now().Truncate(24 * time.Hour)
		// 获取7天前的0点0分0秒
		startTime := today.AddDate(0, 0, -7)
		startTimeStr = startTime.Format("2006-01-02 15:04:05")
		endTimeStr = endTime.Format("2006-01-02 15:04:05")
	}

	// 解析时间
	timeFormats := []string{
		"2006-01-02T15:04:05",
		"2006-01-02T15:04",
		"2006-01-02 15:04:05",
		"2006-01-02 15:04",
	}

	var startTime time.Time
	var err error
	for _, format := range timeFormats {
		startTime, err = time.ParseInLocation(format, startTimeStr, time.Local)
		if err == nil {
			break
		}
	}
	if err != nil {
		c.Data["json"] = map[string]any{"error": "Invalid start_time format"}
		c.ServeJSON()
		return
	}

	endTime, err := time.ParseInLocation("2006-01-02T15:04:05", endTimeStr, time.Local)
	if err != nil {
		c.Data["json"] = map[string]any{"error": "Invalid end_time format"}
		c.ServeJSON()
		return
	}

	// 根据时间范围查询数据
	var results []TimeRangeCount
	results, err = queryStats(timeRange, startTime, endTime)

	if err != nil {
		c.Data["json"] = map[string]any{"error": err.Error()}
		c.ServeJSON()
		return
	}

	c.Data["json"] = map[string]any{
		"start_time": startTimeStr,
		"end_time":   endTimeStr,
		"time_range": timeRange,
		"data":       results,
	}
	c.ServeJSON()
}

// 按小时统计
func queryStats(timeRange string, startTime, endTime time.Time) ([]TimeRangeCount, error) {

	// 打开数据库
	database, err := sql.Open("sqlite", "./history.db")
	if err != nil {
		return nil, fmt.Errorf("无法打开数据库: %v", err)
	}
	defer database.Close()

	var results []TimeRangeCount

	timeRangeStr := "%Y-%m-%d %H:00"
	switch timeRange {
	case TimeRangeHourly:
		// 按小时统计
		timeRangeStr = "%Y-%m-%d %H:00"
	case TimeRangeDaily:
		// 按天统计
		timeRangeStr = "%Y-%m-%d"
	case TimeRangeWeekly:
		// 按周统计
		timeRangeStr = "%Y-%W"
	case TimeRangeMonthly:
		// 按月统计
		timeRangeStr = "%Y-%m"
	default:
		return nil, fmt.Errorf("无效的时间范围")
	}

	querySQL := fmt.Sprintf(`
		SELECT COALESCE(strftime('%s', created_at,'localtime') , '') as time_range,
		       COUNT(*) as count
		FROM history_messages
		WHERE created_at BETWEEN ? AND ?
		GROUP BY time_range
		ORDER BY time_range
	`, timeRangeStr)
	fmt.Println(querySQL)
	fmt.Println(startTime)
	fmt.Println(endTime)

	rows, err := database.Query(querySQL, startTime.Format(time.RFC3339Nano), endTime.Format(time.RFC3339Nano))
	if err != nil {
		return nil, fmt.Errorf("无法查询消息: %v", err)
	}
	defer rows.Close()
	for rows.Next() {
		var result TimeRangeCount
		err = rows.Scan(&result.TimeRange, &result.Count)
		if err != nil {
			return results, fmt.Errorf("无法扫描消息: %v", err)
		}
		results = append(results, result)
	}
	return results, nil
}
