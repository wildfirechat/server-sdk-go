package wfc

import (
	"time"

	"github.com/wildfirechat/server-sdk-go/utilities"
)

// AdminConfig 管理员配置类
type AdminConfig struct{}

// InitAdmin 初始化管理员配置
// 在使用任何Admin功能之前，必须先调用此方法进行初始化
//
// 参数:
//   - url: IM服务器地址，例如: http://your-im-server.com:18080
//   - secret: 管理员密钥，在服务器配置中设置
func InitAdmin(url, secret string) {
	utilities.GetAdminHttpUtils().Init(url, secret)
}

// InitAdminWithTimeout 初始化管理员配置（带超时设置）
//
// 参数:
//   - url: IM服务器地址
//   - secret: 管理员密钥
//   - timeout: HTTP请求超时时间
func InitAdminWithTimeout(url, secret string, timeout time.Duration) {
	utilities.GetAdminHttpUtils().InitWithTimeout(url, secret, timeout)
}
