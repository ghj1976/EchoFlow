# 功能

通过飞书机器人面向公司员工的提供各种ai服务的入口服务。


项目名称 EchoFlow 介绍：

* Echo（回声）隐喻即时响应与服务共鸣
* Flow 流程，目前只做了跟飞书（Lark）机器人打通 

寓意信息与智能在不同平台间无缝流转。

这个项目目前只是飞书机器人跟RAGFlow打通的系统，

未来不仅仅做基于知识库的问答，还要做agent的任务。


# 关键依赖说明

* 依赖飞书SDK，以及访问飞书的外网权限
* 使用了 SQLite 数据库做队列和历史记录
* 通过 Beego 暴露了网址，方便管理链接和统计 <http://localhost:8080/> 
* 运行配置看 conf 目录下的 larkasync.toml 文件


管理功能：

* [调用统计](http://localhost:8080/stats)
* [链接管理](http://localhost:8080/links)


架构

``` mermaid
graph TD;
    user
    helpdesk[飞书机器人helpdesk]
    user --询问--> helpdesk
    manage[统计/链接管理功能] --> EchoLark
    helpdesk --> EchoLark
    EchoLark --> DB[Sqlite  Link/Queue]
    EchoLark --> RAGFlow
    RAGFlow --> Qwen
    RAGFlow --> ES[ES 向量数据库]
```