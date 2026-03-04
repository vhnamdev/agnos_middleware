package controller

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/vuhoangnam/agnos-middleware/internal/dto"
	"github.com/vuhoangnam/agnos-middleware/internal/service"
)

type PatientController struct {
	patientService service.PatientService
}

func NewPatientController(patientService service.PatientService) *PatientController {
	return &PatientController{
		patientService: patientService,
	}
}

// Search controller
func (p *PatientController) Search(c *gin.Context) {
	var req dto.SearchPatient	
	// Load data into the req
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid search parameters"})
		return
	}

	// Get context
	ctx := c.Request.Context()

	// Get hospital to check this user is in this hospital or not
	hospital := c.GetString("hospital")
	
	data, err := p.patientService.Search(ctx, hospital, req)

	if err != nil {
		c.Error(err)
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"data": data,
	})

}
