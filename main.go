package main

import (
	"bytes"
	"compress/gzip"
	"fmt"
	"io"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

func done(c *gin.Context) {
	content, _ := c.GetQuery("content")
	s := http.StatusOK
	if status, _ := c.GetQuery("status"); status != "" {
		if iStatus, err := strconv.Atoi(status); err == nil {
			s = iStatus
		} else {
			fmt.Printf("err: %s", err.Error())
		}
	}
	if content != "" {
		fmt.Printf("%s", content)
		c.String(s, "%s", content)
	} else {
		c.Status(s)
	}
}

func get(c *gin.Context) {
	done(c)
}

func putAndPost(c *gin.Context) {
	body, _ := io.ReadAll(c.Request.Body)
	if c.GetHeader("Content-Encoding") == "gzip" {
		r := bytes.NewReader(body)
		gzreader, _ := gzip.NewReader(r)
		data, _ := io.ReadAll(gzreader)
		fmt.Printf("content (gzip): %s", data)
	} else {
		fmt.Printf("content: %s\n", body)
	}
	done(c)
}

func main() {
	r := gin.Default()
	r.Use(func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Next()
	})

	r.GET("/", get)
	r.POST("/", putAndPost)
	r.PUT("/", putAndPost)

	r.Run(":8000")
}
