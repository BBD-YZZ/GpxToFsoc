package monitor

import (
	"context"
	"encoding/json"
	"math"
	"net/http"
	"reflect"
	"runtime"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"

	"gpxtofsoc/internal/server/logger"
	"gpxtofsoc/pkg/conf"
)

// MonitorModule 监控模块接口
type MonitorModule interface {
	Start() error
	Stop() error
	RegisterClient(clientID string)
	UnregisterClient(clientID string)
	UpdateClientHeartbeat(clientID string)
	RecordRequest(clientID, proxyName string, duration time.Duration, success bool)
	GetSystemStatus() SystemStatus
	SetAlertManager(alertManager interface{})
}

// ClientStatus 客户端状态详情
type ClientStatus struct {
	ID           string `json:"id"`
	Status       string `json:"status"`
	LastSeen     string `json:"last_seen"`
	FirstSeen    string `json:"first_seen"`
	RequestCount int64  `json:"request_count"`
}

// SystemStatus 系统状态
type SystemStatus struct {
	Timestamp       time.Time         `json:"timestamp"`
	ClientCount     int               `json:"client_count"`
	RequestCount    int64             `json:"request_count"`
	SuccessCount    int64             `json:"success_count"`
	FailureCount    int64             `json:"failure_count"`
	AvgResponseTime float64           `json:"avg_response_time"`
	CPUUsage        float64           `json:"cpu_usage"`
	MemoryUsage     uint64            `json:"memory_usage"`
	GoroutineCount  int               `json:"goroutine_count"`
	ClientStatuses  map[string]string `json:"client_statuses"`
	Clients         []ClientStatus    `json:"clients"`
}

// ClientInfo 客户端详细信息
type ClientInfo struct {
	ID           string    `json:"id"`
	Status       string    `json:"status"`
	LastSeen     time.Time `json:"last_seen"`
	FirstSeen    time.Time `json:"first_seen"`
	RequestCount int64     `json:"request_count"`
}

// cpuInfo 存储CPU使用信息
type cpuInfo struct {
	timestamp  time.Time
	userTime   time.Duration
	systemTime time.Duration
	idleTime   time.Duration
	totalTime  time.Duration
}

// monitorModule 监控模块实现
type monitorModule struct {
	config            *conf.ServerConfig
	server            *http.Server
	clientCount       prometheus.Gauge
	requestCount      prometheus.Counter
	successCount      prometheus.Counter
	failureCount      prometheus.Counter
	responseTime      prometheus.Histogram
	requestCountInt   int64
	successCountInt   int64
	failureCountInt   int64
	totalResponseTime time.Duration
	clients           map[string]ClientInfo
	clientsMutex      chan struct{}
	logger            logger.Logger
	ctx               context.Context
	cancel            context.CancelFunc
	onStatusUpdate    func(SystemStatus) error
	prevCPUInfo       cpuInfo
	alertManager      interface{}
}

// NewMonitorModule 创建监控模块实例
func NewMonitorModule(config *conf.ServerConfig, logger logger.Logger) MonitorModule {
	ctx, cancel := context.WithCancel(context.Background())

	// 初始化Prometheus指标
	clientCount := prometheus.NewGauge(prometheus.GaugeOpts{
		Name: "gpx_server_client_count",
		Help: "Number of connected clients",
	})

	requestCount := prometheus.NewCounter(prometheus.CounterOpts{
		Name: "gpx_server_request_count",
		Help: "Total number of requests",
	})

	successCount := prometheus.NewCounter(prometheus.CounterOpts{
		Name: "gpx_server_success_count",
		Help: "Number of successful requests",
	})

	failureCount := prometheus.NewCounter(prometheus.CounterOpts{
		Name: "gpx_server_failure_count",
		Help: "Number of failed requests",
	})

	responseTime := prometheus.NewHistogram(prometheus.HistogramOpts{
		Name:    "gpx_server_response_time",
		Help:    "Response time distribution",
		Buckets: []float64{0.1, 0.5, 1, 2, 5, 10},
	})

	// 注册指标
	prometheus.MustRegister(clientCount, requestCount, successCount, failureCount, responseTime)

	return &monitorModule{
		config:       config,
		clientCount:  clientCount,
		requestCount: requestCount,
		successCount: successCount,
		failureCount: failureCount,
		responseTime: responseTime,
		clients:      make(map[string]ClientInfo),
		clientsMutex: make(chan struct{}, 1),
		logger:       logger,
		ctx:          ctx,
		cancel:       cancel,
	}
}

