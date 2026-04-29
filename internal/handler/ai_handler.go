package handler

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"satchelcare-server/internal/config"
	"satchelcare-server/internal/pkg/response"
)

// AI 配置
type AIConfig struct {
	BaiduAPIKey    string
	BaiduSecretKey string
	QwenAPIKey     string
}

type AIHandler struct {
	config           AIConfig
	baiduToken       string
	baiduTokenExpire time.Time
	tokenMutex       sync.RWMutex
	// 请求频率限制
	rateLimiter map[string]time.Time
	rateMutex   sync.RWMutex
	// 缓存
	interactionCache map[string]cachedInteraction
	cacheMutex       sync.RWMutex
}

type cachedInteraction struct {
	result    map[string]interface{}
	expireAt  time.Time
}

func NewAIHandler(cfg *config.Config) *AIHandler {
	return &AIHandler{
		config: AIConfig{
			BaiduAPIKey:    cfg.AI.BaiduAPIKey,
			BaiduSecretKey: cfg.AI.BaiduSecretKey,
			QwenAPIKey:     cfg.AI.QwenAPIKey,
		},
		rateLimiter:      make(map[string]time.Time),
		interactionCache: make(map[string]cachedInteraction),
	}
}

// 频率限制检查（每用户每秒最多1次请求）
func (h *AIHandler) checkRateLimit(userID string) bool {
	h.rateMutex.Lock()
	defer h.rateMutex.Unlock()

	lastReq, exists := h.rateLimiter[userID]
	if exists && time.Since(lastReq) < time.Second {
		return false
	}
	h.rateLimiter[userID] = time.Now()
	return true
}

