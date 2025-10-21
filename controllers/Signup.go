package controllers

import (
	"net/http"
	"time"
	"github.com/gin-gonic/gin"
	"github.com/satyamraj1643/go-diary/config"
	"github.com/satyamraj1643/go-diary/models"
	"github.com/satyamraj1643/go-diary/utils"
)

func Signup(c *gin.Context) {

	var input struct {
		Name     string `json:"name" binding:"required"`
		Email    string `json:"email" binding:"required,email"`
		Password string `json:"password" binding:"required,min=8"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	hashedPassword, err := utils.HashPassword(input.Password)

	if err != nil {
		c.JSON(500, gin.H{"error": "Failed to hash password"})
		return
	}

	otp := utils.GenerateOTP()
	otpExpiry := time.Now().Add(10 * time.Minute)

	user := models.User{
		Name:      input.Name,
		Email:     input.Email,
		Password:  hashedPassword,
		OTP:       otp,
		OTPExpiry: otpExpiry,
	}

	if err := config.DB.Create(&user).Error; err != nil {
		c.JSON(400, gin.H{"error": "Email already exists"})
		return
	}


	go utils.SendOTPEmail(user.Email, otp) // send OTP asynchronously

    c.JSON(http.StatusOK, gin.H{"message": "Signup successful, please verify OTP sent to your email"})

}
