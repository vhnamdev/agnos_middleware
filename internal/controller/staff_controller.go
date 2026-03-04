package controller

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/vuhoangnam/agnos-middleware/internal/dto"
	"github.com/vuhoangnam/agnos-middleware/internal/service"
)

type StaffController struct {
	staffService service.StaffService
}

func NewStaffController(staffService service.StaffService) *StaffController {
	return &StaffController{
		staffService: staffService,
	}
}

// Register new staff's account
func (s *StaffController) Register(c *gin.Context) {
	var req dto.Create

	if err := c.ShouldBind(&req); err != nil {
		c.Error(err)
		return
	}

	ctx := c.Request.Context()
	if err := s.staffService.Create(ctx, req); err != nil {
		c.Error(err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Register success"})
}

// Login account
func (s *StaffController) Login(c *gin.Context) {
	var req dto.Login
	ctx := c.Request.Context()

	if err := c.ShouldBind(&req); err != nil {
		c.Error(err)
		return
	}

	// Get user agent (device which is used by user)
	userAgent := c.Request.UserAgent()

	// Get client ip (ip of device)
	clientIP := c.ClientIP()
	
	staff, accessToken, refreshToken, err := s.staffService.Login(ctx, req, userAgent, clientIP)

	if err != nil {
		c.Error(err)
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"status": "Success",
		"data": gin.H{
			"staff":         staff,
			"access_token":  accessToken,
			"refresh_token": refreshToken,
		},
	})

}