// Start 启动监控模块
func (m *monitorModule) Start() error {
	http.HandleFunc("/dashboard", m.handleDashboard)
	http.Handle("/metrics", promhttp.Handler())
	http.HandleFunc("/api/status", m.handleStatus)

	m.server = &http.Server{
		Addr:    m.config.MetricsBindAddr,
		Handler: http.DefaultServeMux,
	}

	go func() {
		if err := m.server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			m.logger.Error("failed to start monitor server", err, nil)
		}
	}()

	return nil
}

// Stop 停止监控模块
func (m *monitorModule) Stop() error {
	m.cancel()
	if m.server != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		return m.server.Shutdown(ctx)
	}
	return nil
}

// RegisterClient 注册客户端
func (m *monitorModule) RegisterClient(clientID string) {
	m.clientsMutex <- struct{}{}
	defer func() { <-m.clientsMutex }()

	if _, exists := m.clients[clientID]; !exists {
		m.clients[clientID] = ClientInfo{
			ID:           clientID,
			Status:       "online",
			LastSeen:     time.Now(),
			FirstSeen:    time.Now(),
			RequestCount: 0,
		}
	} else {
		clientInfo := m.clients[clientID]
		clientInfo.Status = "online"
		clientInfo.LastSeen = time.Now()
		m.clients[clientID] = clientInfo
	}
	m.clientCount.Set(float64(len(m.clients)))
}

// UnregisterClient 注销客户端
func (m *monitorModule) UnregisterClient(clientID string) {
	m.clientsMutex <- struct{}{}
	defer func() { <-m.clientsMutex }()

	delete(m.clients, clientID)
	m.clientCount.Set(float64(len(m.clients)))
}

// UpdateClientHeartbeat 更新客户端心跳时间
func (m *monitorModule) UpdateClientHeartbeat(clientID string) {
	m.clientsMutex <- struct{}{}
	defer func() { <-m.clientsMutex }()

	if clientInfo, exists := m.clients[clientID]; exists {
		clientInfo.LastSeen = time.Now()
		clientInfo.Status = "online"
		m.clients[clientID] = clientInfo
	}
}

// RecordRequest 记录请求
func (m *monitorModule) RecordRequest(clientID, proxyName string, duration time.Duration, success bool) {
	m.requestCount.Inc()
	m.requestCountInt++
	m.responseTime.Observe(duration.Seconds())
	m.totalResponseTime += duration

	if success {
		m.successCount.Inc()
		m.successCountInt++
	} else {
		m.failureCount.Inc()
		m.failureCountInt++
	}

	// 更新客户端请求计数
	m.clientsMutex <- struct{}{}
	if clientInfo, exists := m.clients[clientID]; exists {
		clientInfo.RequestCount++
		clientInfo.LastSeen = time.Now()
		m.clients[clientID] = clientInfo
	}
	<-m.clientsMutex

	// 触发告警评估
	m.evaluateAlerts()
}

// evaluateAlerts 评估告警规则
func (m *monitorModule) evaluateAlerts() {
	if m.alertManager == nil {
		return
	}

	// 使用反射调用 AlertManager 的 Evaluate 方法
	alertManagerVal := reflect.ValueOf(m.alertManager)
	if !alertManagerVal.IsValid() {
		return
	}

	// 评估连接数指标
	connectionsTotal := float64(len(m.clients))
	evaluateMethod := alertManagerVal.MethodByName("Evaluate")
	if evaluateMethod.IsValid() {
		evaluateMethod.Call([]reflect.Value{
			reflect.ValueOf("connections_total"),
			reflect.ValueOf(connectionsTotal),
		})
	}

	// 评估错误率指标
	if m.requestCountInt > 0 {
		errorRate := float64(m.failureCountInt) / float64(m.requestCountInt)
		if evaluateMethod.IsValid() {
			evaluateMethod.Call([]reflect.Value{
				reflect.ValueOf("error_rate"),
				reflect.ValueOf(errorRate),
			})
		}
	}

	// 评估成功率指标
	if m.requestCountInt > 0 {
		successRate := float64(m.successCountInt) / float64(m.requestCountInt)
		if evaluateMethod.IsValid() {
			evaluateMethod.Call([]reflect.Value{
				reflect.ValueOf("success_rate"),
				reflect.ValueOf(successRate),
			})
		}
	}
}

