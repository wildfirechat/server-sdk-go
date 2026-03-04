package utilities

import (
	"bytes"
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/wildfirechat/server-sdk-go/common"
)

const (
	defaultConnectTimeout           = 15 * time.Second
	defaultConnectionRequestTimeout = 3 * time.Second
	defaultSocketTimeout            = 15 * time.Second
	maxRetries                      = 3
	nonceMaxRange                   = 1000000
)

// IMResult 通用的结果结构
type IMResult struct {
	Code   int         `json:"code"`
	Msg    string      `json:"msg"`
	Result interface{} `json:"result"`
}

// GetErrorCode 获取错误码枚举
func (r *IMResult) GetErrorCode() common.ErrorCode {
	return common.FromCode(r.Code)
}

// IsSuccess 检查是否成功
func (r *IMResult) IsSuccess() bool {
	return r.Code == 0
}

// AdminHttpUtils 管理员HTTP工具类
type AdminHttpUtils struct {
	adminUrl    string
	adminSecret string
	client      *http.Client
	mutex       sync.RWMutex
}

var (
	instance *AdminHttpUtils
	once     sync.Once
)

// GetAdminHttpUtils 获取单例实例
func GetAdminHttpUtils() *AdminHttpUtils {
	once.Do(func() {
		instance = &AdminHttpUtils{}
	})
	return instance
}

// Init 初始化HTTP客户端和配置
func (a *AdminHttpUtils) Init(url, secret string) {
	a.InitWithTimeout(url, secret, defaultSocketTimeout)
}

// InitWithTimeout 初始化HTTP客户端和配置（带超时设置）
func (a *AdminHttpUtils) InitWithTimeout(url, secret string, timeout time.Duration) {
	a.mutex.Lock()
	defer a.mutex.Unlock()

	if url == "" || secret == "" {
		panic("IM服务地址或密钥不能为空")
	}

	a.adminUrl = strings.TrimSpace(url)
	a.adminSecret = strings.TrimSpace(secret)
	a.client = &http.Client{
		Timeout: timeout,
	}
}

// validateInitStatus 校验初始化状态
func (a *AdminHttpUtils) validateInitStatus() {
	a.mutex.RLock()
	defer a.mutex.RUnlock()

	if a.adminUrl == "" || a.adminSecret == "" || a.client == nil {
		panic("野火IM Server SDK未初始化，请调用AdminConfig.InitAdmin(AdminUrl, AdminSecret)完成初始化")
	}
}

// HttpGet HTTP GET请求
func (a *AdminHttpUtils) HttpGet(path string) (*IMResult, error) {
	a.validateInitStatus()

	if path == "" {
		return nil, fmt.Errorf("请求路径不能为空")
	}

	a.mutex.RLock()
	url := a.adminUrl + path
	a.mutex.RUnlock()

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("创建请求失败: %v", err)
	}

	return a.executeRequest(req, nil)
}

// HttpJsonPost HTTP JSON POST请求
func (a *AdminHttpUtils) HttpJsonPost(path string, data interface{}) (*IMResult, error) {
	a.validateInitStatus()

	if path == "" {
		return nil, fmt.Errorf("请求路径不能为空")
	}

	a.mutex.RLock()
	url := a.adminUrl + path
	secret := a.adminSecret
	a.mutex.RUnlock()

	// 生成签名
	nonce := rand.Intn(nonceMaxRange) + 1
	timestamp := time.Now().UnixMilli()
	signStr := fmt.Sprintf("%d|%s|%d", nonce, secret, timestamp)
	sign := sha1Sum(signStr)

	// 序列化请求体
	var body []byte
	if data != nil {
		var err error
		body, err = json.Marshal(data)
		if err != nil {
			return nil, fmt.Errorf("序列化请求体失败: %v", err)
		}
	}

	req, err := http.NewRequest("POST", url, bytes.NewBuffer(body))
	if err != nil {
		return nil, fmt.Errorf("创建请求失败: %v", err)
	}

	// 设置请求头
	req.Header.Set("Content-Type", "application/json; charset=utf-8")
	req.Header.Set("Connection", "Keep-Alive")
	req.Header.Set("nonce", fmt.Sprintf("%d", nonce))
	req.Header.Set("timestamp", fmt.Sprintf("%d", timestamp))
	req.Header.Set("sign", sign)

	return a.executeRequest(req, body)
}

// executeRequest 执行HTTP请求并处理响应
func (a *AdminHttpUtils) executeRequest(req *http.Request, body []byte) (*IMResult, error) {
	a.mutex.RLock()
	client := a.client
	adminUrl := a.adminUrl
	adminSecret := a.adminSecret
	a.mutex.RUnlock()

	// 执行请求（带重试）
	var resp *http.Response
	var err error
	for i := 0; i < maxRetries; i++ {
		resp, err = client.Do(req)
		if err == nil {
			break
		}
		time.Sleep(time.Duration(i+1) * 100 * time.Millisecond)
	}
	if err != nil {
		return nil, fmt.Errorf("HTTP请求失败: %v", err)
	}
	defer resp.Body.Close()

	// 读取响应体
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("读取响应失败: %v", err)
	}

	// 检查状态码
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP请求失败，状态码: %d, 响应: %s", resp.StatusCode, truncateLogContent(string(respBody)))
	}

	// 解析响应 (使用Decoder的UseNumber()避免float64精度丢失)
	var result IMResult
	decoder := json.NewDecoder(bytes.NewReader(respBody))
	decoder.UseNumber()
	if err := decoder.Decode(&result); err != nil {
		return nil, fmt.Errorf("解析响应失败: %v", err)
	}

	// 检查错误码
	if result.GetErrorCode() == common.ERROR_CODE_AUTH_FAILURE {
		return nil, fmt.Errorf("鉴权失败，请检查IM服务地址(%s)或密钥(%s)配置", adminUrl, maskSecret(adminSecret))
	} else if result.GetErrorCode() == common.ERROR_CODE_SIGN_EXPIRED {
		return nil, fmt.Errorf("签名过期，请确保当前服务与IM服务(%s)时间同步", adminUrl)
	}

	return &result, nil
}

// sha1Sum 计算SHA1哈希
func sha1Sum(s string) string {
	h := sha1.New()
	h.Write([]byte(s))
	return hex.EncodeToString(h.Sum(nil))
}

// truncateLogContent 截断超长日志内容
func truncateLogContent(content string) string {
	if len(content) > 1024 {
		return content[:1024] + "..."
	}
	return content
}

// maskSecret 掩码处理密钥
func maskSecret(secret string) string {
	if len(secret) <= 4 {
		return "******"
	}
	return secret[:2] + "******" + secret[len(secret)-2:]
}

// IsNullOrEmpty 检查字符串是否为空
func IsNullOrEmpty(s string) bool {
	return s == "" || strings.TrimSpace(s) == ""
}
