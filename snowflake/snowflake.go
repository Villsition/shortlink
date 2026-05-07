package snowflake

import (
	"errors"
	"sync"
	"time"
)

type Snowflake struct {
	mu            sync.Mutex
	lastTimestamp int64 // 上次生成ID的时间戳
	workerId      int64 // 机器ID（0-31）
	datacenterId  int64 // 数据中心ID（0-31）
	sequence      int64 // 序列号（0-4095）
}

const (
	epoch            int64 = 1640995200000 // 起始时间戳（2022-01-01 00:00:00）
	workerIdBits     int64 = 5             // 机器ID位数
	datacenterIdBits int64 = 5             // 数据中心ID位数
	sequenceBits     int64 = 12            // 序列号位数

	maxWorkerId     int64 = -1 ^ (-1 << workerIdBits)     // 最大机器ID：31
	maxDatacenterId int64 = -1 ^ (-1 << datacenterIdBits) // 最大数据中心ID：31
	maxSequence     int64 = -1 ^ (-1 << sequenceBits)     // 最大序列号：4095

	workerIdShift     int64 = sequenceBits                                   // 机器ID左移位数：12
	datacenterIdShift int64 = sequenceBits + workerIdBits                    // 数据中心ID左移位数：17
	timestampShift    int64 = sequenceBits + workerIdBits + datacenterIdBits // 时间戳左移位数：22
)

func NewSnowflake(workerId, datacenterId int64) (*Snowflake, error) {
	if workerId < 0 || workerId > maxWorkerId {
		return nil, errors.New("workerId超出范围")
	}
	if datacenterId < 0 || datacenterId > maxDatacenterId {
		return nil, errors.New("datacenterId超出范围")
	}

	return &Snowflake{
		lastTimestamp: 0,
		workerId:      workerId,
		datacenterId:  datacenterId,
		sequence:      0,
	}, nil
}

func (s *Snowflake) waitNextMillis(lastTimestamp int64) int64 {
	timestamp := time.Now().UnixMilli()
	for timestamp <= lastTimestamp {
		timestamp = time.Now().UnixMilli()
	}
	return timestamp
}

func (s *Snowflake) NextId() (int64, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	timestamp := time.Now().UnixMilli()

	if timestamp < s.lastTimestamp {
		return 0, errors.New("时钟回拨,拒绝生成ID")
	}

	if timestamp == s.lastTimestamp {
		s.sequence = (s.sequence + 1) & maxSequence
		if s.sequence == 0 {
			timestamp = s.waitNextMillis(s.lastTimestamp)
		}
	} else {
		s.sequence = 0
	}
	s.lastTimestamp = timestamp

	id := ((timestamp - epoch) << timestampShift) |
		(s.datacenterId << datacenterIdShift) |
		(s.workerId << workerIdShift) |
		s.sequence

	return id, nil
}
