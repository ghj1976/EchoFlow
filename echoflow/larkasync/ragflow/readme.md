

# 每次对话的Session
* Session是RAGFlow中与聊天助手或代理进行对话的必要组件。
* 系统支持通过user_id参数来区分不同用户的session。
* 没有强制要求session的创建频率（如每天一个），而是可以根据需要创建和管理。
* 代码中没有明确指出session的过期机制，这表明session可能会长期保存，直到被显式删除。

