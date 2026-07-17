package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/mfb27/no-peek/auth"
	"github.com/mfb27/no-peek/db"
	"github.com/mfb27/no-peek/handlers"
	"github.com/mfb27/no-peek/scheduler"
)

func main() {
	database, err := db.Open("nopeek.db")
	if err != nil {
		log.Fatal(err)
	}
	defer database.Close()

	if err := db.RunMigrations(database); err != nil {
		log.Fatal(err)
	}

	stopScheduler := scheduler.Start(database, scheduler.Config{
		Interval:  10 * time.Second,
		BatchSize: 100,
	})

	jwtCfg := auth.NewConfig()

	r := gin.Default()

	// Public auth API
	authGroup := r.Group("/api/auth")
	{
		authGroup.POST("/register", handlers.Register(database, jwtCfg))
		authGroup.POST("/login", handlers.Login(database, jwtCfg))
		authGroup.POST("/logout", handlers.Logout())
	}

	// Public share API (no auth required)
	shareGroup := r.Group("/api/share")
	{
		shareGroup.GET("/questions/:token", handlers.ViewQuestionByShareToken(database))
	}

	// Protected API
	v1 := r.Group("/api/v1")
	v1.Use(handlers.AuthRequired(jwtCfg))
	{
		v1.GET("/me", handlers.GetMe(database))
		v1.GET("/questions", handlers.ListQuestions(database))
		v1.GET("/questions/all", handlers.ListAllQuestions(database))
		v1.GET("/questions/followed", handlers.ListFollowedQuestions(database))
		v1.POST("/questions", handlers.CreateQuestion(database))
		v1.POST("/questions/:id/follow", handlers.FollowQuestion(database))
		v1.DELETE("/questions/:id/follow", handlers.UnfollowQuestion(database))
		v1.GET("/questions/:id", handlers.ViewQuestion(database))
		v1.DELETE("/questions/:id", handlers.DeleteQuestion(database))
	}

	// Static files — no-cache in debug mode for easier development
	r.Use(func(c *gin.Context) {
		if gin.Mode() == gin.DebugMode {
			c.Header("Cache-Control", "no-cache, no-store, must-revalidate")
			c.Header("Pragma", "no-cache")
			c.Header("Expires", "0")
		}
		c.Next()
	})
	r.Static("/static", "./static")

	// SPA entry point
	r.NoRoute(func(c *gin.Context) {
		c.File("static/index.html")
	})

	srv := &http.Server{
		Addr:    ":8080",
		Handler: r,
	}

	go func() {
		log.Println("Server starting on http://localhost:8080")
		if err := srv.ListenAndServe(); err != http.ErrServerClosed {
			log.Fatal(err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down...")
	stopScheduler()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	srv.Shutdown(ctx)
}
