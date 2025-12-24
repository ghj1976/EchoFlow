package controllers

import (
	"echoflow/larkasync"
	"echoflow/models"
	"fmt"

	"github.com/beego/beego/v2/server/web"
)

type LinkManageController struct {
	web.Controller
}

// Get method to list all links with pagination
func (c *LinkManageController) Get() {
	page, _ := c.GetInt("page", 1)
	pageSize := 30
	links, total, err := models.GetLinks(page, pageSize)

	c.Data["links"] = links
	c.Data["page"] = page
	c.Data["pageSize"] = pageSize
	c.Data["total"] = total
	if err != nil {
		c.Data["Error"] = fmt.Sprintf("Failed to retrieve links, %v", err)
	}
	c.TplName = "link.tpl"
}

// 新增、修改、删除
func (c *LinkManageController) Post() {
	action := c.GetString("action", "")
	title := c.GetString("title", "")
	url := c.GetString("url", "")

	switch action {
	case "create", "update":
		err := larkasync.SaveLink(title, url)
		if err != nil {
			c.Data["json"] = map[string]any{"success": false, "message": err.Error()}
		} else {
			c.Data["json"] = map[string]any{"success": true}
		}

	case "delete":
		err := larkasync.DeleteLink(title)
		if err != nil {
			c.Data["json"] = map[string]any{"success": false, "message": err.Error()}
		} else {
			c.Data["json"] = map[string]any{"success": true}
		}
	default:
		c.Data["json"] = map[string]any{"success": false, "message": "Invalid action"}
	}
	c.ServeJSON()

}
