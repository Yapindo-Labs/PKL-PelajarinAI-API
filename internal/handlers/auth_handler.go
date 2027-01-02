package handlers

import (
	"database/sql"
	"errors"
	"log"
	"net/http"
	"net/mail"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/Yapindo-Labs/PKL-PelajarinAI-API/internal/config"
	"github.com/Yapindo-Labs/PKL-PelajarinAI-API/internal/middleware"
	"github.com/Yapindo-Labs/PKL-PelajarinAI-API/internal/models"
	"github.com/Yapindo-Labs/PKL-PelajarinAI-API/internal/utils"
	"github.com/gin-gonic/gin"
	"github.com/go-sql-driver/mysql"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

type AuthHandler struct {
	db     *sql.DB
	jwtCfg config.JWTConfig
}

func NewAuthHandler(db *sql.DB, jwtCfg config.JWTConfig) *AuthHandler {
	return &AuthHandler{
		db:     db,
		jwtCfg: jwtCfg,
	}
}

type registerRequest struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func isValidEmail(email string) bool {
	if strings.ContainsAny(email, " \t\r\n") {
		return false
	}
	addr, err := mail.ParseAddress(email)
	if err != nil || addr.Address != email {
		return false
	}
	parts := strings.SplitN(email, "@", 2)
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return false
	}
	domain := parts[1]
	return strings.Contains(domain, ".") &&
		!strings.HasPrefix(domain, ".") &&
		!strings.HasSuffix(domain, ".") &&
		!strings.Contains(domain, "..")
}