// 获取百度 access_token
func (h *AIHandler) getBaiduToken() (string, error) {
	h.tokenMutex.RLock()
	if h.baiduToken != "" && time.Now().Before(h.baiduTokenExpire) {
		token := h.baiduToken
		h.tokenMutex.RUnlock()
		return token, nil
	}
	h.tokenMutex.RUnlock()

	h.tokenMutex.Lock()
	defer h.tokenMutex.Unlock()

	// 双重检查
	if h.baiduToken != "" && time.Now().Before(h.baiduTokenExpire) {
		return h.baiduToken, nil
	}

	tokenURL := fmt.Sprintf(
		"https://aip.baidubce.com/oauth/2.0/token?grant_type=client_credentials&client_id=%s&client_secret=%s",
		h.config.BaiduAPIKey, h.config.BaiduSecretKey,
	)

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Post(tokenURL, "application/json", nil)
	if err != nil {
		return "", fmt.Errorf("获取百度token失败: %v", err)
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

	h.baiduToken = result.AccessToken
	h.baiduTokenExpire = time.Now().Add(time.Duration(result.ExpiresIn-86400) * time.Second)
	return h.baiduToken, nil
}

// 调用千问 API（带重试）
func (h *AIHandler) callQwen(model string, messages []map[string]string, temperature float64) (string, error) {
	reqBody := map[string]interface{}{
		"model":       model,
		"messages":    messages,
		"temperature": temperature,
		"max_tokens":  1000,
	}
	bodyBytes, _ := json.Marshal(reqBody)

	var lastErr error
	for retry := 0; retry < 3; retry++ {
		if retry > 0 {
			time.Sleep(time.Duration(retry) * time.Second)
		}

		client := &http.Client{Timeout: 30 * time.Second}
		req, _ := http.NewRequest("POST", "https://dashscope.aliyuncs.com/compatible-mode/v1/chat/completions", bytes.NewReader(bodyBytes))
		req.Header.Set("Authorization", "Bearer "+h.config.QwenAPIKey)
		req.Header.Set("Content-Type", "application/json")

		resp, err := client.Do(req)
		if err != nil {
			lastErr = fmt.Errorf("网络错误: %v", err)
			continue
		}

		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()

		if resp.StatusCode != 200 {
			lastErr = fmt.Errorf("API错误(%d): %s", resp.StatusCode, string(body))
			continue
		}

		var result struct {
			Choices []struct {
				Message struct {
					Content string `json:"content"`
				} `json:"message"`
			} `json:"choices"`
			Error struct {
				Message string `json:"message"`
			} `json:"error"`
		}
		if err := json.Unmarshal(body, &result); err != nil {
			lastErr = fmt.Errorf("解析响应失败: %v", err)
			continue
		}
		if result.Error.Message != "" {
			lastErr = fmt.Errorf("AI错误: %s", result.Error.Message)
			continue
		}
		if len(result.Choices) == 0 {
			lastErr = fmt.Errorf("AI返回空响应")
			continue
		}

		return result.Choices[0].Message.Content, nil
	}

	return "", lastErr
}

// OCR 文字识别
type ocrReq struct {
	Image string `json:"image" binding:"required"` // base64
}

func (h *AIHandler) OCRRecognize(c *gin.Context) {
	userID := c.GetString("userID")
	if !h.checkRateLimit(userID) {
		response.Fail(c, http.StatusTooManyRequests, "请求过于频繁，请稍后再试")
		return
	}

	var req ocrReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}

	token, err := h.getBaiduToken()
	if err != nil {
		response.Fail(c, http.StatusInternalServerError, "OCR服务暂不可用")
		return
	}

	// 移除 base64 前缀
	imageData := req.Image
	if idx := strings.Index(imageData, ","); idx != -1 {
		imageData = imageData[idx+1:]
	}

	// 调用百度 OCR
	ocrURL := fmt.Sprintf("https://aip.baidubce.com/rest/2.0/ocr/v1/accurate_basic?access_token=%s", token)
	formData := url.Values{}
	formData.Set("image", imageData)

	client := &http.Client{Timeout: 15 * time.Second}
	resp, err := client.Post(ocrURL, "application/x-www-form-urlencoded", strings.NewReader(formData.Encode()))
	if err != nil {
		response.Fail(c, http.StatusInternalServerError, "OCR请求失败")
		return
	}
	defer resp.Body.Close()

	var ocrResult struct {
		WordsResult []struct {
			Words string `json:"words"`
		} `json:"words_result"`
		ErrorCode int    `json:"error_code"`
		ErrorMsg  string `json:"error_msg"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&ocrResult); err != nil {
		response.Fail(c, http.StatusInternalServerError, "解析OCR结果失败")
		return
	}
	if ocrResult.ErrorCode != 0 {
		response.Fail(c, http.StatusBadRequest, ocrResult.ErrorMsg)
		return
	}

	texts := make([]string, len(ocrResult.WordsResult))
	for i, w := range ocrResult.WordsResult {
		texts[i] = w.Words
	}

	response.OK(c, gin.H{
		"texts":    texts,
		"raw_text": strings.Join(texts, "\n"),
	})
}

// 药物识别
type medicineRecognizeReq struct {
	Image string `json:"image" binding:"required"`
}

func (h *AIHandler) RecognizeMedicine(c *gin.Context) {
	userID := c.GetString("userID")
	if !h.checkRateLimit(userID) {
		response.Fail(c, http.StatusTooManyRequests, "请求过于频繁，请稍后再试")
		return
	}

	var req medicineRecognizeReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}

	// 先 OCR
	token, err := h.getBaiduToken()
	if err != nil {
		response.Fail(c, http.StatusInternalServerError, "OCR服务暂不可用")
		return
	}

	imageData := req.Image
	if idx := strings.Index(imageData, ","); idx != -1 {
		imageData = imageData[idx+1:]
	}

	ocrURL := fmt.Sprintf("https://aip.baidubce.com/rest/2.0/ocr/v1/accurate_basic?access_token=%s", token)
	formData := url.Values{}
	formData.Set("image", imageData)

	client := &http.Client{Timeout: 15 * time.Second}
	resp, err := client.Post(ocrURL, "application/x-www-form-urlencoded", strings.NewReader(formData.Encode()))
	if err != nil {
		response.Fail(c, http.StatusInternalServerError, "OCR请求失败")
		return
	}
	defer resp.Body.Close()

	var ocrResult struct {
		WordsResult []struct {
			Words string `json:"words"`
		} `json:"words_result"`
		ErrorCode int `json:"error_code"`
	}
	json.NewDecoder(resp.Body).Decode(&ocrResult)

	if len(ocrResult.WordsResult) == 0 {
		response.Fail(c, http.StatusBadRequest, "未识别到文字，请确保图片清晰")
		return
	}

	texts := make([]string, len(ocrResult.WordsResult))
	for i, w := range ocrResult.WordsResult {
		texts[i] = w.Words
	}
	rawText := strings.Join(texts, "\n")

	// AI 解析
	prompt := fmt.Sprintf(`你是一个专业的药物信息提取助手。请从以下 OCR 识别的文字中提取药物信息。

OCR 识别文字：
%s

请提取以下信息并以 JSON 数组格式返回：
- name: 药品名称（必填）
- dosage: 剂量规格（如：0.5g、10mg）
- usage: 用法（如：口服、外用）
- frequency: 用药频率（如：一日三次、每8小时一次）
- confidence: 置信度 0-1

只返回 JSON 数组，不要其他文字。如果无法识别任何药物，返回空数组 []。`, rawText)

	messages := []map[string]string{
		{"role": "system", "content": "你是一个专业的药物信息提取助手，只返回 JSON 格式数据。"},
		{"role": "user", "content": prompt},
	}

	content, err := h.callQwen("qwen-turbo", messages, 0.1)
	if err != nil {
		response.Fail(c, http.StatusInternalServerError, "AI解析失败: "+err.Error())
		return
	}

	// 提取 JSON
	var medicines []map[string]interface{}
	if start := strings.Index(content, "["); start != -1 {
		if end := strings.LastIndex(content, "]"); end != -1 {
			json.Unmarshal([]byte(content[start:end+1]), &medicines)
		}
	}

	response.OK(c, gin.H{
		"medicines": medicines,
		"raw_text":  rawText,
	})
}

// 药物相互作用检测
type interactionReq struct {
	Drugs []string `json:"drugs" binding:"required,min=2"`
}

func (h *AIHandler) CheckInteraction(c *gin.Context) {
	userID := c.GetString("userID")
	if !h.checkRateLimit(userID) {
		response.Fail(c, http.StatusTooManyRequests, "请求过于频繁，请稍后再试")
		return
	}

	var req interactionReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "至少需要两种药物")
		return
	}

	// 检查缓存
	cacheKey := strings.Join(req.Drugs, "|")
	h.cacheMutex.RLock()
	if cached, ok := h.interactionCache[cacheKey]; ok && time.Now().Before(cached.expireAt) {
		h.cacheMutex.RUnlock()
		response.OK(c, cached.result)
		return
	}
	h.cacheMutex.RUnlock()

	prompt := fmt.Sprintf(`你是一个专业的临床药师。请分析以下药物之间的相互作用：

药物列表：%s

请分析这些药物之间是否存在相互作用，并以 JSON 格式返回：
{
  "has_interaction": true/false,
  "severity": "none" | "mild" | "moderate" | "severe",
  "interactions": [
    {
      "drug1": "药物1名称",
      "drug2": "药物2名称", 
      "type": "相互作用类型",
      "description": "详细说明",
      "severity": "mild" | "moderate" | "severe"
    }
  ],
  "recommendations": ["用药建议1", "用药建议2"]
}

只返回 JSON，不要其他文字。`, strings.Join(req.Drugs, "、"))

	messages := []map[string]string{
		{"role": "system", "content": "你是一个专业的临床药师，具有丰富的药物相互作用知识。只返回 JSON 格式数据。"},
		{"role": "user", "content": prompt},
	}

	content, err := h.callQwen("qwen-plus", messages, 0.1)
	if err != nil {
		response.Fail(c, http.StatusInternalServerError, "检测失败: "+err.Error())
		return
	}

	// 提取 JSON
	var result map[string]interface{}
	if start := strings.Index(content, "{"); start != -1 {
		if end := strings.LastIndex(content, "}"); end != -1 {
			json.Unmarshal([]byte(content[start:end+1]), &result)
		}
	}

	if result == nil {
		result = map[string]interface{}{
			"has_interaction":  false,
			"severity":         "none",
			"interactions":     []interface{}{},
			"recommendations":  []string{},
		}
	}

	// 缓存结果（1小时）
	h.cacheMutex.Lock()
	h.interactionCache[cacheKey] = cachedInteraction{
		result:   result,
		expireAt: time.Now().Add(time.Hour),
	}
	h.cacheMutex.Unlock()

	response.OK(c, result)
}

// AI 聊天
type chatReq struct {
	Message   string              `json:"message" binding:"required,max=500"`
	Medicines []map[string]string `json:"medicines"`
	History   []map[string]string `json:"history"`
}

func (h *AIHandler) Chat(c *gin.Context) {
	userID := c.GetString("userID")
	if !h.checkRateLimit(userID) {
		response.Fail(c, http.StatusTooManyRequests, "请求过于频繁，请稍后再试")
		return
	}

	var req chatReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "消息不能为空")
		return
	}

	// 构建药箱上下文
	medicineContext := "用户药箱暂无药物记录"
	if len(req.Medicines) > 0 {
		var medList []string
		for _, m := range req.Medicines {
			item := "- " + m["name"]
			if dosage, ok := m["dosage"]; ok && dosage != "" {
				item += " (" + dosage + ")"
			}
			medList = append(medList, item)
		}
		medicineContext = "用户当前药箱中的药物：\n" + strings.Join(medList, "\n")
	}

	systemPrompt := fmt.Sprintf(`你是"小药助手"，一个专业、友善的家庭用药顾问。你的职责是：

1. 回答用药相关问题（药物作用、副作用、服用方法、注意事项等）
2. 检测药物相互作用风险
3. 提供个性化用药建议
4. 解答常见健康疑问

%s

回答规则：
- 语言亲切易懂，避免过于专业的术语
- 涉及严重问题时，建议用户咨询医生
- 回答要简洁，控制在200字以内
- 如果用户问的药物在其药箱中，可以结合药箱信息给出个性化建议
- 不要编造药物信息，如果不确定请诚实说明

重要提醒：你的建议仅供参考，不能替代专业医疗诊断。`, medicineContext)

	messages := []map[string]string{
		{"role": "system", "content": systemPrompt},
	}

	// 添加历史（最近10条）
	historyLen := len(req.History)
	if historyLen > 10 {
		req.History = req.History[historyLen-10:]
	}
	for _, h := range req.History {
		messages = append(messages, h)
	}
	messages = append(messages, map[string]string{"role": "user", "content": req.Message})

	content, err := h.callQwen("qwen-plus", messages, 0.7)
	if err != nil {
		response.Fail(c, http.StatusInternalServerError, "请求失败: "+err.Error())
		return
	}

	response.OK(c, gin.H{
		"message": strings.TrimSpace(content),
	})
}

// 条形码查询
type barcodeReq struct {
	Barcode string `json:"barcode" binding:"required"`
}

func (h *AIHandler) LookupBarcode(c *gin.Context) {
	userID := c.GetString("userID")
	if !h.checkRateLimit(userID) {
		response.Fail(c, http.StatusTooManyRequests, "请求过于频繁，请稍后再试")
		return
	}

	var req barcodeReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "条形码不能为空")
		return
	}

	// 使用 AI 查询（实际项目应接入药品数据库 API）
	prompt := fmt.Sprintf(`你是一个药品数据库查询助手。用户扫描了药品条形码：%s

请根据条形码查询药品信息，返回 JSON 格式：
{
  "found": true/false,
  "name": "药品通用名",
  "manufacturer": "生产厂家",
  "specification": "规格",
  "dosage_form": "剂型",
  "usage": "用法用量",
  "contraindications": ["禁忌症"],
  "side_effects": ["副作用"],
  "storage": "储存条件"
}

如果无法识别，返回 {"found": false}。只返回 JSON。`, req.Barcode)

	messages := []map[string]string{
		{"role": "system", "content": "你是药品数据库查询助手，只返回 JSON。"},
		{"role": "user", "content": prompt},
	}

	content, err := h.callQwen("qwen-plus", messages, 0.1)
	if err != nil {
		response.Fail(c, http.StatusInternalServerError, "查询失败: "+err.Error())
		return
	}

	var result map[string]interface{}
	if start := strings.Index(content, "{"); start != -1 {
		if end := strings.LastIndex(content, "}"); end != -1 {
			json.Unmarshal([]byte(content[start:end+1]), &result)
		}
	}

	if result == nil || result["found"] == false {
		response.Fail(c, http.StatusNotFound, "未找到该条形码对应的药品")
		return
	}

	result["barcode"] = req.Barcode
	response.OK(c, result)
}

// 处方单识别
type prescriptionReq struct {
	Image string `json:"image" binding:"required"`
}

func (h *AIHandler) RecognizePrescription(c *gin.Context) {
	userID := c.GetString("userID")
	if !h.checkRateLimit(userID) {
		response.Fail(c, http.StatusTooManyRequests, "请求过于频繁，请稍后再试")
		return
	}

	var req prescriptionReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}

	// 先 OCR 识别
	token, err := h.getBaiduToken()
	if err != nil {
		response.Fail(c, http.StatusInternalServerError, "OCR服务暂不可用")
		return
	}

	imageData := req.Image
	if idx := strings.Index(imageData, ","); idx != -1 {
		imageData = imageData[idx+1:]
	}

	ocrURL := fmt.Sprintf("https://aip.baidubce.com/rest/2.0/ocr/v1/accurate_basic?access_token=%s", token)
	formData := url.Values{}
	formData.Set("image", imageData)

	client := &http.Client{Timeout: 15 * time.Second}
	resp, err := client.Post(ocrURL, "application/x-www-form-urlencoded", strings.NewReader(formData.Encode()))
	if err != nil {
		response.Fail(c, http.StatusInternalServerError, "OCR请求失败")
		return
	}
	defer resp.Body.Close()

	var ocrResult struct {
		WordsResult []struct {
			Words string `json:"words"`
		} `json:"words_result"`
		ErrorCode int `json:"error_code"`
	}
	json.NewDecoder(resp.Body).Decode(&ocrResult)

	if len(ocrResult.WordsResult) == 0 {
		response.Fail(c, http.StatusBadRequest, "未识别到文字，请确保处方单图片清晰")
		return
	}

	texts := make([]string, len(ocrResult.WordsResult))
	for i, w := range ocrResult.WordsResult {
		texts[i] = w.Words
	}
	rawText := strings.Join(texts, "\n")

	// AI 解析处方
	prompt := fmt.Sprintf(`你是一个专业的处方单解析助手。请从以下 OCR 识别的处方单文字中提取信息。

OCR 识别文字：
%s

请提取以下信息并以 JSON 格式返回：
{
  "hospital_name": "医院名称（如有）",
  "patient_name": "患者姓名（如有）",
  "prescription_date": "处方日期（如有，格式 YYYY-MM-DD）",
  "medicines": [
    {
      "name": "药品名称（必填）",
      "dosage": "剂量规格（如：0.5g、10mg/片）",
      "usage": "用法（如：口服、外用、静脉注射）",
      "frequency": "用药频率（如：一日三次、每8小时一次、bid、tid）",
      "quantity": "数量（如：2盒、30片）",
      "duration": "用药天数（如：7天、2周）"
    }
  ]
}

注意：
1. 药品名称是必填项，其他字段如果无法识别可以为空
2. 常见缩写：bid=每日两次，tid=每日三次，qd=每日一次，prn=必要时
3. 只返回 JSON，不要其他文字
4. 如果无法识别任何药物，medicines 返回空数组 []`, rawText)

	messages := []map[string]string{
		{"role": "system", "content": "你是一个专业的处方单解析助手，擅长从 OCR 文字中提取药品信息。只返回 JSON 格式数据。"},
		{"role": "user", "content": prompt},
	}

	content, err := h.callQwen("qwen-plus", messages, 0.1)
	if err != nil {
		response.Fail(c, http.StatusInternalServerError, "AI解析失败: "+err.Error())
		return
	}

	// 提取 JSON
	var result map[string]interface{}
	if start := strings.Index(content, "{"); start != -1 {
		if end := strings.LastIndex(content, "}"); end != -1 {
			json.Unmarshal([]byte(content[start:end+1]), &result)
		}
	}

	if result == nil {
		result = map[string]interface{}{
			"hospital_name":     "",
			"patient_name":      "",
			"prescription_date": "",
			"medicines":         []interface{}{},
		}
	}

	// 确保 medicines 字段存在
	if _, ok := result["medicines"]; !ok {
		result["medicines"] = []interface{}{}
	}

	response.OK(c, result)
}
