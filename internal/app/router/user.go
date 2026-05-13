package router

import (
	"retail-pos-be/internal/app/handler"
	"retail-pos-be/internal/app/middleware"

	"github.com/labstack/echo/v4"
)

type user struct {
	server     *echo.Echo
	handlers   handler.Handlers
	middleware *middleware.CustomMiddleware
}

func newUser(server *echo.Echo, handlers handler.Handlers, middleware *middleware.CustomMiddleware) *user {
	return &user{
		server:     server,
		handlers:   handlers,
		middleware: middleware,
	}
}

func (h *user) initialize() {
	//User route group without audit trail
	g := h.server.Group("/api/v1/users")
	g.Use(h.middleware.JWTMiddleware)
	g.GET("/profile", middleware.HandlerWrapperJson(h.handlers.User.Profile)).Name = "Get User profile"
	g.GET("/permissions", middleware.HandlerWrapperJson(h.handlers.User.GetPermission)).Name = "Get permissions"
	g.GET("/permissions-groups", middleware.HandlerWrapperJson(h.handlers.User.GetPermission)).Name = "Get permissions"

	g2 := h.server.Group("/api/v1/users")
	g2.Use(h.middleware.JWTMiddleware)
	g2.Use(h.middleware.AuditTrailMiddleware)
	g2.GET("/all", middleware.HandlerWrapperJson(h.handlers.User.FindAll)).Name = "Find all users"
	g2.POST("/change-password", middleware.HandlerWrapperJson(h.handlers.User.ChangePassword)).Name = "Change password"
	g2.POST("/update-profile", middleware.HandlerWrapperJson(h.handlers.User.UpdateProfile)).Name = "Update Profile"
	g2.GET("/:ID", middleware.HandlerWrapperJson(h.handlers.User.FindByID), h.middleware.RBACMiddleware("1", "1")).Name = "Find User detail"
	g2.PUT("/:ID/role", middleware.HandlerWrapperJson(h.handlers.User.SetRole), h.middleware.RBACMiddleware("1", "2")).Name = "Set Role"
	g2.PUT("/:ID", middleware.HandlerWrapperJson(h.handlers.User.Update), h.middleware.RBACMiddleware("1", "3")).Name = "Update User"
	g2.GET("", middleware.HandlerWrapperJson(h.handlers.User.Find)).Name = "Find User"
	g2.POST("", middleware.HandlerWrapperJson(h.handlers.User.Create)).Name = "Create User"
}
