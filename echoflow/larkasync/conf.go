package larkasync

import (
	"echoflow/larkasync/lark"
	"echoflow/larkasync/ragflow"
	"log"
	"os"

	toml "github.com/pelletier/go-toml/v2"
)

func LoadConfig() (lark *lark.RobotConfig, ragflow *ragflow.EnvConfig, global *GlobalConfig) {
	config := &Config{}

	data, err := os.ReadFile("./conf/larkasync.toml")
	if err != nil {
		log.Fatalf("读取配置文件失败: %v", err)
		os.Exit(-1)
		return nil, nil, nil
	}

	err = toml.Unmarshal(data, &config)
	if err != nil {
		log.Fatalf("解析配置文件失败: %v", err)
		os.Exit(-1)
		return nil, nil, nil
	}

	larkConfig, ok := config.LarkRobot[config.Global.ActiveLarkRobot]
	if ok {
		lark = &larkConfig
	} else {
		log.Fatalf("未找到指定的飞书机器人配置: %s", config.Global.ActiveLarkRobot)
		os.Exit(-1)
		return nil, nil, &config.Global
	}
	ragflowConfig, ok := config.RAGFlowEnv[config.Global.ActiveRAGFlowEnv]
	if ok {
		ragflow = &ragflowConfig
	} else {
		log.Fatalf("未找到指定的 RAGFlow 环境配置: %s", config.Global.ActiveRAGFlowEnv)
		os.Exit(-1)
		return nil, nil, &config.Global
	}

	return lark, ragflow, &config.Global
}

// GlobalConfig 定义全局配置
type GlobalConfig struct {
	ActiveLarkRobot  string `toml:"ActiveLarkRobot"`
	ActiveRAGFlowEnv string `toml:"ActiveRAGFlow"`
	LogDir           string `toml:"LogDir"`
}

// Config 包含所有的配置信息
type Config struct {
	LarkRobot  map[string]lark.RobotConfig  `toml:"lark"`
	RAGFlowEnv map[string]ragflow.EnvConfig `toml:"ragflow"`
	Global     GlobalConfig                 `toml:"global"`
}
