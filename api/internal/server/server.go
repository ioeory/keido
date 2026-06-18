package server

import (
	"database/sql"

	"github.com/gin-gonic/gin"
	"github.com/keido/keido/api/internal/config"
	"github.com/keido/keido/api/internal/handler"
	"github.com/keido/keido/api/internal/integration"
	"github.com/keido/keido/api/internal/middleware"
	"github.com/keido/keido/api/internal/model"
	"github.com/keido/keido/api/internal/storage"
)

func New(db *sql.DB, cfg *config.Config, store storage.Storage) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(gin.Recovery(), gin.Logger(), middleware.Auth(cfg))

	authH := &handler.AuthHandler{DB: db, Cfg: cfg}
	inviteH := &handler.InviteHandler{DB: db}
	postH := &handler.PostHandler{DB: db, Cfg: cfg}
	commentH := &handler.CommentHandler{DB: db, Cfg: cfg}
	annotationH := &handler.AnnotationHandler{DB: db}
	taskH := &handler.TaskHandler{DB: db}
	mediaH := &handler.MediaHandler{DB: db, Storage: store}
	adminH := &handler.AdminHandler{DB: db}
	userSettingsH := &handler.UserSettingsHandler{DB: db}
	integrationH := &handler.IntegrationHandler{DB: db, Telegram: integration.NewTelegramPublisher()}

	api := r.Group("/api")

	// Public
	api.GET("/posts", postH.ListPublic)
	api.GET("/posts/:slug", postH.GetBySlug)
	api.POST("/posts/:slug/unlock", postH.Unlock)
	api.GET("/comments", commentH.List)
	api.POST("/comments", commentH.Create)
	api.GET("/settings/public", adminH.PublicSettings)

	// Auth
	auth := api.Group("/auth")
	auth.POST("/register", authH.Register)
	auth.POST("/login", authH.Login)
	auth.POST("/logout", authH.Logout)
	auth.POST("/refresh", authH.Refresh)
	auth.GET("/me", middleware.RequireLogin(), authH.Me)
	auth.POST("/change-password", middleware.RequireLogin(), authH.ChangePassword)

	me := api.Group("/me", middleware.RequireLogin())
	me.GET("/settings", userSettingsH.Get)
	me.PUT("/settings", userSettingsH.Update)
	me.GET("/posts/:postId/annotations", annotationH.List)
	me.POST("/posts/:postId/annotations", annotationH.Create)
	me.PUT("/posts/:postId/annotations/:id", annotationH.Update)
	me.DELETE("/posts/:postId/annotations/:id", annotationH.Delete)
	me.GET("/integrations/im", integrationH.ListIM)
	me.PUT("/integrations/im/:provider", integrationH.UpdateIM)
	me.GET("/integrations/task-sync", integrationH.ListTaskSync)
	me.PUT("/integrations/task-sync/:provider", integrationH.UpdateTaskSync)
	me.POST("/integrations/task-sync/:provider/sync", integrationH.SyncTasks)

	api.POST("/webhooks/telegram/:userId", integrationH.TelegramWebhook)

	// Author (role >= author)
	author := api.Group("/author", middleware.RequireRole(model.RoleAuthor))
	author.GET("/posts", postH.List)
	author.GET("/posts/:id", postH.Get)
	author.POST("/posts", postH.Create)
	author.PUT("/posts/:id", postH.Update)
	author.DELETE("/posts/:id", postH.Delete)

	author.GET("/tasks", taskH.List)
	author.GET("/tasks/:id", taskH.Get)
	author.POST("/tasks", taskH.Create)
	author.PUT("/tasks/:id", taskH.Update)
	author.DELETE("/tasks/:id", taskH.Delete)

	author.POST("/media/upload", mediaH.Upload)
	author.GET("/media", mediaH.List)
	author.DELETE("/media/:id", mediaH.Delete)

	// Admin (role = admin)
	admin := api.Group("/admin", middleware.RequireRole(model.RoleAdmin))
	admin.GET("/posts", postH.List)
	admin.GET("/posts/:id", postH.Get)
	admin.POST("/posts", postH.Create)
	admin.PUT("/posts/:id", postH.Update)
	admin.DELETE("/posts/:id", postH.Delete)

	admin.GET("/tasks", taskH.List)
	admin.GET("/tasks/:id", taskH.Get)
	admin.POST("/tasks", taskH.Create)
	admin.PUT("/tasks/:id", taskH.Update)
	admin.DELETE("/tasks/:id", taskH.Delete)

	admin.GET("/comments", commentH.AdminList)
	admin.PUT("/comments/:id/approve", commentH.AdminApprove)
	admin.DELETE("/comments/:id", commentH.AdminDelete)

	admin.POST("/media/upload", mediaH.Upload)
	admin.GET("/media", mediaH.List)
	admin.DELETE("/media/:id", mediaH.Delete)

	admin.GET("/invites", inviteH.List)
	admin.POST("/invites", inviteH.Create)
	admin.DELETE("/invites/:id", inviteH.Delete)

	admin.GET("/users", adminH.ListUsers)
	admin.PUT("/users/:id", adminH.UpdateUser)
	admin.DELETE("/users/:id", adminH.DeleteUser)

	admin.GET("/settings", adminH.GetSettings)
	admin.PUT("/settings", adminH.UpdateSettings)

	// Media files (public)
	r.GET("/media/*filepath", mediaH.ServeMedia)

	return r
}
