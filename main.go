package main

import (
	"fmt"
	"runtime"
	"sync"
	"time"
)

func work(iters int) float64 {
	x := 1.000001
	for i := 0; i < iters; i++ {
		x = x*1.0000001 + 0.0000001
		if x > 1e6 {
			x = 1.000001
		}
	}
	return x
}

func benchCPU(workers, iters int) (time.Duration, float64) {
	var wg sync.WaitGroup
	res := make([]float64, workers)
	t0 := time.Now()
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			res[id] = work(iters)
		}(w)
	}
	wg.Wait()
	dt := time.Since(t0)
	sum := 0.0
	for _, v := range res {
		sum += v
	}
	return dt, sum
}

func main() {
	cpus := runtime.NumCPU()
	const iters = 300_000_000

	_, _ = benchCPU(1, 10_000_000) // 预热
	d1, s1 := benchCPU(1, iters)
	dAll, sAll := benchCPU(cpus, iters) // 每个线程都干同样一份活，测总耗时
	speedup := float64(cpus) * d1.Seconds() / dAll.Seconds()

	// 内存拷贝带宽 (256MB 绕过 L3 缓存)
	const size = 256 * 1024 * 1024
	src := make([]byte, size)
	dst := make([]byte, size)
	for i := 0; i < size; i += 4096 {
		src[i] = 1
		dst[i] = 1
	}
	copy(dst, src) // 预热
	t0 := time.Now()
	for i := 0; i < 5; i++ {
		copy(dst, src)
	}
	memTime := time.Since(t0).Seconds() / 5.0
	bw := (2.0 * float64(size) / 1e9) / memTime

	fmt.Printf("系统: %s/%s | 系统显示核数: %d\n", runtime.GOOS, runtime.GOARCH, cpus)
	fmt.Printf("单核耗时: %.3fs | 全核并发(%d份任务)耗时: %.3fs\n", d1.Seconds(), cpus, dAll.Seconds())
	fmt.Printf("实际等效真核加速比: %.2fx (校验=%.1f/%d)\n", speedup, s1+sAll, dst[size-1])
	fmt.Printf("内存拷贝带宽: %.1f GB/s\n", bw)
}
