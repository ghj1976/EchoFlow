package main

import (
	"echoflow/larkasync"
	_ "echoflow/routers"
	"echoflow/utils"

	"github.com/beego/beego/v2/server/web"
)

func main() {
	go larkasync.ConnLark()
	web.Run()

}

func init() {
	// 注册自定义模板函数
	utils.RegisterTemplateFuncs()
}