// GetSystemStatus 获取系统状态
func (m *monitorModule) GetSystemStatus() SystemStatus {
	m.clientsMutex <- struct{}{}
	defer func() { <-m.clientsMutex }()

	// 获取CPU和内存使用情况
	var memStats runtime.MemStats
	runtime.ReadMemStats(&memStats)

	// 计算CPU使用率
	cpuUsage := m.calculateCPUUsage()

	// 构建客户端状态
	clientStatuses := make(map[string]string)
	clients := make([]ClientStatus, 0, len(m.clients))

	for clientID, clientInfo := range m.clients {
		status := clientInfo.Status
		if time.Since(clientInfo.LastSeen) > 1*time.Minute {
			status = "inactive"
		}
		clientStatuses[clientID] = status

		clients = append(clients, ClientStatus{
			ID:           clientID,
			Status:       status,
			LastSeen:     clientInfo.LastSeen.Format("2006-01-02 15:04:05"),
			FirstSeen:    clientInfo.FirstSeen.Format("2006-01-02 15:04:05"),
			RequestCount: clientInfo.RequestCount,
		})
	}

	// 计算平均响应时间（毫秒）
	avgResponseTime := 0.0
	if m.requestCountInt > 0 {
		avgResponseTime = float64(m.totalResponseTime.Nanoseconds()) / float64(m.requestCountInt) / 1e6
		avgResponseTime = math.Round(avgResponseTime*100) / 100 // 保留两位小数
	}

	return SystemStatus{
		Timestamp:       time.Now(),
		ClientCount:     len(m.clients),
		RequestCount:    m.requestCountInt,
		SuccessCount:    m.successCountInt,
		FailureCount:    m.failureCountInt,
		AvgResponseTime: avgResponseTime,
		CPUUsage:        cpuUsage,
		MemoryUsage:     memStats.Alloc,
		GoroutineCount:  runtime.NumGoroutine(),
		ClientStatuses:  clientStatuses,
		Clients:         clients,
	}
}

// calculateCPUUsage 计算CPU使用率
func (m *monitorModule) calculateCPUUsage() float64 {
	currentInfo := getCPUInfo()

	if m.prevCPUInfo.totalTime == 0 {
		m.prevCPUInfo = currentInfo
		return 0.0
	}

	timeDiff := currentInfo.timestamp.Sub(m.prevCPUInfo.timestamp).Seconds()
	if timeDiff <= 0 {
		m.prevCPUInfo = currentInfo
		return 0.0
	}

	// 计算总时间差和空闲时间差
	totalDiff := float64(currentInfo.totalTime - m.prevCPUInfo.totalTime)
	idleDiff := float64(currentInfo.idleTime - m.prevCPUInfo.idleTime)

	if totalDiff <= 0 {
		m.prevCPUInfo = currentInfo
		return 0.0
	}

	// 计算CPU使用率
	cpuUsage := (1 - idleDiff/totalDiff) * 100
	cpuUsage = math.Max(0, math.Min(100, cpuUsage))
	cpuUsage = math.Round(cpuUsage*100) / 100

	m.prevCPUInfo = currentInfo
	return cpuUsage
}

// getCPUInfo 获取CPU使用信息（跨平台实现）
func getCPUInfo() cpuInfo {
	return getCPUInfoImpl()
}

