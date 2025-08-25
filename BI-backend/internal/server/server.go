package server

import (
    "fmt"
    "net/http"
    "time"

    "bi/internal/config"
    "bi/internal/store"

    "github.com/gin-gonic/gin"
)

func Run() {
    r := gin.Default()

    // init config
    config.Init()

    // init mysql & migrate
    if err := store.InitMySQL(); err != nil {
        panic(err)
    }
    if err := store.Migrate(); err != nil {
        panic(err)
    }

    registerRoutes(r)

    r.GET("/health", func(c *gin.Context) {
        c.JSON(http.StatusOK, gin.H{"status": "ok"})
    })

    addr := fmt.Sprintf(":%d", config.C.Port)
    s := &http.Server{
        Addr:           addr,
        Handler:        r,
        ReadTimeout:    10 * time.Second,
        WriteTimeout:   10 * time.Second,
        MaxHeaderBytes: 1 << 20,
    }

    if err := s.ListenAndServe(); err != nil && err != http.ErrServerClosed {
        panic(err)
    }
}