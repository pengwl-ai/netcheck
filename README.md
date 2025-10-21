# 网络监测服务

这是一个用Go语言编写的网络监测服务，用于定时监测IP地址或域名的可访问性，并在网络异常时通过webhook发送通知。

## 功能特性

- 定时监测IP地址和域名的网络连通性
- 支持重试机制（默认10次）
- 网络异常时发送webhook通知
- 配置文件灵活配置
- 支持优雅退出

## 项目结构

```
netcheck/
├── config/           # 配置模块
│   └── config.go     # 配置读取逻辑
├── monitor/          # 监测模块
│   └── ping.go       # ping探测功能
├── notify/           # 通知模块
│   └── webhook.go    # webhook通知功能
├── scheduler/        # 调度模块
│   └── scheduler.go  # 定时任务调度
├── main.go           # 主程序入口
├── config.yaml       # 主配置文件
├── targets.txt       # 监测目标列表
└── go.mod            # Go模块文件
```

## 配置说明

### 主配置文件 (config.yaml)

```yaml
# 监测配置
monitor:
  # 目标文件路径
  targets_file: "targets.txt"
  # 检查间隔（秒）
  check_interval: 60
  # 重试次数
  max_retries: 10
  # 重试间隔（秒）
  retry_interval: 5
  # ping超时时间（秒）
  ping_timeout: 5

# Webhook配置
webhook:
  # webhook URL
  url: "https://example.com/webhook"
  # 请求超时时间（秒）
  timeout: 10
```

### 监测目标列表 (targets.txt)

每行一个IP地址或域名：

```
8.8.8.8
1.1.1.1
baidu.com
google.com
```

## Webhook消息格式

当网络异常时，服务会发送以下格式的JSON消息到配置的webhook URL：

```json
{
  "msgtype": "text",
  "text": {
    "content": "地址:(域名或者 Ip) 探测异常"
  }
}
```

## 使用方法

### 1. 安装依赖

```bash
go mod tidy
```

### 2. 配置

编辑 `config.yaml` 文件，设置合适的配置参数：
- 修改 `webhook.url` 为你的webhook接收地址
- 根据需要调整监测间隔、重试次数等参数

编辑 `targets.txt` 文件，添加需要监测的IP地址和域名。

### 3. 运行服务

```bash
# 使用默认配置文件运行
go run main.go

# 指定配置文件路径运行
go run main.go -config /path/to/config.yaml
```

### 4. 停止服务

按 `Ctrl+C` 或发送 `SIGINT`/`SIGTERM` 信号来优雅停止服务。

## 日志输出

服务会输出详细的日志信息，包括：
- 启动和停止信息
- 每次监测的结果
- webhook通知的发送状态
- 错误信息

## 注意事项

1. 确保程序有权限执行ping命令
2. 确保网络连接正常，能够访问目标地址
3. 确保webhook URL可访问，否则通知会失败
4. 在Windows系统上，ping命令使用 `-n` 参数，在Linux/Mac上使用 `-c` 参数

## 扩展功能

可以根据需要扩展以下功能：
- 添加邮件通知
- 添加短信通知
- 支持更多监测协议（如HTTP、TCP等）
- 添加Web界面查看监测状态
- 添加数据库存储监测历史