func (h *AuthHandler) Register(c *gin.Context) {
	var req registerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error(c, http.StatusBadRequest, "Data yang dikirim tidak valid", nil)
		return
	}

	name := strings.TrimSpace(req.Name)
	email := strings.ToLower(strings.TrimSpace(req.Email))

	errs := make(map[string]string)
	if name == "" {
		errs["name"] = "Nama wajib diisi"
	} else if utf8.RuneCountInString(name) > 100 {
		errs["name"] = "Nama maksimal 100 karakter"
	}

	if email == "" {
		errs["email"] = "Email wajib diisi"
	} else if utf8.RuneCountInString(email) > 150 {
		errs["email"] = "Email maksimal 150 karakter"
	} else if !isValidEmail(email) {
		errs["email"] = "Format email tidak valid"
	}

	if strings.TrimSpace(req.Password) == "" {
		errs["password"] = "Password wajib diisi"
	} else if utf8.RuneCountInString(req.Password) < 8 {
		errs["password"] = "Password minimal 8 karakter"
	} else if len(req.Password) > 72 {
		errs["password"] = "Password maksimal 72 karakter"
	}

	if len(errs) > 0 {
		utils.Error(c, http.StatusBadRequest, "Data yang dikirim tidak valid", errs)
		return
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		log.Printf("register: gagal hash password: %v", err)
		utils.Error(c, http.StatusInternalServerError, "Terjadi kesalahan pada server", nil)
		return
	}

	ctx := c.Request.Context()
	res, err := h.db.ExecContext(
		ctx,
		"INSERT INTO users (name, email, password_hash) VALUES (?, ?, ?)",
		name, email, string(hashedPassword),
	)
	if err != nil {
		var mysqlErr *mysql.MySQLError
		if errors.As(err, &mysqlErr) && mysqlErr.Number == 1062 {
			utils.Error(c, http.StatusConflict, "Email sudah terdaftar", nil)
			return
		}
		log.Printf("register: gagal insert user: %v", err)
		utils.Error(c, http.StatusInternalServerError, "Terjadi kesalahan pada server", nil)
		return
	}

	userID, err := res.LastInsertId()
	if err != nil {
		log.Printf("register: gagal membaca id user baru: %v", err)
		utils.Error(c, http.StatusInternalServerError, "Terjadi kesalahan pada server", nil)
		return
	}

	var user models.User
	var avatar sql.NullString
	err = h.db.QueryRowContext(
		ctx,
		"SELECT id, name, email, avatar_url, created_at, updated_at FROM users WHERE id = ?",
		userID,
	).Scan(&user.ID, &user.Name, &user.Email, &avatar, &user.CreatedAt, &user.UpdatedAt)
	if err != nil {
		log.Printf("register: gagal mengambil user baru: %v", err)
		utils.Error(c, http.StatusInternalServerError, "Terjadi kesalahan pada server", nil)
		return
	}
	if avatar.Valid {
		user.AvatarURL = &avatar.String
	}
	user.CreatedAt = user.CreatedAt.UTC()
	user.UpdatedAt = user.UpdatedAt.UTC()

	utils.Success(c, http.StatusCreated, "Registrasi berhasil", user)
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req loginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error(c, http.StatusBadRequest, "Data yang dikirim tidak valid", nil)
		return
	}

	email := strings.ToLower(strings.TrimSpace(req.Email))

	errs := make(map[string]string)
	if email == "" {
		errs["email"] = "Email wajib diisi"
	} else if !isValidEmail(email) {
		errs["email"] = "Format email tidak valid"
	}
	if req.Password == "" {
		errs["password"] = "Password wajib diisi"
	}
	if len(errs) > 0 {
		utils.Error(c, http.StatusBadRequest, "Data yang dikirim tidak valid", errs)
		return
	}

	var user models.LoginUser
	var passwordHash string
	var avatar sql.NullString

	err := h.db.QueryRowContext(
		c.Request.Context(),
		"SELECT id, name, email, password_hash, avatar_url FROM users WHERE email = ?",
		email,
	).Scan(&user.ID, &user.Name, &user.Email, &passwordHash, &avatar)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			utils.Error(c, http.StatusUnauthorized, "Email atau password salah", nil)
			return
		}
		log.Printf("login: gagal mengambil user: %v", err)
		utils.Error(c, http.StatusInternalServerError, "Terjadi kesalahan pada server", nil)
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(passwordHash), []byte(req.Password)); err != nil {
		if errors.Is(err, bcrypt.ErrMismatchedHashAndPassword) {
			utils.Error(c, http.StatusUnauthorized, "Email atau password salah", nil)
			return
		}
		log.Printf("login: gagal memverifikasi password: %v", err)
		utils.Error(c, http.StatusInternalServerError, "Terjadi kesalahan pada server", nil)
		return
	}

	if avatar.Valid {
		user.AvatarURL = &avatar.String
	}

	now := time.Now().UTC()
	claims := jwt.RegisteredClaims{
		Subject:   strconv.FormatUint(user.ID, 10),
		IssuedAt:  jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(now.Add(h.jwtCfg.ExpiresIn)),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	accessToken, err := token.SignedString(h.jwtCfg.Secret)
	if err != nil {
		log.Printf("login: gagal membuat token JWT: %v", err)
		utils.Error(c, http.StatusInternalServerError, "Terjadi kesalahan pada server", nil)
		return
	}

	utils.Success(c, http.StatusOK, "Login berhasil", gin.H{
		"access_token": accessToken,
		"user":         user,
	})
}

func (h *AuthHandler) GetMe(c *gin.Context) {
	userIDVal, exists := c.Get(middleware.ContextUserIDKey)
	userID, ok := userIDVal.(uint64)
	if !exists || !ok || userID == 0 {
		utils.Error(c, http.StatusUnauthorized, "Silakan login terlebih dahulu", nil)
		return
	}

	var user models.User
	var avatar sql.NullString
	err := h.db.QueryRowContext(
		c.Request.Context(),
		"SELECT id, name, email, avatar_url, created_at, updated_at FROM users WHERE id = ?",
		userID,
	).Scan(&user.ID, &user.Name, &user.Email, &avatar, &user.CreatedAt, &user.UpdatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			utils.Error(c, http.StatusUnauthorized, "Silakan login terlebih dahulu", nil)
			return
		}
		log.Printf("get-me: gagal mengambil profil user: %v", err)
		utils.Error(c, http.StatusInternalServerError, "Terjadi kesalahan pada server", nil)
		return
	}
	if avatar.Valid {
		user.AvatarURL = &avatar.String
	}
	user.CreatedAt = user.CreatedAt.UTC()
	user.UpdatedAt = user.UpdatedAt.UTC()

	utils.Success(c, http.StatusOK, "Profil berhasil diambil", user)
}