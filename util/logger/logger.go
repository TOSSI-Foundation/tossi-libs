// Copyright 2019 Communication Service/Software Laboratory, National Chiao Tung University (free5gc.org)
// SPDX-FileCopyrightText: 2024 Intel Corporation
// SPDX-FileCopyrightText: 2026 coRAN LABS Private Limited
// SPDX-FileCopyrightText: 2026 TOSSI Foundation
//
// SPDX-License-Identifier: Apache-2.0

package logger

import (
	"net"
	"net/http"
	"net/http/httputil"
	"os"
	"runtime/debug"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

var (
	log         *zap.Logger
	DrsmLog     *zap.SugaredLogger
	FsmLog      *zap.SugaredLogger
	MongoapiLog *zap.SugaredLogger
	UtilLog     *zap.SugaredLogger
	Util3GPPLog *zap.SugaredLogger
	atomicLevel zap.AtomicLevel
)

func init() {
	atomicLevel = zap.NewAtomicLevelAt(zap.InfoLevel)
	log = NewTossiLogger(atomicLevel)

	DrsmLog = log.Sugar().With("component", "LIB", "category", "DRSM")
	FsmLog = log.Sugar().With("component", "LIB", "category", "FSM")
	MongoapiLog = log.Sugar().With("component", "LIB", "category", "Mongoapi")
	UtilLog = log.Sugar().With("component", "LIB", "category", "Util")
	Util3GPPLog = log.Sugar().With("component", "LIB", "category", "Util3GPP")
}

func SetLogLevel(level zapcore.Level) {
	UtilLog.Infow("Log level set", "level", level)
	atomicLevel.SetLevel(level)
}

func NewGinWithZap(logger *zap.SugaredLogger) *gin.Engine {
	engine := gin.New()
	engine.Use(ginToZap(logger), ginRecover(logger))
	return engine
}

func ginToZap(logger *zap.SugaredLogger) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		raw := c.Request.URL.RawQuery

		c.Next()

		if raw != "" {
			path = path + "?" + raw
		}
		fields := []interface{}{"status", c.Writer.Status(), "client", c.ClientIP(),
			"took", time.Since(start).Round(time.Microsecond)}
		if msg := c.Errors.ByType(gin.ErrorTypePrivate).String(); msg != "" {
			fields = append(fields, "error", msg)
		}
		// one line per request: DEBUG when it succeeded (its handler logs what it did), INFO when it was refused,
		// WARN on a server error — so INFO shows events, not traffic
		line := c.Request.Method + " " + path
		switch st := c.Writer.Status(); {
		case st >= 500:
			logger.Warnw(line, fields...)
		case st >= 400:
			logger.Infow(line, fields...)
		default:
			logger.Debugw(line, fields...)
		}
	}
}

func ginRecover(logger *zap.SugaredLogger) gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if p := recover(); p != nil {
				var brokenPipe bool
				if ne, ok := p.(*net.OpError); ok {
					if se, ok := ne.Err.(*os.SyscallError); ok {
						if strings.Contains(strings.ToLower(se.Error()), "broken pipe") ||
							strings.Contains(strings.ToLower(se.Error()), "connection reset by peer") {
							brokenPipe = true
						}
					}
				}

				if logger != nil {
					stack := string(debug.Stack())
					if httpRequest, err := httputil.DumpRequest(c.Request, false); err != nil {
						logger.Errorw("Dump http request failed", "error", err)
					} else {
						headers := strings.Split(string(httpRequest), "\r\n")
						for idx, header := range headers {
							current := strings.Split(header, ":")
							if current[0] == "Authorization" {
								headers[idx] = current[0] + ": *"
							}
						}

						if brokenPipe {
							logger.Errorw("Gin recover failed", "p", Text(p), "http_request", string(httpRequest))
						} else if gin.IsDebugging() {
							logger.Errorw("[Debugging] panic:\n\n", "join", strings.Join(headers, "\r"), "p", Text(p), "stack", stack)
						} else {
							logger.Errorw("Panic", "p", Text(p), "stack", stack)
						}
					}
				}

				if brokenPipe {
					c.Error(p.(error)) // nolint: errcheck
					c.Abort()
				} else {
					c.AbortWithStatus(http.StatusInternalServerError)
				}
			}
		}()
		c.Next()
	}
}
