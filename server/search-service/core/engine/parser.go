package engine

import (
	"campusmart/search-service/core/global"
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v2"
)

// resolveConfigFile 按标准服务布局查找引擎配置
// （conf/config.yaml，或 bootstrap.sh 把配置拷进 output/ 后的 $KITEX_CONF_DIR），
// 都找不到就回退到历史位置 ./config.yaml。
func resolveConfigFile() string {
	if p := os.Getenv("SEARCH_CONFIG_FILE"); p != "" {
		return p
	}
	candidates := []string{"conf/config.yaml", "config.yaml"}
	if dir := os.Getenv("KITEX_CONF_DIR"); dir != "" {
		candidates = append([]string{filepath.Join(dir, "config.yaml")}, candidates...)
	}
	for _, p := range candidates {
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}
	return "config.yaml"
}

func Parse() *global.Config {
	configFile := resolveConfigFile()

	// 检查配置文件是否存在
	if _, err := os.Stat(configFile); err != nil {
		if os.IsNotExist(err) {
			fmt.Printf("配置文件 %s 不存在，使用默认配置\n", configFile)
			return global.GetDefaultConfig()
		}
	}

	// 读取配置文件
	file, err := os.ReadFile(configFile)
	if err != nil {
		fmt.Printf("读取配置文件失败: %v\n", err)
		return global.GetDefaultConfig()
	}

	// 解析 YAML
	config := global.GetDefaultConfig()
	err = yaml.Unmarshal(file, config)
	if err != nil {
		fmt.Printf("解析配置文件失败: %v\n", err)
		return global.GetDefaultConfig()
	}

	return config
}
