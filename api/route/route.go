package route

import (
	"time"

	"github.com/gabrielfmcoelho/platform-core/api/controller"
	"github.com/gabrielfmcoelho/platform-core/api/middleware"
	"github.com/gabrielfmcoelho/platform-core/bootstrap"
	"github.com/gabrielfmcoelho/platform-core/repository"
	"github.com/gabrielfmcoelho/platform-core/usecase"

	//_ "github.com/gabrielfmcoelho/platform-coredocs"
	"github.com/gin-gonic/gin"
	"github.com/mvrilo/go-redoc"
	ginredoc "github.com/mvrilo/go-redoc/gin"
	_ "github.com/swaggo/swag"
	"gorm.io/gorm"
)

func Setup(env *bootstrap.Env, timeout time.Duration, db *gorm.DB, router *gin.Engine) {
	// Router documentation binding
	doc := redoc.Redoc{
		Title:       "Platform Core API",
		Description: "Platform Core API Description",
		SpecFile:    "./docs/swagger.json",
		SpecPath:    "/docs/swagger.json",
		DocsPath:    "/docs/",
	}
	router.GET("/docs/*any", ginredoc.New(doc))

	// All Public APIs
	publicRouter := router.Group("/")
	//NewSignupRouter(env, timeout, db, publicRouter)
	NewAuthRouter(env, timeout, db, publicRouter)
	NewPublicWebsiteRouter(env, timeout, db, publicRouter)
	NewOrganizationRouter(env, timeout, db, publicRouter)
	//NewRefreshTokenRouter(env, timeout, db, publicRouter)

	// All Private APIs
	protectedRouter := router.Group("/")
	/// Middleware to verify AccessToken
	protectedRouter.Use(middleware.JwtAuthMiddleware(env.AccessTokenSecret))
	NewUserRouter(env, timeout, db, protectedRouter)
	NewServiceRouter(env, timeout, db, protectedRouter)
	//NewProfileRouter(env, timeout, db, protectedRouter)
	//NewTaskRouter(env, timeout, db, protectedRouter)
}

// NewOrganizationRouter registers organization endpoints
func NewOrganizationRouter(env *bootstrap.Env, timeout time.Duration, db *gorm.DB, group *gin.RouterGroup) {
	orgRepo := repository.NewOrganizationRepository(db)
	userLogRepo := repository.NewUserLogRepository(db)
	serviceRepo := repository.NewServiceRepository(db)
	orgUsecase := usecase.NewOrganizationUsecase(orgRepo, userLogRepo, serviceRepo)
	orgController := &controller.OrganizationController{
		OrganizationUsecase: orgUsecase,
		Env:                 env,
	}
	group.POST("/organization", orgController.CreateOrganization)
	group.PATCH("/organization/:id/reset-code", orgController.ResetOrganizationCode)
	group.GET("/organization/:id/users", orgController.GetUsersByOrganization)
	group.GET("/organization/:id/user-statistics", orgController.GetUserStatisticsByOrganization)
	group.GET("/organization/:id/service-categories", orgController.GetServiceCategoriesByOrganization)
	group.DELETE("/organization/:id", orgController.DeleteOrganization)
}
