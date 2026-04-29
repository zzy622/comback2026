package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"satchelcare-server/internal/config"
	jwtpkg "satchelcare-server/internal/pkg/jwt"
	"satchelcare-server/internal/pkg/response"
	"satchelcare-server/internal/service"
)

type AuthHandler struct {
	authSvc *service.AuthService
	cfg     *config.Config
}

func NewAuthHandler(authSvc *service.AuthService, cfg *config.Config) *AuthHandler {
	return &AuthHandler{authSvc: authSvc, cfg: cfg}
}

type registerReq struct {
	Username string `json:"username" binding:"required,min=3,max=32"`
	Password string `json:"password" binding:"required,min=6,max=64"`
	Nickname string `json:"nickname"`
}

func (h *AuthHandler) Register(c *gin.Context) {
	var req registerReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, err.Error())
		return
	}

	if req.Nickname == "" {
		req.Nickname = req.Username
	}

	user, err := h.authSvc.Register(req.Username, req.Password, req.Nickname)
	if err != nil {
		response.Fail(c, http.StatusConflict, err.Error())
		return
	}

	tokenPair, err := jwtpkg.GeneratePair(user.ID, h.cfg.JWT.Secret)
	if err != nil {
		response.Fail(c, http.StatusInternalServerError, "failed to generate token")
		return
	}

	response.OK(c, gin.H{
		"token":         tokenPair.AccessToken,
		"refresh_token": tokenPair.RefreshToken,
		"expires_in":    tokenPair.ExpiresIn,
		"user":          user,
	})
}

type loginReq struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req loginReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, err.Error())
		return
	}

	user, err := h.authSvc.Login(req.Username, req.Password)
	if err != nil {
		response.Fail(c, http.StatusUnauthorized, err.Error())
		return
	}

	tokenPair, err := jwtpkg.GeneratePair(user.ID, h.cfg.JWT.Secret)
	if err != nil {
		response.Fail(c, http.StatusInternalServerError, "failed to generate token")
		return
	}

	response.OK(c, gin.H{
		"token":         tokenPair.AccessToken,
		"refresh_token": tokenPair.RefreshToken,
		"expires_in":    tokenPair.ExpiresIn,
		"user":          user,
	})
}

type refreshReq struct {
	RefreshToken string `json:"refresh_token" binding:"required"`
}

// RefreshToken 刷新 access_token
func (h *AuthHandler) RefreshToken(c *gin.Context) {
	var req refreshReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "refresh_token is required")
		return
	}

	claims, err := jwtpkg.ParseRefreshToken(req.RefreshToken, h.cfg.JWT.Secret)
	if err != nil {
		response.Fail(c, http.StatusUnauthorized, "invalid or expired refresh_token")
		return
	}

	// 验证用户是否存在
	user, err := h.authSvc.GetProfile(claims.UserID)
	if err != nil {
		response.Fail(c, http.StatusUnauthorized, "user not found")
		return
	}

	// 生成新的 token pair
	tokenPair, err := jwtpkg.GeneratePair(user.ID, h.cfg.JWT.Secret)
	if err != nil {
		response.Fail(c, http.StatusInternalServerError, "failed to generate token")
		return
	}

	response.OK(c, gin.H{
		"token":         tokenPair.AccessToken,
		"refresh_token": tokenPair.RefreshToken,
		"expires_in":    tokenPair.ExpiresIn,
		"user":          user,
	})
}

func (h *AuthHandler) GetProfile(c *gin.Context) {
	userID := c.GetString("userID")
	user, err := h.authSvc.GetProfile(userID)
	if err != nil {
		response.Fail(c, http.StatusNotFound, "user not found")
		return
	}
	response.OK(c, user)
}

type setRoleReq struct {
	Role string `json:"role" binding:"required"`
}

func (h *AuthHandler) SetRole(c *gin.Context) {
	userID := c.GetString("userID")
	var req setRoleReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, err.Error())
		return
	}

	if err := h.authSvc.SetRole(userID, req.Role); err != nil {
		response.Fail(c, http.StatusBadRequest, err.Error())
		return
	}
	response.OK(c, nil)
}

type updateProfileReq struct {
	Nickname  string `json:"nickname" binding:"max=32"`
	AvatarURL string `json:"avatar_url"`
	Phone     string `json:"phone" binding:"max=20"`
	Age       int    `json:"age"`
	Gender    string `json:"gender" binding:"max=10"`
	Birthday  string `json:"birthday" binding:"max=10"`
}

func (h *AuthHandler) UpdateProfile(c *gin.Context) {
	userID := c.GetString("userID")
	var req updateProfileReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, err.Error())
		return
	}

	updates := map[string]interface{}{}
	if req.Nickname != "" {
		updates["nickname"] = req.Nickname
	}
	if req.AvatarURL != "" {
		updates["avatar_url"] = req.AvatarURL
	}
	if req.Phone != "" {
		updates["phone"] = req.Phone
	}
	if req.Age > 0 {
		updates["age"] = req.Age
	}
	if req.Gender != "" {
		updates["gender"] = req.Gender
	}
	if req.Birthday != "" {
		updates["birthday"] = req.Birthday
	}

	if len(updates) == 0 {
		response.Fail(c, http.StatusBadRequest, "没有要更新的内容")
		return
	}

	if err := h.authSvc.UpdateProfile(userID, updates); err != nil {
		response.Fail(c, http.StatusBadRequest, err.Error())
		return
	}

	user, _ := h.authSvc.GetProfile(userID)
	response.OK(c, user)
}
