package logger

import (
	"io"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	"gopkg.in/natefinch/lumberjack.v2"
)

var Log *logrus.Logger

// Custom hook for writing to different outputs with different formatters
type WriterHook struct {
	io.Writer
	Formatter logrus.Formatter
	LogLevels []logrus.Level
}

func (hook *WriterHook) Levels() []logrus.Level {
	return hook.LogLevels
}

func (hook *WriterHook) Fire(entry *logrus.Entry) error {
	line, err := hook.Formatter.Format(entry)
	if err != nil {
		return err
	}
	_, err = hook.Writer.Write(line)
	return err
}

func InitLogger() {
	Log = logrus.New()

	// Set output to stdout and file
	// Set output to stdout
	Log.SetOutput(os.Stdout)

	// Set log level
	Log.SetLevel(logrus.InfoLevel)

	// Set formatter for console output (with colors)
	Log.SetFormatter(&logrus.TextFormatter{
		FullTimestamp:   true,
		TimestampFormat: "2006-01-02 15:04:05.000",
		ForceColors:     true,
	})

	// Add a hook to write logs to file in JSON format
	Log.AddHook(&WriterHook{
		Writer: &lumberjack.Logger{
			Filename:   "logs/app.log",
			MaxSize:    10,   // megabytes
			MaxBackups: 3,    // number of old log files to retain
			MaxAge:     28,   // days
			Compress:   true, // compress old log files
		},
		LogLevels: logrus.AllLevels,
		Formatter: &logrus.JSONFormatter{
			TimestampFormat: "2006-01-02 15:04:05.000",
		},
	})
}

// GinLogger returns a gin.HandlerFunc (middleware) that logs requests using Logrus.
func GinLogger() gin.HandlerFunc {
	return func(c *gin.Context) {
		startTime := time.Now()

		// Process request
		c.Next()

		// Log after request
		latency := time.Since(startTime)
		statusCode := c.Writer.Status()
		clientIP := c.ClientIP()
		method := c.Request.Method
		path := c.Request.URL.Path
		userAgent := c.Request.UserAgent()
		errors := c.Errors.ByType(gin.ErrorTypePrivate).String()

		Log.WithFields(logrus.Fields{
			"status_code": statusCode,
			"latency":     latency,
			"client_ip":   clientIP,
			"method":      method,
			"path":        path,
			"user_agent":  userAgent,
			"errors":      errors,
		}).Infof("GIN request: %s %s", method, path)
	}
}
