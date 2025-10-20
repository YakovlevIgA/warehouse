package api

import (
	fromproto "github.com/YakovlevIgA/authService/protos/gen/proto"
	"github.com/gin-contrib/cors"
	"github.com/wb-go/wbf/ginext"
	"google.golang.org/grpc/status"
	"net/http"
	"seventhOne/cmd/middleware"
	"seventhOne/internal/service"
)

type Routers struct {
	Service    service.Service
	AuthClient fromproto.AuthServiceClient
}

func NewRouters(r *Routers) *ginext.Engine {
	app := ginext.New("release")

	app.Use(middleware.LoggingMiddleware())
	app.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:3000", "http://localhost:8080"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		AllowCredentials: true,
	}))

	app.Static("/static", "./frontend/static")

	app.GET("/", func(c *ginext.Context) { c.File("./frontend/login.html") })
	app.GET("/login", func(c *ginext.Context) { c.File("./frontend/login.html") })
	app.GET("/main", func(c *ginext.Context) { c.File("./frontend/main.html") })

	app.NoRoute(func(c *ginext.Context) { c.File("./frontend/login.html") })

	publicGroup := app.Group("/v1")
	publicGroup.POST("/register", func(c *ginext.Context) {
		var req struct {
			Username string `json:"username"`
			Password string `json:"password"`
			Email    string `json:"email"`
			Role     string `json:"role"`
		}
		if err := c.BindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, ginext.H{"error": "invalid request"})
			return
		}

		resp, err := r.AuthClient.Register(c.Request.Context(), &fromproto.RegisterRequest{
			Username: req.Username,
			Password: req.Password,
			Email:    req.Email,
			Role:     req.Role,
		})
		if err != nil {
			st := status.Convert(err)
			c.JSON(http.StatusBadRequest, ginext.H{"error": st.Message()})
			return
		}

		c.JSON(http.StatusOK, ginext.H{"message": resp.Message})
	})

	publicGroup.POST("/login", func(c *ginext.Context) {
		var req struct {
			Username string `json:"username"`
			Password string `json:"password"`
		}
		if err := c.BindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, ginext.H{"error": "invalid request"})
			return
		}

		resp, err := r.AuthClient.Login(c.Request.Context(), &fromproto.LoginRequest{
			Username: req.Username,
			Password: req.Password,
		})
		if err != nil {
			st := status.Convert(err)
			c.JSON(http.StatusUnauthorized, ginext.H{"error": st.Message()})
			return
		}

		c.JSON(http.StatusOK, ginext.H{
			"access_token":  resp.AccessToken,
			"refresh_token": resp.RefreshToken,
			"role":          resp.Role,
		})
	})

	publicGroup.POST("/refresh", func(c *ginext.Context) {
		var req struct {
			AccessToken  string `json:"access_token"`
			RefreshToken string `json:"refresh_token"`
		}
		if err := c.BindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, ginext.H{"error": "invalid request"})
			return
		}

		resp, err := r.AuthClient.Refresh(c.Request.Context(), &fromproto.RefreshRequest{
			AccessToken:  req.AccessToken,
			RefreshToken: req.RefreshToken,
		})
		if err != nil {
			st := status.Convert(err)
			c.JSON(http.StatusUnauthorized, ginext.H{"error": st.Message()})
			return
		}

		c.JSON(http.StatusOK, ginext.H{
			"access_token":  resp.AccessToken,
			"refresh_token": resp.RefreshToken,
			"role":          resp.Role,
		})
	})

	protectedGroup := app.Group("/v1")
	protectedGroup.Use(middleware.AuthMiddleware(r.AuthClient))

	protectedGroup.POST("/items", middleware.RoleMiddleware("admin", "manager"), r.Service.CreateItem)
	protectedGroup.GET("/items", middleware.RoleMiddleware("admin", "manager", "user"), r.Service.GetItems)
	protectedGroup.PUT("/items/:id", middleware.RoleMiddleware("admin", "manager"), r.Service.UpdateItem)
	protectedGroup.DELETE("/items/:id", middleware.RoleMiddleware("admin"), r.Service.DeleteItem)
	protectedGroup.GET("/items/:id/history", middleware.RoleMiddleware("admin", "manager", "user"), r.Service.GetItemHistory)

	return app
}
