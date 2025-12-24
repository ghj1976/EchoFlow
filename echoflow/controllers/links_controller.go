package controllers

import (
	"echoflow/larkasync"
	"encoding/json"
	"strings"

	"github.com/beego/beego/v2/core/logs"
	"github.com/beego/beego/v2/server/web"
)

const AUTH_TOKEN = "echolark-2025" // 简单的固定token

type LinksController struct {
	web.Controller
}

type LinkRequest struct {
	Links map[string]string `json:"links"`
	Token string            `json:"token"`
}

// 验证token的辅助函数
func (c *LinksController) validateToken(token string) bool {
	return token == AUTH_TOKEN
}

func (c *LinksController) Put() {
	logs.Info("Put method called")
	logs.Info(string(c.Ctx.Input.RequestBody))

	// 解析请求体
	var req LinkRequest
	if err := json.Unmarshal(c.Ctx.Input.RequestBody, &req); err != nil {
		c.Data["json"] = map[string]any{
			"code":    400,
			"message": "Invalid request format",
		}
		c.ServeJSON()
		return
	}

	// 验证token
	if !c.validateToken(req.Token) {
		c.Data["json"] = map[string]any{
			"code":    401,
			"message": "Invalid token",
		}
		c.ServeJSON()
		return
	}

	count := 0
	for title, url := range req.Links {
		// Trim spaces from both title and url
		trimmedTitle := strings.TrimSpace(title)
		trimmedURL := strings.TrimSpace(url)

		if trimmedTitle == "" || trimmedURL == "" {
			continue
		}

		err := larkasync.SaveLink(trimmedTitle, trimmedURL)
		if err != nil {
			continue
		}

		count++
	}

	c.Data["json"] = map[string]any{
		"code":    0,
		"message": "Links saved successfully",
		"count":   count,
	}
	c.ServeJSON()
}

func (c *LinksController) Delete() {
	logs.Info("Delete method called")
	logs.Info(string(c.Ctx.Input.RequestBody))
	var req LinkRequest
	if err := json.Unmarshal(c.Ctx.Input.RequestBody, &req); err != nil {
		c.Data["json"] = map[string]any{
			"code":    400,
			"message": "Invalid request format",
		}
		c.ServeJSON()
		return
	}

	// 验证token
	if !c.validateToken(req.Token) {
		c.Data["json"] = map[string]any{
			"code":    401,
			"message": "Invalid token",
		}
		c.ServeJSON()
		return
	}

	count := 0
	for title := range req.Links {
		// Trim spaces from both title and url
		trimmedTitle := strings.TrimSpace(title)

		if trimmedTitle == "" {
			continue
		}

		err := larkasync.DeleteLink(trimmedTitle)
		if err != nil {
			continue
		}

		count++
	}

	c.Data["json"] = map[string]any{
		"code":    200,
		"message": "Links deleted successfully",
		"count":   len(req.Links),
	}
	c.ServeJSON()
}

func (c *LinksController) Get() {
	c.Data["json"] = map[string]any{
		"code":    501,
		"message": "只支持PUT、DELETE请求",
	}
	c.ServeJSON()
}
