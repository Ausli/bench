# Cross-Platform CPU & Memory Benchmark

[![Build](https://img.shields.io/github/actions/workflow/status/Ausli/bench/build.yml?label=Build)](https://github.com/Ausli/bench/actions/workflows/build.yml)
[![Smoke Test](https://img.shields.io/github/actions/workflow/status/Ausli/bench/smoke-test.yml?label=Smoke%20Test)](https://github.com/Ausli/bench/actions/workflows/smoke-test.yml)
[![Release](https://img.shields.io/github/v/release/Ausli/bench?label=Release&color=blue)](https://github.com/Ausli/bench/releases/latest)
[![Platform](https://img.shields.io/badge/Platform-Linux%20%7C%20macOS%20%7C%20Windows-00ADD8)](#快速运行)

基于 Go 静态编译的**零依赖单文件**综合基准测试工具，全程约 **22 秒**。屏蔽 Python / NumPy / BLAS 等外部库与系统版本差异，用于在本地电脑、开发板与云服务器（VPS / Google Colab）之间进行公平的横向性能对比。

## 快速运行

以下直链均自动指向**通过 5 平台真机冒烟测试的最新正式版**；手动下载或查看文件 SHA-256 校验值请前往 [Releases](https://github.com/Ausli/bench/releases/latest)。

### Linux

```bash
# x86_64
curl -fsSL https://github.com/Ausli/bench/releases/latest/download/bench_linux_amd64 -o bench && chmod +x bench && ./bench

# ARM64（树莓派 / ARM 云服务器）
curl -fsSL https://github.com/Ausli/bench/releases/latest/download/bench_linux_arm64 -o bench && chmod +x bench && ./bench
```

### macOS（Apple Silicon）

使用 `curl` 下载可避开浏览器的 Gatekeeper 安全拦截弹窗：

```bash
curl -fsSL https://github.com/Ausli/bench/releases/latest/download/bench_darwin_arm64 -o bench && chmod +x bench && ./bench
```

### Windows

```powershell
# x86_64 (Intel / AMD)
curl.exe -fsSL https://github.com/Ausli/bench/releases/latest/download/bench_windows_amd64.exe -o bench.exe; .\bench.exe

# ARM64
curl.exe -fsSL https://github.com/Ausli/bench/releases/latest/download/bench_windows_arm64.exe -o bench.exe; .\bench.exe
```

> 直接双击手动下载的 `.exe` 时，测试结束会自动暂停并等待回车退出；在 PowerShell / CMD 或脚本中调用则直接退出。

### Google Colab

```bash
!curl -fsSL https://github.com/Ausli/bench/releases/latest/download/bench_linux_amd64 -o bench && chmod +x bench && ./bench
```

> 附加 `-quick` 参数（如 `./bench -quick`）可启用约 1.5 秒的快速冒烟模式，用于快速确认目标环境可正常运行。

## 测试项目与指标解读

| 测试项 | 考察维度 | 关注重点 |
| :--- | :--- | :--- |
| **关键指令集** | 硬件加速探测 | 检查云主机是否屏蔽 `AVX2` / `AVX512` / `AES-NI` / `NEON` |
| **[1] 数据压缩** | DEFLATE 整数算力、分支预测、L1/L2 缓存 | 贴近编译、代码逻辑与文件处理的日常性能（`MB/s`） |
| **[2] SHA-256 哈希** | `SHA-NI` / `ARM SHA2` 硬件指令 | 文件校验、Git 与底层摘要计算吞吐（`MB/s`） |
| **[3] AES-256 加密** | `AES-NI` / `ARM AES` 硬件指令 | TLS 通信与磁盘加解密吞吐（`MB/s`） |
| **[4] 8路浮点算力** | 打破流水线依赖的纯 FP32 FPU 吞吐 | 对比单核 / 全核 `GFLOPS` 及加速比，识别隐形限核与超卖 |
| **[5] 内存延迟与带宽** | 128 MB 随机指针追逐 + 多核并发拷贝 | 延迟（`ns`，越低越好）与全核带宽（`GB/s`，越高越好） |
| **[6] 10秒满载烤机** | 全核混压每秒算力曲线 | 性能保持率（%），识别轻薄本降频与云主机积分限流 |

> [!TIP]
> 若系统显示 `8` 核或 `12` 核，但前 4 项的全核加速比仅 `1.5x ~ 2.0x`，说明后台存在明显的 **cgroup 限核** 或 **宿主机 CPU 超卖**。

## 构建与发布

1. **自动编译预发布**：推送 `*.go`、`go.mod` 或 `build.yml` 后，自动静态交叉编译 5 个平台产物，按北京时间递增发布为 `vYYYY.MM.DD.01`（Pre-release）。
2. **全架构真机验收**：`smoke-test.yml` 自动拉起 `ubuntu-latest`、`ubuntu-24.04-arm`、`windows-latest`、`windows-11-arm`、`macos-latest` 五台原生 Runner 分别下载并实跑 `-quick`。
3. **自动转正或撤回**：5 端全部通过后原地转正并更新 `Latest`；若任一平台失败，自动撤回该 Pre-release 及对应 Tag，不污染正式版。也可前往 [Actions](https://github.com/Ausli/bench/actions) 手动触发任一工作流。
