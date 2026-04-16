# dwn-service

一个极简的 Go 静态文件下载服务器。通过可配置的 URL 前缀，将本地目录映射为 HTTP 下载端点。零外部依赖，单二进制文件即可部署。

## 功能特性

- **极简设计**：核心逻辑仅 30 余行，纯 Go 标准库实现
- **路径可配置**：URL 前缀、本地映射目录、监听端口均可通过启动参数指定
- **单二进制部署**：编译后只有一个可执行文件，无需运行时环境或依赖包
- **跨平台编译**：支持一键编译为 Linux / Windows / macOS 目标平台二进制

## 快速开始

### 前提条件

- [Go](https://go.dev/dl/) 1.22 或更高版本（仅构建时需要）

### 构建

```bash
go build -o dwn-service .
```

### 运行

```bash
# 使用默认值（端口 8080，前缀 /resource/，目录 /trans/resources）
./dwn-service

# 自定义参数
./dwn-service -port=9000 -prefix=/assets/ -dir=/var/www/static
```

> [!TIP]
> 启动后访问 `http://<服务器IP>:<端口><前缀><文件名>` 即可下载对应文件。
> 例如：`http://192.168.1.10:8080/resource/report.pdf`

## 命令行参数

| 参数 | 默认值 | 说明 |
|------|--------|------|
| `-port` | `8080` | 监听端口 |
| `-prefix` | `/resource/` | URL 路径前缀 |
| `-dir` | `/trans/resources` | 本地待映射的目录 |

## 部署方式

### 方式一：直接运行二进制

将编译好的 `dwn-service` 上传至服务器，通过 `nohup` 或 `screen` 保持后台运行：

```bash
nohup ./dwn-service -port=8080 -prefix=/resource/ -dir=/trans/resources > dwn-service.log 2>&1 &
```

### 方式二：systemd 服务（推荐）

创建服务文件 `/etc/systemd/system/dwn-service.service`：

```ini
[Unit]
Description=Simple File Download Server
After=network.target

[Service]
Type=simple
ExecStart=/opt/dwn-service/dwn-service -port=8080 -prefix=/resource/ -dir=/trans/resources
Restart=on-failure

[Install]
WantedBy=multi-user.target
```

启用并启动服务：

```bash
sudo systemctl daemon-reload
sudo systemctl enable dwn-service
sudo systemctl start dwn-service
```

### 方式三：Docker 部署

```dockerfile
FROM gcr.io/distroless/static-debian12
WORKDIR /app
COPY dwn-service /app/dwn-service
EXPOSE 8080
ENTRYPOINT ["/app/dwn-service"]
```

构建并运行：

```bash
# 先编译 Linux 二进制
GOOS=linux GOARCH=amd64 go build -o dwn-service .

# 构建镜像
docker build -t dwn-service:latest .

# 运行容器
docker run -d -p 8080:8080 -v /trans/resources:/trans/resources dwn-service:latest \
  -dir=/trans/resources -prefix=/resource/ -port=8080
```

## 跨平台编译

| 目标平台 | 命令 |
|----------|------|
| Linux AMD64 | `GOOS=linux GOARCH=amd64 go build -o dwn-service-linux .` |
| Linux ARM64 | `GOOS=linux GOARCH=arm64 go build -o dwn-service-linux-arm64 .` |
| Windows AMD64 | `GOOS=windows GOARCH=amd64 go build -o dwn-service.exe .` |
| macOS AMD64 | `GOOS=darwin GOARCH=amd64 go build -o dwn-service-darwin .` |
| macOS ARM64 | `GOOS=darwin GOARCH=arm64 go build -o dwn-service-darwin-arm64 .` |

## 项目结构

```
.
├── main.go      # 主程序入口
├── go.mod       # Go 模块定义
├── Makefile     # 构建脚本
└── README.md    # 本说明文档
```
