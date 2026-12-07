<div align="center">

# Cross-Platform CPU & Memory Benchmark

**基于 Go 静态编译的零依赖单文件跨平台性能基准测试工具**

[![Build Benchmark Binaries](https://github.com/Ausli/bench/actions/workflows/build.yml/badge.svg)](https://github.com/Ausli/bench/actions/workflows/build.yml)
[![Cross-Platform Smoke Test](https://github.com/Ausli/bench/actions/workflows/smoke-test.yml/badge.svg)](https://github.com/Ausli/bench/actions/workflows/smoke-test.yml)
[![Latest Release](https://img.shields.io/github/v/release/Ausli/bench?label=Release&color=blue)](https://github.com/Ausli/bench/releases/latest)
[![Platforms](https://img.shields.io/badge/Platform-Linux%20%7C%20Windows%20%7C%20macOS-informational)](#一-一键下载并运行)

全程耗时约 **22 秒**，完全屏蔽 Python / NumPy / BLAS 等外部库与系统版本差异，<br/>用于在本地电脑、开发板与云服务器（如 Google Colab、VPS）之间进行公平的横向性能对比。

</div>

---

## 一、 一键下载并运行

> [!NOTE]
> 以下直链均自动指向**已通过 5 平台真机冒烟测试的最新正式版**。如需手动下载或查看历史版本 / Pre-release，请前往 **[Releases](https://github.com/Ausli/bench/releases/latest)**。

### 1. Google Colab

在单元格中直接运行：

```bash
!curl -fsSL [https://github.com/Ausli/bench/releases/latest/download/bench_linux_amd64](https://github.com/Ausli/bench/releases/latest/download/bench_linux_amd64) -o bench && chmod +x bench && ./bench
```

### 2. Linux（服务器 / 开发板）

```bash
# x86_64（主流 Linux 主机）
curl -fsSL [https://github.com/Ausli/bench/releases/latest/download/bench_linux_amd64](https://github.com/Ausli/bench/releases/latest/download/bench_linux_amd64) -o bench && chmod +x bench && ./bench

# ARM64（树莓派 / ARM 云服务器）
curl -fsSL [https://github.com/Ausli/bench/releases/latest/download/bench_linux_arm64](https://github.com/Ausli/bench/releases/latest/download/bench_linux_arm64) -o bench && chmod +x bench && ./bench
```

### 3. macOS（Apple Silicon M 系列）

打开终端直接运行（使用 `curl` 下载可避免浏览器触发 Gatekeeper 安全拦截弹窗）：

```bash
curl -fsSL [https://github.com/Ausli/bench/releases/latest/download/bench_darwin_arm64](https://github.com/Ausli/bench/releases/latest/download/bench_darwin_arm64) -o bench && chmod +x bench && ./bench
```

### 4. Windows（PowerShell 或直接双击）

```powershell
# x86_64（主流 Intel / AMD 处理器）
curl.exe -fsSL [https://github.com/Ausli/bench/releases/latest/download/bench_windows_amd64.exe](https://github.com/Ausli/bench/releases/latest/download/bench_windows_amd64.exe) -o bench.exe; .\bench.exe

# ARM64（高通骁龙等 ARM 架构笔记本）
curl.exe -fsSL [https://github.com/Ausli/bench/releases/latest/download/bench_windows_arm64.exe](https://github.com/Ausli/bench/releases/latest/download/bench_windows_arm64.exe) -o bench.exe; .\bench.exe
```

* **双击友好**：从 Releases 手动下载 `.exe` 后直接双击运行，测试结束会自动暂停并提示 `按回车键退出...`，方便查看与截图；在 PowerShell / CMD 或脚本中调用时则直接退出，不阻塞后续命令。

<details>
<summary>🔐 可选：使用 <code>checksums.txt</code> 校验下载文件完整性</summary>

```bash
# 以 linux/amd64 为例（保留原始文件名以便校验）
curl -fsSLO [https://github.com/Ausli/bench/releases/latest/download/bench_linux_amd64](https://github.com/Ausli/bench/releases/latest/download/bench_linux_amd64)
curl -fsSLO [https://github.com/Ausli/bench/releases/latest/download/checksums.txt](https://github.com/Ausli/bench/releases/latest/download/checksums.txt)
sha256sum -c --ignore-missing checksums.txt
```

</details>

---

## 二、 命令行选项

| 参数 | 说明 | 典型用途 |
| :--- | :--- | :--- |
| *（无参数）* | 标准基准测试模式（约 22 秒，含 128 MB 延迟测试与 10 秒持续烤机） | 正式横向性能对比与稳定性评估 |
| `-quick` | 快速冒烟模式（约 1.5 秒，按比例收缩各项耗时与内存规模） | CI 自动化验证、快速确认目标环境可正常运行 |

```bash
# 快速冒烟运行示例
./bench -quick
```

---

## 三、 测试项目与指标解读

| 测试项 | 考察维度 | 重点关注 |
| :--- | :--- | :--- |
| **关键指令集** | 硬件加速特性探测 | 检查云主机是否屏蔽了 `AVX2` / `AVX512` / `AES-NI` / `NEON` 等关键指令集 |
| **[1] 数据压缩 (DEFLATE)** | 整数算力、分支预测、L1/L2 缓存 | 贴近日常编译、代码逻辑与文件处理的真实生产力速度（`MB/s`） |
| **[2] SHA-256 哈希** | 哈希硬件指令扩展（`SHA-NI` / `ARM SHA2`） | 反映文件校验、Git 与底层摘要计算吞吐（`MB/s`） |
| **[3] AES-256 加密** | 加解密指令扩展（`AES-NI` / `ARM AES`） | 反映网络 TLS、磁盘加解密吞吐（`MB/s`） |
| **[4] 8路浮点并行算力** | 打破流水线依赖的纯 FP32 FPU 吞吐 | 对比单核 vs 全核 `GFLOPS` 及**加速比**，揪出云主机**隐形限核 / 超卖** |
| **[5] 内存延迟与带宽** | `128 MB` 随机指针追逐 + 按核动态扩容并发拷贝 | 延迟（`ns`，**越低越好**）；全核带宽（`GB/s`，**越高越好**，榨干多通道上限） |
| **[6] 10秒持续满载烤机** | 连续 10 秒全核混压每秒算力曲线 | 观察**性能保持率（%）**：抓轻薄本散热降频 & 云主机突发型积分耗尽限流 |

> [!TIP]
> **快速排雷经验**：若系统显示 `8` 核或 `12` 核，但前 4 项的全核加速比只有 `1.5x ~ 2.0x`，说明后台存在严重的 **cgroup 限核** 或 **宿主机 CPU 超卖**。

---

## 四、 自动构建与发布机制

本项目采用 **「构建预发布 → 全架构真机验收 → 自动转正」** 两阶段流水线，确保 `Latest` 正式版始终可用：

```text
Push 代码 ──▶ build.yml (交叉编译 5 平台 + SHA256) ──▶ 发布 Pre-release (vYYYY.MM.DD.rcN)
                                                               │
正式 Latest Release ◀── 全部通过自动转正 ◀── smoke-test.yml (5 平台原生 Runner 实跑 -quick)
```

* **触发构建（`build.yml`）**：修改任意 `*.go`、`go.mod` 或 `.github/workflows/build.yml` 并推送至主分支后，自动静态交叉编译以下 5 个目标产物并生成 `checksums.txt`，按北京时间递增发布为 `vYYYY.MM.DD.rcN` 预发布版本：
  * `bench_linux_amd64` / `bench_linux_arm64`
  * `bench_windows_amd64.exe` / `bench_windows_arm64.exe`
  * `bench_darwin_arm64`
* **跨平台真机验收（`smoke-test.yml`）**：构建完成后自动拉起 `ubuntu-latest`、`ubuntu-24.04-arm`、`windows-latest`、`windows-11-arm`、`macos-latest` 五台原生硬件 Runner 分别下载对应二进制并执行 `-quick` 冒烟测试。仅当 5 端全部通过时，才将该版本原地转正并标记为 `Latest`。
* **手动触发**：前往仓库顶部 **[Actions](https://github.com/Ausli/bench/actions)**，选择 **Build Benchmark Binaries** 或 **Cross-Platform Smoke Test** 点击 **Run workflow**。
