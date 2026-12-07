package main

import (
	"compress/flate"
	"crypto/aes"
	"crypto/cipher"
	"crypto/sha256"
	"flag"
	"fmt"
	"io"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"golang.org/x/sys/cpu"
)

// PaddedCounter 防止多核写相邻计数器产生伪共享 (False Sharing)
type PaddedCounter struct {
	val atomic.Int64
	_   [56]byte
}

// 检测影响算力与加解密的核心指令集
func detectISA() string {
	var feats []string
	switch runtime.GOARCH {
	case "amd64":
		if cpu.X86.HasSSE42 {
			feats = append(feats, "SSE4.2")
		}
		if cpu.X86.HasAVX {
			feats = append(feats, "AVX")
		}
		if cpu.X86.HasAVX2 {
			feats = append(feats, "AVX2")
		}
		if cpu.X86.HasFMA {
			feats = append(feats, "FMA")
		}
		if cpu.X86.HasAVX512 || cpu.X86.HasAVX512F {
			feats = append(feats, "AVX512")
		}
		if cpu.X86.HasAVX512BF16 {
			feats = append(feats, "AVX512-BF16")
		}
		if cpu.X86.HasAVXVNNI || cpu.X86.HasAVX512VNNI {
			feats = append(feats, "VNNI")
		}
		if cpu.X86.HasAMXTile {
			feats = append(feats, "AMX")
		}
		if cpu.X86.HasAES {
			feats = append(feats, "AES-NI")
		}
	case "arm64":
		if cpu.ARM64.HasASIMD {
			feats = append(feats, "NEON")
		}
		if cpu.ARM64.HasAES {
			feats = append(feats, "AES")
		}
		if cpu.ARM64.HasSHA2 {
			feats = append(feats, "SHA2")
		}
		if cpu.ARM64.HasSHA3 {
			feats = append(feats, "SHA3")
		}
		if cpu.ARM64.HasASIMDDP {
			feats = append(feats, "DotProd")
		}
		if cpu.ARM64.HasSVE {
			feats = append(feats, "SVE")
		}
		if cpu.ARM64.HasSVE2 {
			feats = append(feats, "SVE2")
		}
		if cpu.ARM64.HasI8MM {
			feats = append(feats, "I8MM")
		}
	}
	if len(feats) == 0 {
		return "基础指令集"
	}
	return strings.Join(feats, " ")
}

// runTimed：带 GC 隔离、worker 预初始化和同步起跑栅栏的计时框架
func runTimed(dur time.Duration, workers int, makeWorker func(id int) func(done *atomic.Bool) (int64, float64)) (int64, time.Duration, float64) {
	runtime.GC()

	var readyWg sync.WaitGroup
	var startWg sync.WaitGroup
	startCh := make(chan struct{})

	counts := make([]int64, workers)
	sums := make([]float64, workers)
	var done atomic.Bool

	for w := 0; w < workers; w++ {
		readyWg.Add(1)
		startWg.Add(1)
		go func(id int) {
			defer startWg.Done()
			stepFn := makeWorker(id) // 资源分配与预热全在计时外完成
			readyWg.Done()
			<-startCh // 等待所有核就绪后统一起跑
			c, s := stepFn(&done)
			counts[id] = c
			sums[id] = s
		}(w)
	}

	readyWg.Wait()
	timer := time.AfterFunc(dur, func() { done.Store(true) })
	defer timer.Stop()

	t0 := time.Now()
	close(startCh)
	startWg.Wait()
	dt := time.Since(t0)

	var total int64
	var check float64
	for i := 0; i < workers; i++ {
		total += counts[i]
		check += sums[i]
	}
	return total, dt, check
}

// 全核短暂预热：提前拉起 Go 线程池并让 CPU 进入稳定睿频，减少第一项冷启动误差
func warmupCPU(workers int, dur time.Duration) float64 {
	_, _, check := runTimed(dur, workers, func(id int) func(done *atomic.Bool) (int64, float64) {
		x := 1.0001 + float64(id)*0.001
		y := uint64(id + 1)
		return func(done *atomic.Bool) (int64, float64) {
			var ops int64
			for !done.Load() {
				for i := 0; i < 100_000; i++ {
					x = x*1.0000001 + 0.0000001
					y = y*6364136223846793005 + 1442695040888963407
					if x > 1e6 {
						x = 1.0001
					}
				}
				ops += 100_000
				runtime.Gosched()
			}
			return ops, x + float64(y&0xff)
		}
	})
	return check
}

func makeRealisticData(size int) []byte {
	buf := make([]byte, size)
	pattern := []byte(`{"id":1024,"status":"ok","user":"bench_node","score":98.75,"tags":["cpu","mem","io"]} `)
	var x uint64 = 0x9e3779b97f4a7c15
	for i := 0; i < size; i++ {
		if i%17 == 0 {
			x ^= x << 13
			x ^= x >> 7
			x ^= x << 17
			buf[i] = byte('0' + (x % 10))
		} else {
			buf[i] = pattern[i%len(pattern)]
		}
	}
	return buf
}

