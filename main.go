package main

import (
	"bytes"
	"compress/gzip"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

func wait(c *gin.Context) {
	stall, _ := c.GetQuery("stall")
	if stall != "" {
		if iStall, err := strconv.Atoi(stall); err == nil {
			time.Sleep(time.Millisecond * time.Duration(iStall))
		} else {
			fmt.Printf("err: %s", err.Error())
		}
	}
	c.Next()
}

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
}

func content(c *gin.Context) {
	body, _ := io.ReadAll(c.Request.Body)
	if c.GetHeader("Content-Encoding") == "gzip" {
		r := bytes.NewReader(body)
		gzreader, _ := gzip.NewReader(r)
		data, _ := io.ReadAll(gzreader)
		fmt.Printf("content (gzip): %s", data)
	} else {
		fmt.Printf("content: %s\n", body)
	}
	c.Next()
}

func main() {
	r := gin.Default()
	r.Use(func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Next()
	})

	r.GET("/*x", wait, get, done)
	r.POST("/*x", wait, content, done)
	r.PUT("/*x", wait, content, done)

	r.Run(":8000")
}
