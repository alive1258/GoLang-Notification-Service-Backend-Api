package handler

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"

	"github.com/yourorg/notification-service/internal/config"
	"github.com/yourorg/notification-service/internal/domain"
	"github.com/yourorg/notification-service/internal/middleware"
	"github.com/yourorg/notification-service/internal/pkg/response"
	"github.com/yourorg/notification-service/internal/repository/postgres"
)

type AuthHandler struct {
	users *postgres.UserRepo
	cfg   *config.Config
}

func NewAuthHandler(users *postgres.UserRepo, cfg *config.Config) *AuthHandler {
	return &AuthHandler{users: users, cfg: cfg}
}

type registerReq struct {
	Email      string `json:"email" binding:"required,email"`
	Password   string `json:"password" binding:"required,min=8"`
	FullName   string `json:"full_name"`
	OrgName    string `json:"org_name" binding:"required"`
}

func (h *AuthHandler) Register(c *gin.Context) {
	var req registerReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "validation_error", err.Error())
		return
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "internal", "hash failed")
		return
	}
	org := &domain.Organization{ID: uuid.New(), Name: req.OrgName, Slug: uuid.NewString()[:8]}
	user := &domain.User{
		ID: uuid.New(), OrganizationID: org.ID, Email: req.Email,
		PasswordHash: string(hash), FullName: req.FullName, Role: domain.RoleOwner,
	}
	if err := h.users.CreateWithOrg(c.Request.Context(), org, user); err != nil {
		response.Error(c, http.StatusConflict, "conflict", err.Error())
		return
	}
	response.Created(c, gin.H{"user_id": user.ID, "org_id": org.ID})
}

type loginReq struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req loginReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "validation_error", err.Error())
		return
	}
	user, err := h.users.FindByEmail(c.Request.Context(), req.Email)
	if err != nil {
		response.Error(c, http.StatusUnauthorized, "unauthorized", "invalid credentials")
		return
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		response.Error(c, http.StatusUnauthorized, "unauthorized", "invalid credentials")
		return
	}
	claims := middleware.Claims{
		UserID: user.ID, OrgID: user.OrganizationID, Role: string(user.Role),
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(h.cfg.Auth.JWTTTL)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}
	tok := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := tok.SignedString([]byte(h.cfg.Auth.JWTSecret))
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "internal", "token signing failed")
		return
	}
	response.OK(c, gin.H{"access_token": signed, "token_type": "Bearer", "expires_in": int(h.cfg.Auth.JWTTTL.Seconds())})
}