package controllers

import (
	"fmt"
	"net/http"
	"start-speek/db"
	"start-speek/models"
	"start-speek/utils"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

const sessionTTL = 7 * 24 * time.Hour

type RegisterInput struct {
	Name     string `json:"name" binding:"required"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6"`
}

type LoginInput struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

type UpdateUserInput struct {
	Name  string `json:"name"`
	Email string `json:"email" binding:"email"`
}

type ChangePasswordInput struct {
	OldPassword string `json:"old_password" binding:"required"`
	NewPassword string `json:"new_password" binding:"required,min=6"`
}

type RefreshInput struct {
	RefreshToken string `json:"refresh_token" binding:"required"`
}

func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

func sessionKey(userId uint) string { return fmt.Sprintf("session:user:%d", userId) }
func refreshKey(userId uint) string { return fmt.Sprintf("refresh:user:%d", userId) }

func Register(context *gin.Context) {
	var input RegisterInput

	if err := context.ShouldBindJSON(&input); err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	email := normalizeEmail(input.Email)

	var count int64

	if err := db.DB.Model(&models.User{}).Where("email = ?", email).Count(&count).Error; err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{
			"error": "Database error",
		})
	}

	if count > 0 {
		context.JSON(http.StatusBadRequest, gin.H{
			"error": "email already exists",
		})
	}

	hashed, err := utils.HashPassword(input.Password)

	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{
			"error": "failed to hash password.",
		})
	}

	user := models.User{
		Name:     strings.TrimSpace(input.Name),
		Email:    email,
		Password: hashed,
	}

	if err := db.DB.Create(&user).Error; err != nil {
		context.JSON(http.StatusBadRequest, gin.H{
			"error": "could not create user.",
		})
	}

	context.JSON(http.StatusCreated, gin.H{
		"message": "user registered.",
	})
}

func Login(context *gin.Context) {
	var input LoginInput

	if err := context.ShouldBindJSON(&input); err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var user models.User

	err := db.DB.Where("email = ?", normalizeEmail(input.Email)).First(&user).Error

	if err != nil || !utils.CheckPassword(input.Password, user.Password) {
		context.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid email or password ",
		})
		return
	}

	accessToken, err := utils.GenerateToken(user.ID)

	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate access token"})
		return
	}

	refreshToken, err := utils.GenerateRefreshToken(user.ID)

	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate refresh token."})
		return
	}

	err = db.RedisClient.Set(
		db.Ctx,
		sessionKey(user.ID),
		"active",
		sessionTTL,
	).Err()

	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create session"})
		return
	}

	err = db.RedisClient.Set(
		db.Ctx,
		refreshKey(user.ID),
		refreshToken,
		7*24*time.Hour,
	).Err()

	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to store refresh token",
		})
		return
	}

	context.JSON(http.StatusOK, gin.H{
		"message":       "login successful",
		"access_token":  accessToken,
		"refresh_token": refreshToken,
		"user": gin.H{
			"id":    user.ID,
			"name":  user.Name,
			"email": user.Email,
		},
	})
}

func GetMe(context *gin.Context) {

	userId := context.GetUint("user_id")

	var user models.User

	if err := db.DB.First(&user, userId).Error; err != nil {
		context.JSON(http.StatusNotFound, gin.H{
			"error": "user not found",
		})

		return
	}

	context.JSON(http.StatusOK, gin.H{
		"id":    user.ID,
		"name":  user.Name,
		"email": user.Email,
	})
}

func UpdateMe(c *gin.Context) {
	userId := c.GetUint("user_id")

	var input UpdateUserInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var user models.User
	if err := db.DB.First(&user, userId).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}

	if name := strings.TrimSpace(input.Name); name != "" {
		user.Name = name
	}

	if input.Email != "" {
		email := normalizeEmail(input.Email)
		if email != user.Email {
			var count int64
			db.DB.Model(&models.User{}).
				Where("email = ? AND id <> ?", email, user.ID).
				Count(&count)
			if count > 0 {
				c.JSON(http.StatusBadRequest, gin.H{"error": "Email already exists"})
				return
			}
			user.Email = email
		}
	}

	if err := db.DB.Save(&user).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update profile"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Profile updated",
		"user": gin.H{
			"id":    user.ID,
			"name":  user.Name,
			"email": user.Email,
		},
	})
}

func ChangePassword(context *gin.Context) {
	userId := context.GetUint("user_id")

	var input ChangePasswordInput

	if err := context.ShouldBindJSON(&input); err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var user models.User

	db.DB.First(&user, userId)

	if user.ID == 0 {
		context.JSON(http.StatusNotFound, gin.H{"error": "User not found."})
		return
	}

	if !utils.CheckPassword(input.OldPassword, user.Password) {
		context.JSON(http.StatusUnauthorized, gin.H{
			"error": "old password is incorrect",
		})
	}

	hashed, err := utils.HashPassword(input.NewPassword)

	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{
			"erro": "failed to hash new password",
		})
	}

	user.Password = hashed

	if err := db.DB.Save(&user).Error; err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{
			"error": "failed to change password.",
		})
	}

	db.RedisClient.Del(db.Ctx, sessionKey(userId), refreshKey(userId))

	context.JSON(http.StatusOK, gin.H{
		"message": "password changed successfully. please login again!.",
	})
}

func LogOut(context *gin.Context) {
	userId := context.GetUint("user_id")

	// Del (not Get) on both keys; Del does not fail if a key is already gone
	if err := db.RedisClient.Del(db.Ctx, sessionKey(userId), refreshKey(userId)).Err(); err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to logout"})
		return
	}

	context.JSON(http.StatusOK, gin.H{"message": "Logged out successfully."})
}
func RefreshToken(c *gin.Context) {
	var input RefreshInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userId, err := utils.ParseToken(input.RefreshToken, "refresh")
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid refresh token"})
		return
	}

	stored, err := db.RedisClient.Get(db.Ctx, refreshKey(userId)).Result()
	if err != nil || stored != input.RefreshToken {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Refresh token expired"})
		return
	}

	newAccess, err := utils.GenerateToken(userId) // was GenerateRefreshToken
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate access token"})
		return
	}

	// rotate the refresh token so a stolen one stops working after one use
	newRefresh, err := utils.GenerateRefreshToken(userId)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate refresh token"})
		return
	}

	pipe := db.RedisClient.TxPipeline()
	pipe.Set(db.Ctx, refreshKey(userId), newRefresh, sessionTTL)
	pipe.Set(db.Ctx, sessionKey(userId), "active", sessionTTL)
	if _, err := pipe.Exec(db.Ctx); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to store session"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"access_token":  newAccess,
		"refresh_token": newRefresh,
	})
}
