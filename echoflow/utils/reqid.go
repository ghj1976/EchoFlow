package utils

import (
	"crypto/sha1"
	"encoding/base64"
	"fmt"
	"os"
	"sync/atomic"
	"time"
)

var (
	instanceID  []byte // 4字节实例标识
	lastTimeSeq uint64 // 原子变量：高48位时间戳，低16位序列号
)

func init() {
	// 产生 4字节的 instanceID
	// 初始化实例标识（主机名+进程ID的哈希）
	hostname, err := os.Hostname()
	pid := os.Getpid()
	var data string
	if err != nil {
		// 如果获取主机名失败，使用随机数+进程ID
		data = fmt.Sprintf("%d:%d", time.Now().UnixNano(), pid)
	} else {
		data = fmt.Sprintf("%s:%d", hostname, pid)
	}

	// SHA1 哈希函数会将整个输入字符串（包含主机名和进程ID）一起计算，生成一个160位（20字节）的哈希值
	// 取前4字节虽然会截断哈希值，但这4字节的值是由完整的输入（包括主机名和进程ID）共同决定的
	// SHA1 具有雪崂效应，输入的微小变化都会导致完全不同的哈希值，所以即使是同一台机器上的不同进程，它们的 instanceID 也会完全不同
	hash := sha1.Sum([]byte(data))
	instanceID = hash[:4] // 取前4字节作为实例标识
}

// 生成可读性高的唯一请求ID
func GenerateRequestID() string {
	// 生成日期前缀（4字节） + 原ID（16字节） = 总长度20字节
	datePrefix := time.Now().Format("0102") // 格式化为月日
	rawID := generateBaseID()               // 原有生成逻辑
	return fmt.Sprintf("%s%s", datePrefix, rawID)
}

// 保证分布式环境下全局唯一的请求ID
// 时间相关：使用毫秒级时间戳（48位，可表示到公元10889年）
// 多机器支持：通过主机名和进程ID生成4字节实例标识
// 多进程支持：每个进程生成独立实例标识
// 全局唯一：结合时间戳、实例标识和序列号（16位）
// 短长度：固定16字符（Base64编码12字节二进制数据）
// 高并发安全：使用原子操作处理序列号
func generateBaseID() string {
	// 生成12字节的二进制数据
	var buf [12]byte

	// 获取当前时间并生成序列号
	now, seq := getTimeAndSeq()

	// 填充时间戳（6字节，48位）
	buf[0] = byte(now >> 40)
	buf[1] = byte(now >> 32)
	buf[2] = byte(now >> 24)
	buf[3] = byte(now >> 16)
	buf[4] = byte(now >> 8)
	buf[5] = byte(now)

	// 填充实例标识（4字节）
	copy(buf[6:10], instanceID)

	// 填充序列号（2字节）
	buf[10] = byte(seq >> 8)
	buf[11] = byte(seq)

	// Base64 URL编码（无填充）
	return base64.URLEncoding.EncodeToString(buf[:])[:16]
}

func getTimeAndSeq() (uint64, uint16) {
	for {
		old := atomic.LoadUint64(&lastTimeSeq)
		oldTime := old >> 16           // 高48位是时间戳
		oldSeq := uint16(old & 0xFFFF) // 低16位是序列号

		now := uint64(time.Now().UnixMilli())

		switch {
		case now > oldTime:
			// 新时间窗口，重置序列号
			newVal := (now << 16)
			if atomic.CompareAndSwapUint64(&lastTimeSeq, old, newVal) {
				return now, 0
			}
		case oldSeq < 0xFFFF:
			// 同一时间窗口，递增序列号
			newVal := (oldTime << 16) | uint64(oldSeq+1)
			if atomic.CompareAndSwapUint64(&lastTimeSeq, old, newVal) {
				return oldTime, oldSeq + 1
			}
		default:
			// 序列号耗尽，等待下一时间窗口
			time.Sleep(time.Millisecond)
		}
	}
}
