package utilities

import (
	"bytes"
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

// RobotHttpUtils 机器人HTTP工具类
type RobotHttpUtils struct {
	robotUrl    string
	robotId     string
	robotSecret string
	client      *http.Client
	mutex       sync.RWMutex
}

// NewRobotHttpUtils 创建机器人HTTP工具实例
func NewRobotHttpUtils(url, robotId, robotSecret string) *RobotHttpUtils {
	return &RobotHttpUtils{
		robotUrl:    strings.TrimSpace(url),
		robotId:     robotId,
		robotSecret: robotSecret,
		client: &http.Client{
			Timeout: defaultSocketTimeout,
		},
	}
}

// GetRobotId 获取机器人ID
func (r *RobotHttpUtils) GetRobotId() string {
	r.mutex.RLock()
	defer r.mutex.RUnlock()
	return r.robotId
}

// GetRobotSecret 获取机器人密钥
func (r *RobotHttpUtils) GetRobotSecret() string {
	r.mutex.RLock()
	defer r.mutex.RUnlock()
	return r.robotSecret
}

// HttpJsonPost HTTP JSON POST请求
func (r *RobotHttpUtils) HttpJsonPost(path string, data interface{}) (*IMResult, error) {
	if path == "" {
		return nil, fmt.Errorf("请求路径不能为空")
	}

	r.mutex.RLock()
	url := r.robotUrl + path
	robotId := r.robotId
	robotSecret := r.robotSecret
	r.mutex.RUnlock()

	// 生成签名 (格式: nonce|robotSecret|timestamp)
	nonce := rand.Intn(nonceMaxRange) + 3
	timestamp := time.Now().UnixMilli()
	signStr := fmt.Sprintf("%d|%s|%d", nonce, robotSecret, timestamp)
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
	req.Header.Set("rid", robotId)

	return r.executeRequest(req)
}

// executeRequest 执行HTTP请求并处理响应
func (r *RobotHttpUtils) executeRequest(req *http.Request) (*IMResult, error) {
	r.mutex.RLock()
	client := r.client
	r.mutex.RUnlock()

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
		return nil, fmt.Errorf("鉴权失败，请检查机器人ID或密钥配置")
	} else if result.GetErrorCode() == common.ERROR_CODE_SIGN_EXPIRED {
		return nil, fmt.Errorf("签名过期，请确保当前服务与IM服务时间同步")
	}

	return &result, nil
}

// Close 关闭HTTP客户端
func (r *RobotHttpUtils) Close() {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	if r.client != nil {
		r.client.CloseIdleConnections()
	}
}