func main() {
	quick := flag.Bool("quick", false, "快速冒烟测试模式（缩短各项耗时与内存规模）")
	flag.Parse()

	warmupDur := 300 * time.Millisecond
	compDur := 2000 * time.Millisecond
	hashDur := 1200 * time.Millisecond
	fpuDur := 1500 * time.Millisecond
	bw1Dur := 1200 * time.Millisecond
	bwNDur := 1500 * time.Millisecond
	ptrElems := 32 * 1024 * 1024 // 128 MB
	hops := 8_000_000
	stressTick := 1 * time.Second
	stressBatch := int64(500_000)

	if *quick {
		warmupDur = 20 * time.Millisecond
		compDur = 100 * time.Millisecond
		hashDur = 100 * time.Millisecond
		fpuDur = 100 * time.Millisecond
		bw1Dur = 100 * time.Millisecond
		bwNDur = 100 * time.Millisecond
		ptrElems = 256 * 1024 // 1 MB
		hops = 100_000
		stressTick = 50 * time.Millisecond
		stressBatch = 20_000
	}

	cpus := runtime.NumCPU()
	fmt.Printf("=================================================================\n")
	fmt.Printf("综合性能基准测试 | 系统: %s/%s | 逻辑核数: %d\n", runtime.GOOS, runtime.GOARCH, cpus)
	fmt.Printf("关键指令集: %s\n", detectISA())
	fmt.Printf("=================================================================\n")

	globalCheck := warmupCPU(cpus, warmupDur)

	// 1. 数据压缩 (DEFLATE)
	compSrc := makeRealisticData(512 * 1024)
	makeCompWorker := func(_ int) func(done *atomic.Bool) (int64, float64) {
		w, _ := flate.NewWriter(io.Discard, flate.DefaultCompression)
		// 提前执行一轮，完成内部哈希表/缓冲区惰性初始化及内存页提交
		_, _ = w.Write(compSrc)
		_ = w.Close()
		return func(done *atomic.Bool) (int64, float64) {
			var bytesDone int64
			for !done.Load() {
				w.Reset(io.Discard)
				_, _ = w.Write(compSrc)
				_ = w.Close()
				bytesDone += int64(len(compSrc))
			}
			return bytesDone, float64(bytesDone & 0xff)
		}
	}
	c1, d1, s1 := runTimed(compDur, 1, makeCompWorker)
	cN, dN, sN := runTimed(compDur, cpus, makeCompWorker)
	globalCheck += s1 + sN
	mb1 := float64(c1) / 1e6 / d1.Seconds()
	mbN := float64(cN) / 1e6 / dN.Seconds()
	fmt.Printf("[1] 数据压缩 (DEFLATE/整数+分支)  | 单核: %6.1f MB/s | 全核: %7.1f MB/s (%.2fx)\n", mb1, mbN, mbN/mb1)
	compSrc = nil

	// 2. SHA-256 哈希
	hashSrc := makeRealisticData(1024 * 1024)
	makeShaWorker := func(_ int) func(done *atomic.Bool) (int64, float64) {
		h := sha256.New()
		var scratch [32]byte
		return func(done *atomic.Bool) (int64, float64) {
			var bytesDone int64
			var acc float64
			for !done.Load() {
				h.Reset()
				h.Write(hashSrc)
				sum := h.Sum(scratch[:0])
				acc += float64(sum[0])
				bytesDone += int64(len(hashSrc))
			}
			return bytesDone, acc
		}
	}
	sh1, sd1, ss1 := runTimed(hashDur, 1, makeShaWorker)
	shN, sdN, ssN := runTimed(hashDur, cpus, makeShaWorker)
	globalCheck += ss1 + ssN
	smb1 := float64(sh1) / 1e6 / sd1.Seconds()
	smbN := float64(shN) / 1e6 / sdN.Seconds()
	fmt.Printf("[2] SHA-256 哈希吞吐              | 单核: %6.1f MB/s | 全核: %7.1f MB/s (%.2fx)\n", smb1, smbN, smbN/smb1)
	hashSrc = nil

	// 3. AES-256-CTR 加密
	aesKey := make([]byte, 32)
	aesIV := make([]byte, aes.BlockSize)
	makeAesWorker := func(_ int) func(done *atomic.Bool) (int64, float64) {
		block, _ := aes.NewCipher(aesKey)
		buf := make([]byte, 512*1024)
		buf[0] = 42
		// 提前触达内存页，避免缺页异常计入测试时间
		cipher.NewCTR(block, aesIV).XORKeyStream(buf, buf)
		return func(done *atomic.Bool) (int64, float64) {
			var bytesDone int64
			for !done.Load() {
				stream := cipher.NewCTR(block, aesIV)
				stream.XORKeyStream(buf, buf)
				bytesDone += int64(len(buf))
			}
			return bytesDone, float64(buf[0])
		}
	}
	ae1, ad1, as1 := runTimed(hashDur, 1, makeAesWorker)
	aeN, adN, asN := runTimed(hashDur, cpus, makeAesWorker)
	globalCheck += as1 + asN
	amb1 := float64(ae1) / 1e6 / ad1.Seconds()
	ambN := float64(aeN) / 1e6 / adN.Seconds()
	fmt.Printf("[3] AES-256 加密吞吐              | 单核: %6.1f MB/s | 全核: %7.1f MB/s (%.2fx)\n", amb1, ambN, ambN/amb1)

	// 4. 8路独立浮点向量算力
	const vecLen = 16384
	va := make([]float32, vecLen)
	vb := make([]float32, vecLen)
	for i := 0; i < vecLen; i++ {
		va[i] = float32(i%97) * 0.01
		vb[i] = float32(i%53) * 0.02
	}
	makeFpuWorker := func(_ int) func(done *atomic.Bool) (int64, float64) {
		return func(done *atomic.Bool) (int64, float64) {
			var flops int64
			var acc float32
			var iter int
			for !done.Load() {
				for r := 0; r < 200; r++ {
					var s0, s1, s2, s3, s4, s5, s6, s7 float32
					for i := 0; i < vecLen; i += 8 {
						s0 += va[i] * vb[i]
						s1 += va[i+1] * vb[i+1]
						s2 += va[i+2] * vb[i+2]
						s3 += va[i+3] * vb[i+3]
						s4 += va[i+4] * vb[i+4]
						s5 += va[i+5] * vb[i+5]
						s6 += va[i+6] * vb[i+6]
						s7 += va[i+7] * vb[i+7]
					}
					acc += (s0 + s1 + s2 + s3 + s4 + s5 + s6 + s7) * 1e-6
					flops += int64(2 * vecLen)
				}
				iter++
				if iter&7 == 0 {
					runtime.Gosched()
				}
			}
			return flops, float64(acc)
		}
	}
	fp1, fd1, fs1 := runTimed(fpuDur, 1, makeFpuWorker)
	fpN, fdN, fsN := runTimed(fpuDur, cpus, makeFpuWorker)
	globalCheck += fs1 + fsN
	gf1 := float64(fp1) / 1e9 / fd1.Seconds()
	gfN := float64(fpN) / 1e9 / fdN.Seconds()
	fmt.Printf("[4] 8路浮点并行算力 (FP32)        | 单核: %5.2f GFLOPS | 全核: %6.2f GFLOPS (%.2fx)\n", gf1, gfN, gfN/gf1)

	// 5. 内存延迟 + 按核动态扩容并发带宽（分段实时输出）
	totalMem := cpus * 32 * 1024 * 1024
	if *quick {
		totalMem = 16 * 1024 * 1024
		if minMem := cpus * 64 * 1024; totalMem < minMem {
			totalMem = minMem
		}
	} else {
		if totalMem < 256*1024*1024 {
			totalMem = 256 * 1024 * 1024
		}
		if totalMem > 1024*1024*1024 {
			totalMem = 1024 * 1024 * 1024
		}
	}
	fmt.Printf("[5] 内存性能 (%dMB延迟+%dMB带宽) | ", (ptrElems*4)/(1024*1024), totalMem/(1024*1024))

	const stride = 16 // 按 64 字节缓存行步长建环，建表提速 20 倍
	numLines := ptrElems / stride

	nodes := make([]uint32, numLines)
	for i := range nodes {
		nodes[i] = uint32(i)
	}
	var seed uint64 = 0x123456789abcdef0
	for i := numLines - 1; i > 0; i-- {
		seed ^= seed << 13
		seed ^= seed >> 7
		seed ^= seed << 17
		j := int(seed % uint64(i))
		nodes[i], nodes[j] = nodes[j], nodes[i]
	}
	perm := make([]uint32, ptrElems)
	for i := 0; i < numLines; i++ {
		perm[i*stride] = nodes[i] * stride
	}
	nodes = nil

	idx := uint32(0)
	tLat := time.Now()
	for i := 0; i < hops; i++ {
		idx = perm[idx]
	}
	nsPerHop := float64(time.Since(tLat).Nanoseconds()) / float64(hops)
	globalCheck += float64(idx & 0xff)
	perm = nil
	runtime.GC()
	fmt.Printf("延迟: %5.1f ns | ", nsPerHop)

	chunk := (totalMem / cpus) &^ 4095
	src := make([]byte, totalMem)
	dst := make([]byte, totalMem)
	var initWg sync.WaitGroup
	for w := 0; w < cpus; w++ {
		initWg.Add(1)
		go func(id int) {
			defer initWg.Done()
			start := id * chunk
			end := start + chunk
			if id == cpus-1 {
				end = totalMem
			}
			for i := start; i < end; i += 4096 {
				src[i] = 1
				dst[i] = 1
			}
		}(w)
	}
	initWg.Wait()

	// 按 4MB 子块拷贝 + 每轮主动让出调度点，防止全核 memmove 饿死定时器
	const bwSubBlock = 4 * 1024 * 1024

	makeBwSingleWorker := func(_ int) func(done *atomic.Bool) (int64, float64) {
		return func(done *atomic.Bool) (int64, float64) {
			var copied int64
			for !done.Load() {
				for off := 0; off < totalMem && !done.Load(); off += bwSubBlock {
					end := off + bwSubBlock
					if end > totalMem {
						end = totalMem
					}
					n := copy(dst[off:end], src[off:end])
					copied += int64(2 * n)
				}
				runtime.Gosched()
			}
			return copied, float64(dst[totalMem-1])
		}
	}
	makeBwMultiWorker := func(id int) func(done *atomic.Bool) (int64, float64) {
		s := src[id*chunk : (id+1)*chunk]
		d := dst[id*chunk : (id+1)*chunk]
		return func(done *atomic.Bool) (int64, float64) {
			var copied int64
			for !done.Load() {
				for off := 0; off < len(s) && !done.Load(); off += bwSubBlock {
					end := off + bwSubBlock
					if end > len(s) {
						end = len(s)
					}
					n := copy(d[off:end], s[off:end])
					copied += int64(2 * n)
				}
				runtime.Gosched()
			}
			return copied, float64(d[len(d)-1])
		}
	}
	m1, md1, ms1 := runTimed(bw1Dur, 1, makeBwSingleWorker)
	globalCheck += ms1
	gb1 := float64(m1) / 1e9 / md1.Seconds()
	fmt.Printf("单核: %5.1f GB/s | ", gb1)

	mN, mdN, msN := runTimed(bwNDur, cpus, makeBwMultiWorker)
	globalCheck += msN
	gbN := float64(mN) / 1e9 / mdN.Seconds()
	fmt.Printf("全核: %5.1f GB/s\n", gbN)
	src, dst = nil, nil
	runtime.GC()

	// 6. 持续满载烤机（精确耗时采样）
	if *quick {
		fmt.Printf("[6] 快速持续满载烤机 (10次采样算力曲线，单位 M-ops/s):\n    ")
	} else {
		fmt.Printf("[6] 10秒持续满载烤机 (每秒算力曲线，单位 M-ops/s):\n    ")
	}
	counters := make([]PaddedCounter, cpus)
	var stopStress atomic.Bool
	var wgStress sync.WaitGroup
	stressRes := make([]float64, cpus)

	for w := 0; w < cpus; w++ {
		wgStress.Add(1)
		go func(id int) {
			defer wgStress.Done()
			x := 1.0001 + float64(id)*0.001
			y := uint64(id + 1)
			for !stopStress.Load() {
				for i := int64(0); i < stressBatch; i++ {
					x = x*1.0000001 + 0.0000001
					y = y*6364136223846793005 + 1442695040888963407
					if x > 1e6 {
						x = 1.0001
					}
				}
				counters[id].val.Add(stressBatch)
				runtime.Gosched()
			}
			stressRes[id] = x + float64(y&0xff)
		}(w)
	}

	rates := make([]float64, 10)
	var prev int64
	tLast := time.Now()
	for sec := 0; sec < 10; sec++ {
		time.Sleep(stressTick)
		var cur int64
		for i := 0; i < cpus; i++ {
			cur += counters[i].val.Load()
		}
		now := time.Now()
		elapsed := now.Sub(tLast).Seconds()
		tLast = now
		rate := float64(cur-prev) / elapsed / 1e6
		prev = cur
		rates[sec] = rate
		fmt.Printf("%.0f ", rate)
	}
	stopStress.Store(true)
	wgStress.Wait()
	for _, v := range stressRes {
		globalCheck += v
	}

	peak := rates[0]
	for _, r := range rates {
		if r > peak {
			peak = r
		}
	}
	steady := (rates[7] + rates[8] + rates[9]) / 3.0
	retention := 0.0
	if peak > 0 {
		retention = (steady / peak) * 100
	}
	fmt.Printf("\n    -> 峰值: %.0f | 稳态(末3次均): %.0f | 性能保持率: %.1f%% (校验=%.0f)\n", peak, steady, retention, globalCheck)
	fmt.Printf("=================================================================\n")
	pauseIfNeeded()
}
