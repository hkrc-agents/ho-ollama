//go:build !harmonyos

package server

import "github.com/gin-gonic/gin"

func harmonyInferenceAdmission() gin.HandlerFunc { return func(c *gin.Context) { c.Next() } }
