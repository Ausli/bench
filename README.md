# 跨平台 CPU & 内存基准测试 (Benchmark)

基于 Go 编译的**零依赖静态单文件**测试工具。完全不受 Python / NumPy / BLAS 等外部库与系统版本差异影响，用于直观对比本地电脑与云服务器（如 Google Colab）的真实性能。

---

## 一、 直接下载并测试

> 如使用 **Private 私有仓库**，请直接前往顶部 **[Actions]** 页面最新一条记录最下方的 **Artifacts (`bench-binaries`)** 下载压缩包；**Public 公开仓库**可直接使用下方一行命令。

### 1. Google Colab
新建单元格直接运行：
```bash
!curl -fsSL https://github.com/<用户名>/<仓库名>/releases/download/latest/bench_linux_amd64 -o bench && chmod +x bench && ./bench
```

### 2. Windows 电脑
* **方式 A（一行命令）**：打开 PowerShell 运行：
  ```powershell
  curl.exe -fsSL https://github.com/<用户名>/<仓库名>/releases/download/latest/bench_windows_amd64.exe -o bench.exe; .\bench.exe
  ```
  *(如果是 ARM 架构 Windows 笔记本，把上面的 `bench_windows_amd64.exe` 换成 `bench_windows_arm64.exe`。)*
* **方式 B（手动下载）**：前往本仓库右侧 **[Releases (latest)](https://github.com/<用户名>/<仓库名>/releases/tag/latest)** 下载 `bench_windows_amd64.exe`，在终端运行 `.\bench_windows_amd64.exe`。

### 3. Mac (Apple Silicon M 系列)
打开终端直接运行（用 `curl` 下载不会触发系统安全拦截弹窗）：
```bash
curl -fsSL https://github.com/<用户名>/<仓库名>/releases/download/latest/bench_mac_arm64 -o bench && chmod +x bench && ./bench
```

### 4. Linux 服务器 / ARM 设备
```bash
# x86_64 (普通 Linux 主机)
curl -fsSL https://github.com/<用户名>/<仓库名>/releases/download/latest/bench_linux_amd64 -o bench && chmod +x bench && ./bench

# ARM64 (树莓派 / ARM 云服务器)
curl -fsSL https://github.com/<用户名>/<仓库名>/releases/download/latest/bench_linux_arm64 -o bench && chmod +x bench && ./bench
```

---

## 二、 测试结果怎么看？

* **单核耗时**：越短越强，反映 CPU 单核主频与单线程执行效率。
* **实际等效真核加速比**：对比前面的 `系统显示核数`——用于抓云服务器的**隐形限核 / 超卖**（例如系统显示 8 核，但加速比只有 `1.5x ~ 2.0x`，说明后台被限制了真实算力配额）。
* **内存拷贝带宽**：绕过 CPU 缓存后，真实物理内存的读写吞吐速度（`GB/s`，越高越强）。

---

## 三、 更新与重新编译

* **自动触发**：在线修改 `main.go` 或 `.github/workflows/build.yml` 并提交后，GitHub Actions 会自动重新编译并覆盖 `latest` Release。
* **手动触发**：点击仓库顶部 **Actions** -> **Build Benchmark Binaries** -> **Run workflow**。
