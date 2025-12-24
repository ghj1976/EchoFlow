package routers

import (
	"echoflow/controllers"

	"github.com/beego/beego/v2/server/web"
)

func init() {
	web.Router("/", &controllers.MainController{})
	web.Router("/api/stats", &controllers.StatsController{})
	web.Router("/stats", &controllers.StatsController{}, "get:StatsPage")
	web.Router("/api/link", &controllers.LinksController{})
	web.Router("/api/link", &controllers.LinksController{}, "put:Put;delete:Delete")
	web.Router("/links", &controllers.LinkManageController{}, "get:Get;post:Post;delete:Delete")

}
