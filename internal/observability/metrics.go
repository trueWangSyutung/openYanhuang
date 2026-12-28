package observability

import (
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

// Metrics 平台内置 Prometheus 指标
type Metrics struct {
	HTTPRequests        *prometheus.CounterVec
	HTTPRequestDuration *prometheus.HistogramVec
	DeviceEvents        prometheus.Counter
	ExperimentMetrics   prometheus.Counter
	WebSocketClients    prometheus.Gauge
	ConfigRequests      *prometheus.CounterVec
}

// New 创建默认注册指标
func New() *Metrics {
	return &Metrics{
		HTTPRequests: promauto.NewCounterVec(prometheus.CounterOpts{
			Namespace: "yanhuang", Subsystem: "http", Name: "requests_total",
		}, []string{"method", "route", "status"}),
		HTTPRequestDuration: promauto.NewHistogramVec(prometheus.HistogramOpts{
			Namespace: "yanhuang", Subsystem: "http", Name: "request_duration_seconds",
			Buckets: prometheus.DefBuckets,
		}, []string{"method", "route"}),
		DeviceEvents: promauto.NewCounter(prometheus.CounterOpts{
			Namespace: "yanhuang", Name: "device_events_total", Help: "Accepted device tracking events",
		}),
		ExperimentMetrics: promauto.NewCounter(prometheus.CounterOpts{
			Namespace: "yanhuang", Name: "experiment_metric_reports_total", Help: "Accepted experiment metric reports",
		}),
		WebSocketClients: promauto.NewGauge(prometheus.GaugeOpts{
			Namespace: "yanhuang", Name: "websocket_clients", Help: "Connected configuration push clients",
		}),
		ConfigRequests: promauto.NewCounterVec(prometheus.CounterOpts{
			Namespace: "yanhuang", Name: "config_requests_total", Help: "Client configuration requests",
		}, []string{"project_id", "environment"}),
	}
}

// Middleware 记录 HTTP 请求数量和延迟
func (m *Metrics) Middleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()
		route := c.FullPath()
		if route == "" {
			route = "unmatched"
		}
		status := strconv.Itoa(c.Writer.Status())
		m.HTTPRequests.WithLabelValues(c.Request.Method, route, status).Inc()
		m.HTTPRequestDuration.WithLabelValues(c.Request.Method, route).Observe(time.Since(start).Seconds())
	}
}

// Handler 返回 Prometheus 抓取端点
func Handler() gin.HandlerFunc {
	return gin.WrapH(promhttp.Handler())
}
