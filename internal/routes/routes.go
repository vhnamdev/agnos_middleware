// internal/routes/routes.go
package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/vuhoangnam/agnos-middleware/internal/controller"
	"github.com/vuhoangnam/agnos-middleware/internal/middleware"
	"github.com/vuhoangnam/agnos-middleware/pkg/token"
)

func Setup(app *gin.Engine, staffController *controller.StaffController, patientController *controller.PatientController, tokenMaster *token.TokenMaster) {

	v1 := app.Group("/api/v1")
	{

		auth := v1.Group("/auth")
		{
			auth.POST("/register", staffController.Register)
			auth.POST("/login", staffController.Login)
		}

		patients := v1.Group("/patients", middleware.Protected(tokenMaster))
		{
			patients.GET("/search", patientController.Search)
		}
	}
}
