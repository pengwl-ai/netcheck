package scheduler

import (
	"fmt"
	"log"
	"sync"
	"time"

	"netcheck/config"
	"netcheck/monitor"
	"netcheck/notify"
)

// Scheduler 调度器
type Scheduler struct {
	config      *config.Config
	targets     []string
	webhook     *notify.WebhookNotifier
	stopChan    chan struct{}
	wg          sync.WaitGroup
	lastStatus  map[string]bool // 记录上次状态，避免重复通知
	statusMutex sync.RWMutex
}

// NewScheduler 创建新的调度器
func NewScheduler(cfg *config.Config) (*Scheduler, error) {
	// 加载目标列表
	targets, err := config.LoadTargets(cfg.Monitor.TargetsFile)
	if err != nil {
		return nil, fmt.Errorf("加载目标列表失败: %w", err)
	}

	// 创建webhook通知器
	webhook := notify.NewWebhookNotifier(cfg.Webhook.URL, cfg.Webhook.Timeout)

	return &Scheduler{
		config:     cfg,
		targets:    targets,
		webhook:    webhook,
		stopChan:   make(chan struct{}),
		lastStatus: make(map[string]bool),
	}, nil
}

// Start 启动调度器
func (s *Scheduler) Start() {
	log.Printf("启动网络监测服务，监测目标: %v", s.targets)

	// 立即执行一次检查
	s.checkAllTargets()

	// 启动定时任务
	ticker := time.NewTicker(time.Duration(s.config.Monitor.CheckInterval) * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			s.checkAllTargets()
		case <-s.stopChan:
			log.Println("调度器停止")
			return
		}
	}
}

// Stop 停止调度器
func (s *Scheduler) Stop() {
	close(s.stopChan)
	s.wg.Wait()
}

// checkAllTargets 检查所有目标
func (s *Scheduler) checkAllTargets() {
	log.Println("开始检查所有目标...")

	var wg sync.WaitGroup
	for _, target := range s.targets {
		wg.Add(1)
		go func(t string) {
			defer wg.Done()
			s.checkTarget(t)
		}(target)
	}

	wg.Wait()
	log.Println("所有目标检查完成")
}

// checkTarget 检查单个目标
func (s *Scheduler) checkTarget(target string) {
	log.Printf("检查目标: %s", target)

	// 执行带重试的ping
	result := monitor.PingWithRetry(
		target,
		s.config.Monitor.MaxRetries,
		s.config.Monitor.RetryInterval,
		s.config.Monitor.PingTimeout,
	)

	// 获取上次状态
	s.statusMutex.RLock()
	lastStatus, exists := s.lastStatus[target]
	s.statusMutex.RUnlock()

	if result.Success {
		log.Printf("目标 %s 探测成功", target)
		// 更新状态
		s.statusMutex.Lock()
		s.lastStatus[target] = true
		s.statusMutex.Unlock()
	} else {
		log.Printf("目标 %s 探测失败，错误: %v", target, result.Error)

		// 只有在状态变化时才发送通知
		if !exists || lastStatus {
			log.Printf("目标 %s 状态变化，发送webhook通知", target)
			err := s.webhook.SendNotification(target)
			if err != nil {
				log.Printf("发送webhook通知失败: %v", err)
			} else {
				log.Printf("webhook通知发送成功: %s", target)
			}
		}

		// 更新状态
		s.statusMutex.Lock()
		s.lastStatus[target] = false
		s.statusMutex.Unlock()
	}
}
