package main

import (
	"time"

	"github.com/gin-gonic/gin"
	"github.com/lcylpzlz/ginx"
)

func main() {
	s := ginx.NewServer(ginx.Config{
		Mode:            ginx.ListenerModeTCP,
		Address:         ":8080",
		ShutdownTimeout: 30 * time.Second,
		RequestTimeout:  30 * time.Second,
	})

	s.RegisterRoute(ginx.Route{
		Method: "GET",
		Path:   "/ping",
		Handler: func(c *gin.Context) {
			c.JSON(200, ginx.StandardizedResponse{
				Code:      ginx.CodeSuccess,
				Msg:       "pong",
				RequestID: c.GetString("requestId"),
				Timestamp: time.Now().UnixMilli(),
			})
		},
	})

	if err := s.Start(); err != nil {
		panic(err)
	}
}
