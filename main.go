package main

import (
	"flag"
	"log"
	"os"
	"os/signal"
	"path"
	"syscall"

	"netcheck/config"
	"netcheck/scheduler"
)

func main() {
	// 解析命令行参数
	var configPath string
	flag.StringVar(&configPath, "f", "", "配置文件路径")
	flag.Parse()
	dir, _ := os.Getwd()

	if configPath == "" {
		configPath = path.Join(dir, "config.yaml")
	}

	log.Println("configPath: ", configPath)

	// 加载配置
	cfg, err := config.LoadConfig(configPath)
	if err != nil {
		log.Fatalf("加载配置失败: %v", err)
	}
	cfg.Monitor.TargetsFile = path.Join(dir, cfg.Monitor.TargetsFile)

	log.Printf("cfg %+v \n", cfg)

	// 创建调度器
	sched, err := scheduler.NewScheduler(cfg)
	if err != nil {
		log.Fatalf("创建调度器失败: %v", err)
	}

	// 设置信号处理，优雅退出
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	// 启动调度器
	go func() {
		log.Println("启动网络监测服务...")
		sched.Start()
	}()

	// 等待退出信号
	<-sigChan
	log.Println("接收到退出信号，正在停止服务...")

	// 停止调度器
	sched.Stop()
	log.Println("服务已停止")
}
