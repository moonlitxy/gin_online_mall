package middleware

import (
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

var (
	// RequestDuration 定义请求持续时间的直方图，用于记录接口请求的处理时间。
	// 标签包括：method (HTTP 方法), path (请求路径), status (HTTP 状态码)。
	RequestDuration = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "http_request_duration_seconds",
			Help:    "Duration of HTTP requests.",
			Buckets: prometheus.DefBuckets, // 默认的直方图桶，可以根据需要自定义
		},
		[]string{"method", "path", "status"},
	)

	// RequestTotal 定义请求总数的计数器，用于记录接口请求的总量。
	// 标签包括：method (HTTP 方法), path (请求路径), status (HTTP 状态码)。
	RequestTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "http_request_total",
			Help: "Total number of HTTP requests.",
		},
		[]string{"method", "path", "status"},
	)

	// RequestErrorTotal 定义错误请求总数的计数器。
	// 标签包括：method (HTTP 方法), path (请求路径), status (HTTP 状态码)。
	RequestErrorTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "http_request_error_total",
			Help: "Total number of HTTP error requests.",
		},
		[]string{"method", "path", "status"},
	)
)

// PrometheusMiddleware 是一个 Gin 中间件，用于收集 HTTP 请求的 Prometheus 指标。
// 它会记录每个请求的持续时间、请求总数，并根据 HTTP 方法、路径和状态码进行分类。
func PrometheusMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		// 处理请求
		c.Next()

		// 请求处理完成后，收集指标
		status := strconv.Itoa(c.Writer.Status())
		method := c.Request.Method
		path := c.Request.URL.Path

		// 记录请求持续时间
		RequestDuration.WithLabelValues(method, path, status).Observe(time.Since(start).Seconds())
		// 增加请求总数
		RequestTotal.WithLabelValues(method, path, status).Inc()

		// 如果状态码是错误（>=400），则增加错误请求计数
		statusCode, _ := strconv.Atoi(status)
		if statusCode >= 400 {
			RequestErrorTotal.WithLabelValues(method, path, status).Inc()
		}
	}
}