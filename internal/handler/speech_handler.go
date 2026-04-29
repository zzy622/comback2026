package handler

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"satchelcare-server/internal/config"
	"satchelcare-server/internal/pkg/response"
)

// SpeechHandler 语音服务处理器
type SpeechHandler struct {
	baiduAPIKey    string
	baiduSecretKey string
	cachedToken    string
	tokenExpire    time.Time
	tokenMutex     sync.RWMutex
}

func NewSpeechHandler(cfg *config.Config) *SpeechHandler {
	return &SpeechHandler{
		baiduAPIKey:    cfg.AI.BaiduAPIKey,
		baiduSecretKey: cfg.AI.BaiduSecretKey,
	}
}

// 获取百度 access_token（带缓存和过期）
func (h *SpeechHandler) getBaiduToken() (string, error) {
	h.tokenMutex.RLock()
	if h.cachedToken != "" && time.Now().Before(h.tokenExpire) {
		token := h.cachedToken
		h.tokenMutex.RUnlock()
		return token, nil
	}
	h.tokenMutex.RUnlock()

	h.tokenMutex.Lock()
	defer h.tokenMutex.Unlock()

	// 双重检查
	if h.cachedToken != "" && time.Now().Before(h.tokenExpire) {
		return h.cachedToken, nil
	}

	params := url.Values{}
	params.Set("grant_type", "client_credentials")
	params.Set("client_id", h.baiduAPIKey)
	params.Set("client_secret", h.baiduSecretKey)

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.PostForm("https://aip.baidubce.com/oauth/2.0/token", params)
	if err != nil {
		return "", fmt.Errorf("获取token失败: %v", err)
	}
	defer resp.Body.Close()

	var result struct {
		AccessToken string `json:"access_token"`
		ExpiresIn   int    `json:"expires_in"`
		Error       string `json:"error"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", err
	}
	if result.Error != "" {
		return "", fmt.Errorf("百度API错误: %s", result.Error)
	}

	h.cachedToken = result.AccessToken
	// 提前1天过期
	h.tokenExpire = time.Now().Add(time.Duration(result.ExpiresIn-86400) * time.Second)
	return h.cachedToken, nil
}

// ASR 语音识别代理
func (h *SpeechHandler) ASR(c *gin.Context) {
	var req struct {
		Format  string `json:"format"`
		Rate    int    `json:"rate"`
		Channel int    `json:"channel"`
		Speech  string `json:"speech"`
		Len     int    `json:"len"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}

	token, err := h.getBaiduToken()
	if err != nil {
		response.Fail(c, http.StatusInternalServerError, "语音服务暂不可用")
		return
	}

	// 构建百度 ASR 请求
	asrReq := map[string]interface{}{
		"format":  req.Format,
		"rate":    req.Rate,
		"channel": req.Channel,
		"cuid":    "satchelcare_server",
		"token":   token,
		"speech":  req.Speech,
		"len":     req.Len,
	}

	body, _ := json.Marshal(asrReq)
	
	client := &http.Client{Timeout: 15 * time.Second}
	resp, err := client.Post("https://vop.baidu.com/server_api", "application/json", bytes.NewReader(body))
	if err != nil {
		response.Fail(c, http.StatusInternalServerError, "语音识别请求失败")
		return
	}
	defer resp.Body.Close()

	var result map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		response.Fail(c, http.StatusInternalServerError, "解析响应失败")
		return
	}

	response.OK(c, result)
}

// TTS 语音合成代理
func (h *SpeechHandler) TTS(c *gin.Context) {
	text := c.Query("text")
	if text == "" {
		response.Fail(c, http.StatusBadRequest, "缺少text参数")
		return
	}

	// 限制文本长度
	if len(text) > 500 {
		text = text[:500]
	}

	token, err := h.getBaiduToken()
	if err != nil {
		response.Fail(c, http.StatusInternalServerError, "语音服务暂不可用")
		return
	}

	// 构建百度 TTS URL
	params := url.Values{}
	params.Set("tex", text)
	params.Set("tok", token)
	params.Set("cuid", "satchelcare_server")
	params.Set("ctp", "1")
	params.Set("lan", "zh")
	params.Set("spd", "5")  // 语速
	params.Set("pit", "5")  // 音调
	params.Set("vol", "10") // 音量
	params.Set("per", "4")  // 发音人（4=情感女声）
	params.Set("aue", "3")  // 音频格式（3=mp3）

	client := &http.Client{Timeout: 15 * time.Second}
	resp, err := client.Get("https://tsn.baidu.com/text2audio?" + params.Encode())
	if err != nil {
		response.Fail(c, http.StatusInternalServerError, "语音合成请求失败")
		return
	}
	defer resp.Body.Close()

	// 检查是否返回错误（JSON格式）
	contentType := resp.Header.Get("Content-Type")
	if contentType == "application/json" {
		var errResult struct {
			ErrNo  int    `json:"err_no"`
			ErrMsg string `json:"err_msg"`
		}
		json.NewDecoder(resp.Body).Decode(&errResult)
		response.Fail(c, http.StatusInternalServerError, errResult.ErrMsg)
		return
	}

	// 直接转发音频流
	c.Header("Content-Type", "audio/mp3")
	c.Header("Cache-Control", "public, max-age=3600")
	io.Copy(c.Writer, resp.Body)
}

// 兼容旧的函数式调用（用于路由）
func SpeechASR(c *gin.Context) {
	// 这个函数保留用于兼容，实际应该使用 SpeechHandler
	response.Fail(c, http.StatusInternalServerError, "请使用新的语音服务")
}

func SpeechTTS(c *gin.Context) {
	response.Fail(c, http.StatusInternalServerError, "请使用新的语音服务")
}
