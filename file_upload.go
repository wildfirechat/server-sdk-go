package wfc

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/wildfirechat/server-sdk-go/pojos"
	"github.com/wildfirechat/server-sdk-go/utilities"
)

// filepathBase 获取文件路径中的文件名
func filepathBase(filePath string) string {
	return filepath.Base(filePath)
}

// osReadFile 读取文件内容
func osReadFile(filePath string) ([]byte, error) {
	return os.ReadFile(filePath)
}

// 消息媒体类型常量，参考 ProtoConstants.MessageMediaType
const (
	MessageMediaTypeFile = 4 // 文件
)

// getContentTypeByFileName 根据文件名获取Content-Type，如果无法识别则返回 "application/octet-stream"
func getContentTypeByFileName(fileName string) string {
	if fileName == "" {
		return "application/octet-stream"
	}

	lowerName := strings.ToLower(fileName)
	switch {
	case strings.HasSuffix(lowerName, ".jpg") || strings.HasSuffix(lowerName, ".jpeg"):
		return "image/jpeg"
	case strings.HasSuffix(lowerName, ".png"):
		return "image/png"
	case strings.HasSuffix(lowerName, ".gif"):
		return "image/gif"
	case strings.HasSuffix(lowerName, ".bmp"):
		return "image/bmp"
	case strings.HasSuffix(lowerName, ".webp"):
		return "image/webp"
	case strings.HasSuffix(lowerName, ".mp4"):
		return "video/mp4"
	case strings.HasSuffix(lowerName, ".mov"):
		return "video/quicktime"
	case strings.HasSuffix(lowerName, ".avi"):
		return "video/x-msvideo"
	case strings.HasSuffix(lowerName, ".mp3"):
		return "audio/mpeg"
	case strings.HasSuffix(lowerName, ".wav"):
		return "audio/wav"
	case strings.HasSuffix(lowerName, ".pdf"):
		return "application/pdf"
	case strings.HasSuffix(lowerName, ".doc"):
		return "application/msword"
	case strings.HasSuffix(lowerName, ".docx"):
		return "application/vnd.openxmlformats-officedocument.wordprocessingml.document"
	case strings.HasSuffix(lowerName, ".xls"):
		return "application/vnd.ms-excel"
	case strings.HasSuffix(lowerName, ".xlsx"):
		return "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"
	case strings.HasSuffix(lowerName, ".ppt"):
		return "application/vnd.ms-powerpoint"
	case strings.HasSuffix(lowerName, ".pptx"):
		return "application/vnd.openxmlformats-officedocument.presentationml.presentation"
	case strings.HasSuffix(lowerName, ".txt"):
		return "text/plain"
	case strings.HasSuffix(lowerName, ".html") || strings.HasSuffix(lowerName, ".htm"):
		return "text/html"
	case strings.HasSuffix(lowerName, ".json"):
		return "application/json"
	case strings.HasSuffix(lowerName, ".xml"):
		return "application/xml"
	case strings.HasSuffix(lowerName, ".zip"):
		return "application/zip"
	case strings.HasSuffix(lowerName, ".rar"):
		return "application/x-rar-compressed"
	case strings.HasSuffix(lowerName, ".7z"):
		return "application/x-7z-compressed"
	case strings.HasSuffix(lowerName, ".tar"):
		return "application/x-tar"
	case strings.HasSuffix(lowerName, ".gz"):
		return "application/gzip"
	default:
		return "application/octet-stream"
	}
}

// parsePresignedUploadUrl 解析预签名上传地址结果
func parsePresignedUploadUrl(result *utilities.IMResult) (*pojos.OutputPresignedUploadUrl, error) {
	if result == nil || result.Result == nil {
		return nil, fmt.Errorf("预签名上传地址为空")
	}
	data, err := json.Marshal(result.Result)
	if err != nil {
		return nil, fmt.Errorf("解析预签名上传地址失败: %v", err)
	}
	var presignedUrl pojos.OutputPresignedUploadUrl
	if err := json.Unmarshal(data, &presignedUrl); err != nil {
		return nil, fmt.Errorf("解析预签名上传地址失败: %v", err)
	}
	if presignedUrl.UploadUrl == "" {
		return nil, fmt.Errorf("预签名上传地址为空")
	}
	return &presignedUrl, nil
}

