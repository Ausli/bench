# Cross-Platform CPU & Memory Benchmark

[![Build Benchmark Binaries](https://github.com/Ausli/bench/actions/workflows/build.yml/badge.svg)](https://github.com/Ausli/bench/actions/workflows/build.yml)
[![Latest Release](https://img.shields.io/badge/Release-latest-blue)](https://github.com/Ausli/bench/releases/tag/latest)

基于 **Go** 静态编译的**零依赖单文件**综合基准测试工具（全程耗时约 22 秒）。完全屏蔽 Python / NumPy / BLAS 等外部库与系统版本差异，用于在本地电脑与云服务器（如 Google Colab）之间进行公平的横向性能对比。

---

## 一、 一键下载并运行

> 如需手动下载可执行文件，请前往 **[Releases (latest)](https://github.com/Ausli/bench/releases/tag/latest)**。

### 1. Google Colab
在单元格中直接运行：
```bash
!curl -fsSL https://github.com/Ausli/bench/releases/download/latest/bench_linux_amd64 -o bench && chmod +x bench && ./bench
```

### 2. Windows (PowerShell)
```powershell
# x86_64 (主流 Intel / AMD 处理器)
curl.exe -fsSL https://github.com/Ausli/bench/releases/download/latest/bench_windows_amd64.exe -o bench.exe; .\bench.exe

# ARM64 (高通骁龙等 ARM 架构笔记本)
curl.exe -fsSL https://github.com/Ausli/bench/releases/download/latest/bench_windows_arm64.exe -o bench.exe; .\bench.exe
```

### 3. macOS (Apple Silicon M 系列)
打开终端直接运行（使用 `curl` 下载可避免浏览器触发系统安全拦截弹窗）：
```bash
curl -fsSL https://github.com/Ausli/bench/releases/download/latest/bench_mac_arm64 -o bench && chmod +x bench && ./bench
```

### 4. Linux (服务器 / 开发板)
```bash
# x86_64 (主流 Linux 主机)
curl -fsSL https://github.com/Ausli/bench/releases/download/latest/bench_linux_amd64 -o bench && chmod +x bench && ./bench

# ARM64 (树莓派 / ARM 云服务器)
curl -fsSL https://github.com/Ausli/bench/releases/download/latest/bench_linux_arm64 -o bench && chmod +x bench && ./bench
```

---

## 二、 测试项目与指标解读

| 测试项 | 考察维度 | 重点关注什么 |
| :--- | :--- | :--- |
| **关键指令集** | 硬件加速特性 | 检查云主机是否屏蔽了 `AVX2` / `AVX512` / `AES-NI` / `NEON` 等关键指令集 |
| **[1] 数据压缩 (DEFLATE)** | 整数算力、分支预测、L1/L2 缓存 | 贴近日常编译、代码逻辑与文件处理的真实生产力速度 |
| **[2] SHA-256 哈希** | 哈希硬件指令扩展 (`SHA-NI` / `ARM SHA2`) | 反映文件校验、Git 与底层摘要计算吞吐（`MB/s`） |
| **[3] AES-256 加密** | 加解密指令扩展 (`AES-NI` / `ARM AES`) | 反映网络 TLS、磁盘加解密吞吐（`MB/s`） |
| **[4] 8路浮点并行算力** | 打破流水线依赖的纯 FPU 吞吐 | 对比单核 vs 全核的 `GFLOPS` 及 **加速比**，揪出云主机**隐形限核 / 超卖** |
| **[5] 内存延迟与带宽** | `128 MB` 随机指针追逐 + 多核并发拷贝 | 延迟（`ns`，**越低越好**）；全核带宽（`GB/s`，**越高越好**，榨干多通道上限） |
| **[6] 10秒持续满载烤机** | 连续 10 秒全核混压每秒算力曲线 | 观察 **性能保持率（%）**：抓轻薄本散热降频 & 云主机突发型积分耗尽限流 |

> 💡 **快速排雷经验**：若系统显示 `8` 核或 `12` 核，但前 4 项的全核加速比只有 `1.5x ~ 2.0x`，说明后台存在严重的 **cgroup 限核** 或 **宿主机 CPU 超卖**。

---

## 三、 更新与自动编译

* **自动编译**：修改 `main.go`、`go.mod` 或 `.github/workflows/build.yml` 并提交后，GitHub Actions 会自动交叉编译全平台 5 个版本并覆盖更新至 `latest` Release。
* **手动触发**：前往仓库顶部 **[Actions](https://github.com/Ausli/bench/actions)** -> **Build Benchmark Binaries** -> 点击 **Run workflow**。
