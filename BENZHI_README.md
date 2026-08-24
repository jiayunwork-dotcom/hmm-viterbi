# hmm-viterbi：离散 HMM 状态解码核算命令行工具

用户给出转移矩阵 A、发射矩阵 B、初始分布 pi 与观测序列，工具在 log 域
输出 Viterbi 最大联合路径、观测对数似然 log P(o) 与逐时刻后验 γ。仓库
自带 `example/three-regime.json`（三状态可区分布、五段内嵌区制切换），
Viterbi 路径应精确还原五段区制，log P(o) 在 -20.8 附近。

## 构建 / 运行 / 测试

```text
go build ./...
go run . decode example/three-regime.json
go test ./...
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
