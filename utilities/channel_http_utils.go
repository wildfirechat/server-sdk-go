package utilities

import (
	"bytes"
	"crypto/sha1"
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"strconv"
	"time"

	"github.com/wildfirechat/server-sdk-go/pojos"
)

const (
	channelNonceMaxRange = 1000000
)

// ChannelHttpUtils 频道 HTTP 工具类
type ChannelHttpUtils struct {
	imUrl      string
	channelId  string
	secret     string
	client     *http.Client
}

// NewChannelHttpUtils 创建频道 HTTP 工具实例
func NewChannelHttpUtils(imUrl, channelId, secret string) *ChannelHttpUtils {
	return &ChannelHttpUtils{
		imUrl:     imUrl,
		channelId: channelId,
		secret:    secret,
		client:    &http.Client{Timeout: 30 * time.Second},
	}
}

// GetChannelId 获取频道ID
func (c *ChannelHttpUtils) GetChannelId() string {
	return c.channelId
}

// GetChannelSecret 获取频道密钥
func (c *ChannelHttpUtils) GetChannelSecret() string {
	return c.secret
}

// Close 关闭客户端
func (c *ChannelHttpUtils) Close() error {
	c.client.CloseIdleConnections()
	return nil
}

// GetApplicationSignature 获取应用签名
func (c *ChannelHttpUtils) GetApplicationSignature() *pojos.OutputApplicationConfigData {
	nonce := rand.Intn(100000) + 3
	timestamp := time.Now().Unix()

	str := fmt.Sprintf("%d|%s|%d|%s", nonce, c.channelId, timestamp, c.secret)
	sign := sha1Sum(str)

	configData := &pojos.OutputApplicationConfigData{
		AppId:     c.channelId,
		AppType:   2, // ApplicationType_Channel
		Timestamp: timestamp,
		NonceStr:  fmt.Sprintf("%d", nonce),
		Signature: sign,
	}
	return configData
}

// HttpJsonPost 发送 JSON POST 请求
func (c *ChannelHttpUtils) HttpJsonPost(path string, data interface{}) (*IMResult, error) {
	url := c.imUrl + path

	var body []byte
	var err error
	if data != nil {
		body, err = json.Marshal(data)
		if err != nil {
			return nil, fmt.Errorf("marshal request failed: %v", err)
		}
	}

	req, err := http.NewRequest("POST", url, bytes.NewBuffer(body))
	if err != nil {
		return nil, fmt.Errorf("create request failed: %v", err)
	}

	req.Header.Set("Content-Type", "application/json")

	// 生成签名
	timestamp := time.Now().UnixMilli()
	nonce := rand.Intn(channelNonceMaxRange) + 1
	signStr := fmt.Sprintf("%d|%s|%d", nonce, c.secret, timestamp)
	sign := fmt.Sprintf("%x", sha1.Sum([]byte(signStr)))

	req.Header.Set("cid", c.channelId)
	req.Header.Set("nonce", strconv.FormatInt(int64(nonce), 10))
	req.Header.Set("timestamp", strconv.FormatInt(timestamp, 10))
	req.Header.Set("sign", sign)

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("HTTP request failed: %v", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response failed: %v", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP request failed, status code: %d, response: %s", resp.StatusCode, string(respBody))
	}

	var result IMResult
	decoder := json.NewDecoder(bytes.NewReader(respBody))
	decoder.UseNumber()
	if err := decoder.Decode(&result); err != nil {
		return nil, fmt.Errorf("decode response failed: %v", err)
	}

	return &result, nil
}

