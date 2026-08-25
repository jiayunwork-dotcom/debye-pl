# debye-pl — Go 等离子体德拜屏蔽 Web/CLI 核算服务（λD / ωp / N_D + 密度扫描）

debye-pl 是等离子体德拜屏蔽核算器：输入电子温度、密度与离子价，输出德拜长度 λD、等离子体频率 ωp/fp 与德拜球粒子数 N_D，并判定是否为理想等离子体（N_D < 1 显式标为强耦合）。提供 HTTP API（/api/debye、/api/scan）与 CLI，纯标准库，无 cgo。

## 构建 / 运行 / 测试

```text
go build ./...                       # 编译
go run . -calc example/glow-1e16.json   # CLI：单点核算
go run . -scan example/scan.json        # CLI：密度扫描
go run . -check                        # CLI：物理不变量自检
go run . -http :8080                   # Web 界面
go test ./...                          # 单元测试（plasma / scan / server）
```

## 评测镜像

本目录评测专用文件（勿覆盖项目自带 Dockerfile/README）：

- `benzhi.Dockerfile`
- `build_benzhi_docker.sh`
- `BENZHI_README.md`（本文件）

两种架构都要构建并进容器验证：

```bash
chmod +x build_benzhi_docker.sh
./build_benzhi_docker.sh <image-name> linux/arm64
./build_benzhi_docker.sh <image-name> linux/amd64
docker run -it <image-name>:latest
```
