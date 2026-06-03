package mq

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"

	"point-order/pkg/logger"

	"go.uber.org/zap"
)

// Stream Redis Stream 消息队列封装
type Stream struct {
	rdb *redis.Client
}

// NewStream 创建 Stream 实例
func NewStream(rdb *redis.Client) *Stream {
	return &Stream{rdb: rdb}
}

// Publish 发布消息到 Stream
func (s *Stream) Publish(ctx context.Context, stream string, payload interface{}) error {
	data, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("marshal payload: %w", err)
	}

	_, err = s.rdb.XAdd(ctx, &redis.XAddArgs{
		Stream: stream,
		Values: map[string]interface{}{
			"data": string(data),
		},
	}).Result()

	if err != nil {
		return fmt.Errorf("xadd to stream %s: %w", stream, err)
	}
	return nil
}

// CreateGroup 创建消费者组（如果不存在）
func (s *Stream) CreateGroup(ctx context.Context, stream, group string) error {
	err := s.rdb.XGroupCreateMkStream(ctx, stream, group, "0").Err()
	if err != nil && err.Error() != "BUSYGROUP Consumer Group name already exists" {
		return fmt.Errorf("create group %s on stream %s: %w", group, stream, err)
	}
	return nil
}

// Consume 阻塞消费消息
func (s *Stream) Consume(ctx context.Context, stream, group, consumer string, handler func(msgID string, data []byte) error) {
	for {
		select {
		case <-ctx.Done():
			logger.Info("stream consumer stopped", zap.String("stream", stream), zap.String("consumer", consumer))
			return
		default:
		}

		results, err := s.rdb.XReadGroup(ctx, &redis.XReadGroupArgs{
			Group:    group,
			Consumer: consumer,
			Streams:  []string{stream, ">"},
			Count:    10,
			Block:    3 * time.Second,
		}).Result()

		if err != nil {
			if err == redis.Nil {
				continue
			}
			if ctx.Err() != nil {
				return
			}
			logger.Error("xreadgroup error", zap.Error(err), zap.String("stream", stream))
			time.Sleep(time.Second)
			continue
		}

		for _, result := range results {
			for _, msg := range result.Messages {
				data, ok := msg.Values["data"].(string)
				if !ok {
					logger.Warn("invalid message format", zap.String("msgID", msg.ID))
					s.rdb.XAck(ctx, stream, group, msg.ID)
					continue
				}

				if err := handler(msg.ID, []byte(data)); err != nil {
					logger.Error("handle message failed",
						zap.String("stream", stream),
						zap.String("msgID", msg.ID),
						zap.Error(err),
					)
					// 不 ACK，等待重试
					continue
				}

				s.rdb.XAck(ctx, stream, group, msg.ID)
			}
		}
	}
}

// MoveToDead 将消息移动到死信队列
func (s *Stream) MoveToDead(ctx context.Context, srcStream, deadStream, group, msgID string, data []byte) error {
	// 写入死信队列
	_, err := s.rdb.XAdd(ctx, &redis.XAddArgs{
		Stream: deadStream,
		Values: map[string]interface{}{
			"data":       string(data),
			"src_stream": srcStream,
			"src_msg_id": msgID,
			"dead_at":    time.Now().UTC().Format(time.RFC3339),
		},
	}).Result()
	if err != nil {
		return fmt.Errorf("move to dead letter: %w", err)
	}

	// ACK 原消息
	s.rdb.XAck(ctx, srcStream, group, msgID)
	return nil
}
