package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/satyamraj1643/go-diary/controllers"
)

func AuthRoutes(r *gin.Engine){ 
	r.POST("/signup", controllers.Signup)
	r.POST("/verify-otp", controllers.VerifyOTP)
}