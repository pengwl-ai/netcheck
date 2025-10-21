package monitor

import (
	"fmt"
	"log"
	"os/exec"
	"runtime"
	"strings"
	"time"
)

// PingResult ping结果
type PingResult struct {
	Target    string
	Success   bool
	Latency   time.Duration
	Error     error
	Timestamp time.Time
}

// GetCurrentOS OS 没有参数并返回当前操作系统的名称
func GetCurrentOS() string {
	os := runtime.GOOS // 获取当前操作系统
	if os == "linux" {
		return "Linux"
	} else if os == "windows" {
		return "Windows"
	}
	return "Other" // 其他系统
}

// Ping 执行ping命令
func Ping(target string, timeout int) *PingResult {
	result := &PingResult{
		Target:    target,
		Timestamp: time.Now(),
	}
	argNum := "-c"
	if runtime.GOOS == "windows" {
		argNum = "-n"
	}

	// 根据操作系统选择ping命令参数
	var cmd *exec.Cmd
	if strings.Contains(target, ".") {
		// 域名或IP地址
		cmd = exec.Command("ping", argNum, "3", "-w", fmt.Sprintf("%d", timeout), target)
	} else {
		// 默认处理
		cmd = exec.Command("ping", argNum, "3", "-w", fmt.Sprintf("%d", timeout), target)
	}

	log.Printf("cmd: %+v \n", cmd)

	output, err := cmd.CombinedOutput()
	if err != nil {
		result.Success = false
		result.Error = fmt.Errorf("ping命令执行失败: %w", err)
		return result
	}

	// 解析ping结果
	outputStr := string(output)
	if strings.Contains(outputStr, "TTL=") || strings.Contains(outputStr, "ttl=") {
		result.Success = true
		// 尝试解析延迟时间
		if strings.Contains(outputStr, "time=") || strings.Contains(outputStr, "time<") {
			// 简单解析，实际使用中可能需要更复杂的解析逻辑
			result.Latency = time.Millisecond * 10 // 默认值
		}
	} else {
		result.Success = false
		result.Error = fmt.Errorf("ping失败: %s", outputStr)
	}

	return result
}

// PingWithRetry 带重试的ping
func PingWithRetry(target string, maxRetries int, retryInterval int, pingTimeout int) *PingResult {
	var lastResult *PingResult

	for i := 0; i < maxRetries; i++ {
		result := Ping(target, pingTimeout)
		lastResult = result

		if result.Success {
			return result
		}

		// 如果不是最后一次重试，则等待
		if i < maxRetries-1 {
			time.Sleep(time.Duration(retryInterval) * time.Second)
		}
	}

	return lastResult
}
