# 选用的LLM

需要有三类LLM的API：


* 文本生成LLM，用于对话生成，目前开源界最好的是QWen3， 我们自己在华为云上部署的 千问 32B的模型是QWen2的。

* 嵌入LLM模型，用于生成知识库分块的向量， 比如阿里的text-embedding-v3 这样的

* Rerank排序模型，用于对查询时的知识库分块做排序，召回，典型的比如阿里云的 gte-rerank 这样的


## Tongyi-Qianwen 系列

登录 <https://bailian.console.aliyun.com/>

在左下角找到 API Key 按钮，按照后续界面操作即可获取你的第一个 API Key。

<https://bailian.console.aliyun.com/?tab=model#/model-market>


以 qwen-plus-latest 为例：
https://bailian.console.aliyun.com/?tab=model#/model-market/detail/qwen-plus 
模型调用-输入：¥0.0008 / 千Token
模型调用-输出：
思考模式 0.016元 / 千Token
非思考模式  0.002元 / 千Token


嵌入模型访问地址：
<https://dashscope.aliyuncs.com/compatible-mode/v1/embeddings>



## Tencent Cloud

<https://cloud.tencent.com/product/lke>



<https://buy.cloud.tencent.com/lkeap>
套餐： 一年之内，10W次调用，800元

### 腾讯云 DeepSeek

[腾讯云 DeepSeek OpenAI 对话接口](https://cloud.tencent.com/document/product/1772/115969)


[腾讯云 DeepSeek OpenAI 对话接口](https://cloud.tencent.com/document/product/1772/115969)

## 华为云 ModelArts Studio

<https://www.huaweicloud.com/pricing/calculator.html?tab=detail#/maas>

DeepSeek V3
输入
0.002 元/千tokens
输出
0.008 元/千tokens

配置方法：
<https://blog.csdn.net/xuukai/article/details/145871482>


## 百度云

<https://console.bce.baidu.com/qianfan/modelcenter/model/buildIn/list>


## Google gemini

目前主要用它来做图片理解

api key 地址：<https://aistudio.google.com/apikey>

需要先配置付款信息，才能使用

## openrouter

也需要先配置付款信息，才能使用
<https://openrouter.ai/docs/quickstart>


Fail to access model(google/gemini-2.5-flash-preview-05-20).Error code: 402 - {'error': {'message': 'This request requires more credits, or fewer max_tokens. You requested up to 65535 tokens, but can only afford 48000. To increase, visit https://openrouter.ai/settings/credits and upgrade to a paid account', 'code': 402, 'metadata': {'provider_name': None}}, 'user_id': 'user_2vOdsXIMEQs0kKzsTh6QM79Oev1'}


## 如果本地部署，需要部署的模型

