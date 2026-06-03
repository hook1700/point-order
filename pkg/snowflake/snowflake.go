package snowflake

import (
	"sync"
	"time"

	"github.com/sony/sonyflake"
)

var (
	sf   *sonyflake.Sonyflake
	once sync.Once
)

// Init 初始化 Snowflake ID 生成器
func Init(machineID uint16) {
	once.Do(func() {
		st := sonyflake.Settings{
			StartTime: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
			MachineID: func() (uint16, error) {
				return machineID, nil
			},
		}
		sf = sonyflake.NewSonyflake(st)
		if sf == nil {
			panic("failed to init sonyflake")
		}
	})
}

// GenID 生成唯一 ID
func GenID() (int64, error) {
	if sf == nil {
		Init(1)
	}
	id, err := sf.NextID()
	if err != nil {
		return 0, err
	}
	return int64(id), nil
}

// MustGenID 生成唯一 ID，失败则 panic
func MustGenID() int64 {
	id, err := GenID()
	if err != nil {
		panic("snowflake: failed to generate ID: " + err.Error())
	}
	return id
}