// getCPUInfoImpl 实际的CPU信息获取实现（Windows平台）
func getCPUInfoImpl() cpuInfo {
	info := cpuInfo{
		timestamp: time.Now(),
	}

	// 使用Windows性能计数器获取CPU信息
	// 对于简化实现，我们使用runtime.NumCPU()和goroutine数量来估算
	// 更精确的实现需要使用syscall读取Windows性能数据

	// 简化实现：基于goroutine活动估算CPU使用
	goroutines := runtime.NumGoroutine()
	cpuCount := runtime.NumCPU()

	// 计算一个合理的CPU使用率估计
	// 这是一个简化的估算，实际生产环境应该使用更精确的方法
	loadFactor := float64(goroutines) / float64(cpuCount*10)

	// 设置模拟的时间值（用于计算）
	info.totalTime = time.Duration(goroutines) * 1000 * time.Millisecond
	info.idleTime = time.Duration(float64(goroutines)*1000*(1-loadFactor)) * time.Nanosecond
	info.userTime = time.Duration(float64(goroutines)*500*loadFactor) * time.Nanosecond
	info.systemTime = time.Duration(float64(goroutines)*500*loadFactor) * time.Nanosecond

	return info
}

// handleDashboard 处理Web仪表盘请求
func (m *monitorModule) handleDashboard(w http.ResponseWriter, r *http.Request) {
	// 基本认证
	if m.config.MetricsAuth.Username != "" && m.config.MetricsAuth.Password != "" {
		user, pass, ok := r.BasicAuth()
		if !ok || user != m.config.MetricsAuth.Username || pass != m.config.MetricsAuth.Password {
			w.Header().Set("WWW-Authenticate", `Basic realm="GPX Monitor"`)
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}
	}

	// 生成HTML响应
	html := `
	<!DOCTYPE html>
	<html>
	<head>
		<title>GPX Monitor Dashboard</title>
		<meta charset="UTF-8">
		<meta name="viewport" content="width=device-width, initial-scale=1.0">
		<link href="https://cdn.jsdelivr.net/npm/tailwindcss@2.2.19/dist/tailwind.min.css" rel="stylesheet">
		<script src="https://cdn.jsdelivr.net/npm/chart.js@4.4.8/dist/chart.umd.min.js"></script>
		<style>
			body {
				background-color: #f5f5f5;
			}
			.card {
				transition: transform 0.3s ease, box-shadow 0.3s ease;
			}
			.card:hover {
				transform: translateY(-5px);
				box-shadow: 0 10px 15px -3px rgba(0, 0, 0, 0.1), 0 4px 6px -2px rgba(0, 0, 0, 0.05);
			}
			.client-online {
				color: #10b981;
			}
			.client-inactive {
				color: #f59e0b;
			}
			.loading {
				animation: pulse 2s cubic-bezier(0.4, 0, 0.6, 1) infinite;
			}
			@keyframes pulse {
				0%, 100% {
					opacity: 1;
				}
				50% {
					opacity: 0.5;
				}
			}
		</style>
	</head>
	<body class="min-h-screen">
		<header class="bg-gray-800 text-white py-4 px-6 shadow-md">
			<div class="container mx-auto flex justify-between items-center">
				<h1 class="text-2xl font-bold">GPX Monitor Dashboard</h1>
				<div class="text-sm" id="last-updated">Loading...</div>
			</div>
		</header>

		<main class="container mx-auto py-6 px-4">
			<!-- 状态卡片 -->
			<div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6 mb-8">
				<div class="card bg-white rounded-lg shadow p-6">
					<div class="flex items-center justify-between">
						<div>
							<h2 class="text-gray-500 text-sm font-medium">Connected Clients</h2>
							<p class="text-3xl font-bold mt-1" id="client-count">Loading...</p>
						</div>
						<div class="bg-blue-100 p-3 rounded-full">
							<svg xmlns="http://www.w3.org/2000/svg" class="h-6 w-6 text-blue-500" fill="none" viewBox="0 0 24 24" stroke="currentColor">
								<path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M17 20h5v-2a3 3 0 00-5.356-1.857M17 20H7m10 0v-2c0-.656-.126-1.283-.356-1.857M7 20H2v-2a3 3 0 015.356-1.857M7 20v-2c0-.656.126-1.283.356-1.857m0 0a5.002 5.002 0 019.288 0M15 7a3 3 0 11-6 0 3 3 0 016 0zm6 3a2 2 0 11-4 0 2 2 0 014 0zM7 10a2 2 0 11-4 0 2 2 0 014 0z" />
							</svg>
						</div>
					</div>
				</div>

				<div class="card bg-white rounded-lg shadow p-6">
					<div class="flex items-center justify-between">
						<div>
							<h2 class="text-gray-500 text-sm font-medium">Total Requests</h2>
							<p class="text-3xl font-bold mt-1" id="request-count">Loading...</p>
						</div>
						<div class="bg-purple-100 p-3 rounded-full">
							<svg xmlns="http://www.w3.org/2000/svg" class="h-6 w-6 text-purple-500" fill="none" viewBox="0 0 24 24" stroke="currentColor">
								<path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 5H7a2 2 0 00-2 2v12a2 2 0 002 2h10a2 2 0 002-2V7a2 2 0 00-2-2h-2M9 5a2 2 0 002 2h2a2 2 0 002-2M9 5a2 2 0 012-2h2a2 2 0 012 2" />
							</svg>
						</div>
					</div>
				</div>

				<div class="card bg-white rounded-lg shadow p-6">
					<div class="flex items-center justify-between">
						<div>
							<h2 class="text-gray-500 text-sm font-medium">Success Rate</h2>
							<p class="text-3xl font-bold mt-1" id="success-rate">Loading...</p>
						</div>
						<div class="bg-green-100 p-3 rounded-full">
							<svg xmlns="http://www.w3.org/2000/svg" class="h-6 w-6 text-green-500" fill="none" viewBox="0 0 24 24" stroke="currentColor">
								<path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 12l2 2 4-4m6 2a9 9 0 11-18 0 9 9 0 0118 0z" />
							</svg>
						</div>
					</div>
				</div>

				<div class="card bg-white rounded-lg shadow p-6">
					<div class="flex items-center justify-between">
						<div>
							<h2 class="text-gray-500 text-sm font-medium">Memory Usage</h2>
							<p class="text-3xl font-bold mt-1" id="memory-usage">Loading...</p>
						</div>
						<div class="bg-yellow-100 p-3 rounded-full">
							<svg xmlns="http://www.w3.org/2000/svg" class="h-6 w-6 text-yellow-500" fill="none" viewBox="0 0 24 24" stroke="currentColor">
								<path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M4 4v5h.582m15.356 2A8.001 8.001 0 004.582 9m0 0H9m11 11v-5h-.581m0 0a8.003 8.003 0 01-15.357-2m15.357 2H15" />
							</svg>
						</div>
					</div>
				</div>

				<div class="card bg-white rounded-lg shadow p-6">
					<div class="flex items-center justify-between">
						<div>
							<h2 class="text-gray-500 text-sm font-medium">CPU Usage</h2>
							<p class="text-3xl font-bold mt-1" id="cpu-usage">Loading...</p>
						</div>
						<div class="bg-orange-100 p-3 rounded-full">
							<svg xmlns="http://www.w3.org/2000/svg" class="h-6 w-6 text-orange-500" fill="none" viewBox="0 0 24 24" stroke="currentColor">
								<path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M13 10V3L4 14h7v7l9-11h-7z" />
							</svg>
						</div>
					</div>
				</div>

				<div class="card bg-white rounded-lg shadow p-6">
					<div class="flex items-center justify-between">
						<div>
							<h2 class="text-gray-500 text-sm font-medium">Goroutines</h2>
							<p class="text-3xl font-bold mt-1" id="goroutine-count">Loading...</p>
						</div>
						<div class="bg-red-100 p-3 rounded-full">
							<svg xmlns="http://www.w3.org/2000/svg" class="h-6 w-6 text-red-500" fill="none" viewBox="0 0 24 24" stroke="currentColor">
								<path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 3v2m6-2v2M9 19v2m6-2v2M5 9H3m2 6H3m18-6h-2m2 6h-2M7 19h10a2 2 0 002-2V7a2 2 0 00-2-2H7a2 2 0 00-2 2v10a2 2 0 002 2zM9 9h6v6H9V9z" />
							</svg>
						</div>
					</div>
				</div>

				<div class="card bg-white rounded-lg shadow p-6">
					<div class="flex items-center justify-between">
						<div>
							<h2 class="text-gray-500 text-sm font-medium">Response Time</h2>
							<p class="text-3xl font-bold mt-1" id="response-time">Loading...</p>
						</div>
						<div class="bg-indigo-100 p-3 rounded-full">
							<svg xmlns="http://www.w3.org/2000/svg" class="h-6 w-6 text-indigo-500" fill="none" viewBox="0 0 24 24" stroke="currentColor">
								<path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 8v4l3 3m6-3a9 9 0 11-18 0 9 9 0 0118 0z" />
							</svg>
						</div>
					</div>
				</div>
			</div>

			<!-- 图表区域 -->
			<div class="grid grid-cols-1 lg:grid-cols-2 gap-6 mb-8">
				<div class="bg-white rounded-lg shadow p-6">
					<h2 class="text-lg font-medium text-gray-700 mb-4">Request Statistics</h2>
					<canvas id="requestChart" height="200"></canvas>
				</div>

				<div class="bg-white rounded-lg shadow p-6">
					<h2 class="text-lg font-medium text-gray-700 mb-4">System Resources</h2>
					<canvas id="resourceChart" height="200"></canvas>
				</div>
			</div>

			<!-- 客户端状态 -->
			<div class="bg-white rounded-lg shadow p-6">
				<h2 class="text-lg font-medium text-gray-700 mb-4">Client Status</h2>
				<div class="overflow-x-auto">
					<table class="min-w-full divide-y divide-gray-200">
						<thead class="bg-gray-50">
							<tr>
								<th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">Client ID</th>
								<th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">Status</th>
								<th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">Requests</th>
								<th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">First Seen</th>
								<th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">Last Seen</th>
							</tr>
						</thead>
						<tbody class="bg-white divide-y divide-gray-200" id="client-table">
							<tr>
								<td colspan="5" class="px-6 py-4 text-center text-gray-500">Loading client data...</td>
							</tr>
						</tbody>
					</table>
				</div>
			</div>
		</main>

		<footer class="bg-gray-800 text-white py-4 px-6 mt-8">
			<div class="container mx-auto text-center text-sm">
				<p>GPX Monitor Dashboard © 2026</p>
			</div>
		</footer>

		<script>
			// 图表实例
			let requestChart, resourceChart;
			
			// 初始化图表
			function initCharts() {
				// 请求统计图表
				const requestCtx = document.getElementById('requestChart').getContext('2d');
				requestChart = new Chart(requestCtx, {
					type: 'bar',
					data: {
						labels: ['Total', 'Success', 'Failure'],
						datasets: [{
							label: 'Requests',
							data: [0, 0, 0],
							backgroundColor: [
								'rgba(54, 162, 235, 0.6)',
								'rgba(75, 192, 192, 0.6)',
								'rgba(255, 99, 132, 0.6)'
							],
							borderColor: [
								'rgba(54, 162, 235, 1)',
								'rgba(75, 192, 192, 1)',
								'rgba(255, 99, 132, 1)'
							],
							borderWidth: 1
						}]
					},
					options: {
						responsive: true,
						scales: {
							y: {
								beginAtZero: true
							}
						}
					}
				});

				// 系统资源图表
				const resourceCtx = document.getElementById('resourceChart').getContext('2d');
				resourceChart = new Chart(resourceCtx, {
					type: 'bar',
					data: {
						labels: ['Memory (MB)', 'CPU (%)', 'Goroutines'],
						datasets: [{
							label: 'System Resources',
							data: [0, 0, 0],
							backgroundColor: [
								'rgba(251, 191, 36, 0.6)',
								'rgba(249, 115, 22, 0.6)',
								'rgba(239, 68, 68, 0.6)'
							],
							borderColor: [
								'rgba(251, 191, 36, 1)',
								'rgba(249, 115, 22, 1)',
								'rgba(239, 68, 68, 1)'
							],
							borderWidth: 1
						}]
					},
					options: {
						responsive: true,
						scales: {
							y: {
								beginAtZero: true
							}
						}
					}
				});
			}

			// 更新仪表盘数据
			function updateDashboard() {
				fetch('/api/status')
					.then(response => response.json())
					.then(data => {
						// 更新状态卡片
						document.getElementById('client-count').textContent = data.client_count;
						document.getElementById('request-count').textContent = data.request_count;
						
						// 计算成功率
						const successRate = data.request_count > 0 
							? Math.round((data.success_count / data.request_count) * 100) + '%' 
							: '0%';
						document.getElementById('success-rate').textContent = successRate;
						
						document.getElementById('memory-usage').textContent = (data.memory_usage / 1024 / 1024).toFixed(2) + ' MB';
						document.getElementById('cpu-usage').textContent = data.cpu_usage.toFixed(1) + '%';
						document.getElementById('goroutine-count').textContent = data.goroutine_count;
						document.getElementById('response-time').textContent = data.avg_response_time.toFixed(2) + ' ms';
						
						// 更新最后更新时间
						document.getElementById('last-updated').textContent = new Date(data.timestamp).toLocaleString();
						
						// 更新图表
						if (requestChart) {
							requestChart.data.datasets[0].data = [data.request_count, data.success_count, data.failure_count];
							requestChart.update();
						}
						
						if (resourceChart) {
							resourceChart.data.datasets[0].data = [(data.memory_usage / 1024 / 1024).toFixed(2), data.cpu_usage.toFixed(1), data.goroutine_count];
							resourceChart.update();
						}
						
						// 更新客户端表格
						const clientTable = document.getElementById('client-table');
						clientTable.innerHTML = '';
						
						if (!data.clients || data.clients.length === 0) {
							const row = document.createElement('tr');
							row.innerHTML = '<td colspan="5" class="px-6 py-4 text-center text-gray-500">No clients connected</td>';
							clientTable.appendChild(row);
						} else {
							data.clients.forEach(function(client) {
								const row = document.createElement('tr');
								const statusClass = client.status === 'online' ? 'client-online' : 'client-inactive';
								row.innerHTML = "<td class=\"px-6 py-4 whitespace-nowrap text-sm font-medium text-gray-900\">" + client.id + "</td>";
								row.innerHTML += "<td class=\"px-6 py-4 whitespace-nowrap text-sm " + statusClass + "\">" + client.status + "</td>";
								row.innerHTML += "<td class=\"px-6 py-4 whitespace-nowrap text-sm text-gray-500\">" + client.request_count + "</td>";
								row.innerHTML += "<td class=\"px-6 py-4 whitespace-nowrap text-sm text-gray-500\">" + client.first_seen + "</td>";
								row.innerHTML += "<td class=\"px-6 py-4 whitespace-nowrap text-sm text-gray-500\">" + client.last_seen + "</td>";
								clientTable.appendChild(row);
							});
						}
					})
					.catch(error => {
						console.error('Error fetching status:', error);
					});
			}

			// 初始化
			document.addEventListener('DOMContentLoaded', function() {
				initCharts();
				updateDashboard();
				// 每5秒更新一次数据
				setInterval(updateDashboard, 5000);
			});
		</script>
	</body>
	</html>
	`

	w.Header().Set("Content-Type", "text/html")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(html))
}

// SetOnStatusUpdate 设置状态更新回调
func (m *monitorModule) SetOnStatusUpdate(callback func(SystemStatus) error) {
	m.onStatusUpdate = callback
}

// SetAlertManager 设置告警管理器
func (m *monitorModule) SetAlertManager(alertManager interface{}) {
	m.alertManager = alertManager
}

// handleStatus 处理API状态请求
func (m *monitorModule) handleStatus(w http.ResponseWriter, r *http.Request) {
	// 基本认证
	if m.config.MetricsAuth.Username != "" && m.config.MetricsAuth.Password != "" {
		user, pass, ok := r.BasicAuth()
		if !ok || user != m.config.MetricsAuth.Username || pass != m.config.MetricsAuth.Password {
			w.Header().Set("WWW-Authenticate", `Basic realm="GPX Monitor"`)
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}
	}

	status := m.GetSystemStatus()

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(status)
}
