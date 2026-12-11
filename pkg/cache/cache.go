package cache

import "github.com/gin-gonic/gin"

var cacheStore = make(map[string]interface{})

func HandleCache() gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.Request.Method != "GET" {
			c.Next()
			return
		}
		cacheKey := c.Request.RequestURI
		if cachedResponse, exists := cacheStore[cacheKey]; exists {
			c.JSON(200, cachedResponse)
			c.Abort()
			return
		}

		// Implement your cache handling logic here
		c.Next()
		if c.Writer.Status() == 200 {
			// StorecacheStore[cacheKey] = c.Writer.Body.Bytes()
			// create a copy of the body in order to store it in the cache
			// bodyCopy := make([]byte, c.Writer.Size())
			// copy(bodyCopy, c.Writer.Bytes())
			// cacheStore[cacheKey] = bodyCopy
		}
	}
}
