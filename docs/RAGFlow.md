

# 本机环境

<http://127.0.0.1:8081>

本机配置账号
ghj1976@hotmail.com
760519

大模型用的通义千问
下面地址左下角的密钥管理可以看到密钥
<https://bailian.console.aliyun.com/>


## 更新到最新版本镜像
* 更新 docker 最新版本
* 从 <https://github.com/infiniflow/ragflow> 拉取最新代码
* 使用 `docker compose -f docker-compose.yml up -d` 升级镜像到最新版本


升级步骤文档
<https://github.com/infiniflow/ragflow/blob/main/docs/guides/upgrade_ragflow.mdx>

各节点服务器健康检查
<http://127.0.0.1:8081/v1/system/healthz>



## 本地配置修改

`D:\github\ragflow\docker\.env` 修改

``` yaml
SVR_WEB_HTTP_PORT=80
SVR_WEB_HTTP_PORT=8081
```




## 常用命令
重启 
``` bash

# 恢复之前的服务状态
# 启动你上次使用 docker compose up 命令启动的所有服务。
cd /Users/admin03/mycodes/ragflow/docker
wsl
cd mycodes/ragflow/docker

# 只想停止服务而不丢失数据
docker compose stop


docker compose -f docker-compose.yml pull
# 新版本发布后，重新构建容器
docker compose -f docker-compose.yml up -d

docker compose start

```


# 云测试环境



<https://demo.ragflow.io>

API 服务器
<https://demo.ragflow.io>
这个测试环境报 405 Not Allowed 


HTTP协议API： 
<https://ragflow.io/docs/dev/http_api_reference>

# 办公网环境

<http://10.32.37.27/>

项目路径在：`/opt/ragflow-0.19/docker`



# 进入我本机部署的RAGFlow具体容器

``` bash
cd /Users/fengbang/mycodes/ragflow/docker
cd mycodes/ragflow/docker


# 找到具体容器名
docker compose ps

# 进入具体容器
docker exec -it ragflow-server bash


# 容器中
apt install lrzsz



```

# 进入公司网络环境的RAGFlow环境

``` bash

# 默认 opt 账号，切换 root 账号
sudo su -



docker ps
# 找到 f498fd377654   infiniflow/ragflow:v0.18.0-slim 这台

# 进入 RAGFlow 部署的docker容器内
docker exec -it f498fd377654 /bin/bash




# 测试阿里云的嵌入模型
curl --location 'https://dashscope.aliyuncs.com/compatible-mode/v1/embeddings' --header "Authorization: Bearer sk-**" --header 'Content-Type: application/json' --data '{
    "model": "text-embedding-v3",
    "input": "风急天高猿啸哀，渚清沙白鸟飞回，无边落木萧萧下，不尽长江滚滚来",
    "dimension": "1024",
    "encoding_format": "float"
}'

# 修改完文件后，需要重启docker容器
docker restart f498fd377654

```