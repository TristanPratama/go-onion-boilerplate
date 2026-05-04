package routes

import (
	"go-onion-boilerplate/internal/container"
	httpHandler "go-onion-boilerplate/internal/handler/http"
	"go-onion-boilerplate/internal/handler/middleware"
	"go-onion-boilerplate/pkg/utils"

	"github.com/gin-contrib/gzip"
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

// @title           Go Onion Boilerplate
// @version         1.0
// @description     API for Go Onion Boilerplate project
// @termsOfService  http://swagger.io/terms/
// @host            127.0.0.1:8081
// @securityDefinitions.apikey JwtToken
// @in header
// @name Authorization
// @description JWT Authorization header using the Bearer scheme. Example: "Bearer {token}"
// @securityDefinitions.apikey CsrfToken
// @in header
// @name X-CSRF-Token
// @description CSRF token for form submissions
// @BasePath        /
func SetupRoutes(deps *container.Container) *gin.Engine {
	// Set gin mode
	if deps.Infra.Config.App.Mode == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.New()

	// Global middleware
	router.Use(middleware.LoggerMiddleware(deps.Infra.Logger))
	router.Use(gzip.Gzip(gzip.DefaultCompression))

	// CORS middleware
	if deps.Infra.Config.HTTP.CORSEnabled {
		router.Use(middleware.CORSMiddleware(deps.Infra.Config.HTTP))
	}

	// Rate limiting with Redis (distributed)
	if deps.Infra.Config.HTTP.RateLimitEnabled {
		router.Use(middleware.SetupRateLimiter(deps.Infra.Redis, deps.Infra.Config.HTTP))
	}

	// CSRF Protection
	if deps.Infra.Config.HTTP.CSRFEnabled {
		router.Use(middleware.CSRFMiddleware(deps.Infra.Config.HTTP))

		// CSRF token handler for non-API routes (if any)
		httpHandler.NewCSRFHandler(router.Group(""))
	}

	// Swagger documentation
	// swaggerHandler := ginSwagger.DisablingWrapHandler(swaggerFiles.Handler, "DISABLE_SWAGGER_HTTP_HANDLER")
	swaggerHandler := ginSwagger.WrapHandler(swaggerFiles.Handler, ginSwagger.PersistAuthorization(true))
	router.GET("/swagger/*any", swaggerHandler)

	// Health check
	router.GET("/healthz", func(c *gin.Context) {
		utils.ResponseSuccessWithMessage(c, "ok", nil)
	})

	// API v1 routes
	v1 := router.Group("/api/v1")
	{
		// Public routes
		public := v1.Group("")
		{
			setupAuthRoutes(public, deps)
		}

		// Protected routes (require authentication)
		protected := v1.Group("")
		protected.Use(middleware.AuthMiddleware(deps.Services.JWT, deps.Infra.Logger))
		{
			setupUserRoutes(protected, deps)
			setupTodoRoutes(protected, deps)
		}
	}

	return router
}

func setupAuthRoutes(v1 *gin.RouterGroup, deps *container.Container) {
	public := v1.Group("")

	public.POST("/signin", deps.HTTP.AuthHandler.SignIn)
	public.POST("/signup", deps.HTTP.AuthHandler.SignUp)
}

func setupUserRoutes(v1 *gin.RouterGroup, deps *container.Container) {
	public := v1.Group("/user")

	public.GET("/all", deps.HTTP.UserHandler.FindAll)
	public.GET("", deps.HTTP.UserHandler.List)
	public.POST("", deps.HTTP.UserHandler.Create)
	public.GET("/:id", deps.HTTP.UserHandler.GetByID)
	public.PUT("/:id", deps.HTTP.UserHandler.Update)
	public.DELETE("/:id", deps.HTTP.UserHandler.Delete)
}

func setupTodoRoutes(v1 *gin.RouterGroup, deps *container.Container) {
	protected := v1.Group("/todo")

	protected.GET("", deps.HTTP.TodoHandler.List)
	protected.GET("/:id", deps.HTTP.TodoHandler.GetByID)
	protected.POST("", deps.HTTP.TodoHandler.Create)
	protected.PUT("/:id", deps.HTTP.TodoHandler.Update)
	protected.DELETE("/:id", deps.HTTP.TodoHandler.Delete)
}