// doUploadFile 执行文件上传的公共流程
// 流程：先调用 getPresigned 获取预签名上传地址，然后直接上传文件内容。
// type = 1（七牛云）时使用 POST + multipart/form-data 表单上传；其他类型使用 PUT + 二进制流上传。
func doUploadFile(data []byte, fileName string, mediaType int, contentType string,
	getPresigned func(fileName string, mediaType int, contentType string) (*utilities.IMResult, error)) (*utilities.IMResult, error) {

	if data == nil || len(data) == 0 {
		return nil, fmt.Errorf("文件内容不能为空")
	}

	// 如果未指定Content-Type，根据文件名自动获取
	if contentType == "" {
		contentType = getContentTypeByFileName(fileName)
	}

	// 1. 获取预签名上传地址
	presignedResult, err := getPresigned(fileName, mediaType, contentType)
	if err != nil {
		return nil, err
	}
	if !presignedResult.IsSuccess() {
		// 预签名地址获取失败，返回原始错误信息
		return &utilities.IMResult{Code: presignedResult.Code, Msg: presignedResult.Msg}, nil
	}

	presignedUrl, err := parsePresignedUploadUrl(presignedResult)
	if err != nil {
		return nil, err
	}

	// 2. 根据服务器类型选择上传方式
	if presignedUrl.Type == 1 {
		// 七牛云：使用 POST + multipart/form-data 表单上传
		err = uploadToQiniu(presignedUrl, data, fileName, contentType)
	} else {
		// 其他（阿里云、Minio、腾讯云、华为云、AWS S3等）：使用 PUT 上传
		err = uploadToOther(presignedUrl, data, contentType)
	}
	if err != nil {
		return nil, err
	}

	return &utilities.IMResult{Code: 0, Msg: "success", Result: presignedUrl.DownloadUrl}, nil
}

// uploadToQiniu 上传到七牛云（type = 1），使用 POST + multipart/form-data 表单格式
// 七牛云上传地址格式为 "https://host?token?key"
func uploadToQiniu(presignedUrl *pojos.OutputPresignedUploadUrl, data []byte, fileName, contentType string) error {
	uploadUrl := presignedUrl.UploadUrl
	tokenStart := strings.Index(uploadUrl, "?")
	keyStart := strings.Index(uploadUrl[tokenStart+1:], "?")
	if tokenStart == -1 || keyStart == -1 {
		return fmt.Errorf("七牛云上传地址格式错误")
	}
	keyStart = keyStart + tokenStart + 1
	baseUrl := uploadUrl[:tokenStart]
	token := uploadUrl[tokenStart+1 : keyStart]
	key := uploadUrl[keyStart+1:]

	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	_ = writer.WriteField("token", token)
	_ = writer.WriteField("key", key)
	fileWriter, err := writer.CreateFormFile("file", fileName)
	if err != nil {
		return fmt.Errorf("创建文件表单失败: %v", err)
	}
	if _, err = fileWriter.Write(data); err != nil {
		return fmt.Errorf("写入文件内容失败: %v", err)
	}
	_ = writer.Close()

	req, err := http.NewRequest("POST", baseUrl, &body)
	if err != nil {
		return fmt.Errorf("创建上传请求失败: %v", err)
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("文件上传到七牛云失败: %v", err)
	}
	defer resp.Body.Close()
	if resp.Body != nil {
		_, _ = io.Copy(io.Discard, resp.Body)
	}

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		return fmt.Errorf("文件上传到七牛云失败，HTTP状态码: %d", resp.StatusCode)
	}
	return nil
}

// uploadToOther 上传到其他对象存储（type != 1），使用 PUT + 二进制流
func uploadToOther(presignedUrl *pojos.OutputPresignedUploadUrl, data []byte, contentType string) error {
	req, err := http.NewRequest("PUT", presignedUrl.UploadUrl, bytes.NewBuffer(data))
	if err != nil {
		return fmt.Errorf("创建上传请求失败: %v", err)
	}
	req.Header.Set("Content-Type", contentType)

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("文件上传失败: %v", err)
	}
	defer resp.Body.Close()
	if resp.Body != nil {
		_, _ = io.Copy(io.Discard, resp.Body)
	}

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		return fmt.Errorf("文件上传失败，HTTP状态码: %d", resp.StatusCode)
	}
	return nil
}
