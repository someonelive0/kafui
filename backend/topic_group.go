package backend

import (
	"context"

	"github.com/segmentio/kafka-go"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// From doubao, but not work

// GetTopicConsumeGroups 获取订阅该topic的消费组（在线组 + 有offset残留的离线组）
func (p *KafkaTool) GetTopicGroups(topic string, groups []string) ([]GroupOffset, error) {
	client := &kafka.Client{
		Addr:      kafka.TCP(p.KafkaConfig.Brokers[0]),
		Transport: p.sharedTransport,
	}

	group_offsets := make([]GroupOffset, 0)

	// loop to look all consumer groups for the topic
	for _, group := range groups {
		req := &kafka.OffsetFetchRequest{
			Addr:    client.Addr,
			GroupID: group,
		}
		resp, err := client.OffsetFetch(context.Background(), req)
		if err != nil {
			runtime.LogErrorf(*p.Appctx, "GetGroupOffset '%s' failed: %s", group, err)
			return nil, err
		}

		if len(resp.Topics) == 0 {
			continue
		}

		for tmptopic, offsets := range resp.Topics {
			if tmptopic != topic {
				continue
			}

			for i := range offsets {
				group_offset := GroupOffset{
					Group:           group,
					Topic:           topic,
					Partition:       offsets[i].Partition,
					CommittedOffset: offsets[i].CommittedOffset,
				}

				// get the first and last offset for the partition
				// 首先在结果集合中查找，如果没有找到，则调用kafka-go的api获取
				found_firstoffset := false
				for j := range group_offsets {
					if group_offsets[j].Topic == topic && group_offsets[j].Partition == offsets[i].Partition {
						group_offset.FirstOffset = group_offsets[j].FirstOffset
						group_offset.LastOffset = group_offsets[j].LastOffset
						found_firstoffset = true
						break
					}
				}

				if !found_firstoffset {
					first, last, err := p.GetTopicPartitionOffset(topic, group_offset.Partition)
					if err != nil {
						runtime.LogErrorf(*p.Appctx, "GetTopicPartitionOffset '%s' failed: %s", topic, err)
						return nil, err
					}
					group_offset.FirstOffset = first
					group_offset.LastOffset = last
				}

				group_offsets = append(group_offsets, group_offset)
			}
		}
	}

	return group_offsets, nil
}
