package router

import (
	"_go/internal/auth"
	"_go/internal/cache"
	"_go/internal/config"
	"_go/internal/handlers"
	"_go/internal/logger"

	"github.com/gin-gonic/gin"
	"github.com/swaggo/http-swagger/v2"
	"gorm.io/gorm"
)

func New(log *logger.Logger, cfg config.Config, rds *cache.Redis, db *gorm.DB) *gin.Engine {
	g := gin.New()
	g.Use(logger.Gin(log), gin.Recovery())
	g.StaticFile("/openapi/doc.json", "./swagger/swagger.json")
	g.GET("/swagger/*any", gin.WrapH(httpSwagger.Handler(httpSwagger.URL("http://localhost:"+cfg.Port+"/openapi/doc.json"))))
	ah := handlers.NewAuthHandler(db, rds, cfg, log)
	v1 := g.Group("/api/v1")
	v1.POST("/auth/signup", ah.Signup)
	v1.POST("/auth/login", ah.Login)
	authGroup := v1.Group("/auth", auth.Middleware(cfg, rds))
	authGroup.POST("/logout", ah.Logout)
	authGroup.GET("/me", ah.Me)
	return g
}
