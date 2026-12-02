package backend

// From doubao, but not work

/*
// GetTopicConsumeGroups 获取订阅该topic的消费组（在线组 + 有offset残留的离线组）
func (p *KafkaTool) GetTopicConsumeGroups(ctx context.Context, brokers []string, targetTopic string) ([]string, error) {
	client := &kafka.Client{
		Addr:      kafka.TCP(p.KafkaConfig.Brokers[0]),
		Transport: p.sharedTransport,
	}

	// 1. 列出集群全部消费组
	groupsreq := &kafka.ListGroupsRequest{Addr: client.Addr}
	listGroupsResp, err := client.ListGroups(context.Background(), groupsreq)
	if err != nil {
		return nil, err
	}
	var allGroupIDs []string
	for _, g := range listGroupsResp.Groups {
		allGroupIDs = append(allGroupIDs, g.GroupID)
	}

	groupSet := make(map[string]struct{})

	// 2. DescribeGroups 解析在线成员订阅信息（优先）
	descReq := &kafka.DescribeGroupsRequest{
		Addr:     client.Addr,
		GroupIDs: allGroupIDs,
	}
	descResp, err := client.DescribeGroups(ctx, descReq)
	if err != nil {
		return nil, err
	}
	for _, g := range descResp.Groups {
		for _, m := range g.Members {
			// 解析MemberMetadata（订阅信息）
			var sub consumer.Subscription
			if err := sub.UnmarshalBinary(m.MemberMetadata); err == nil {
				for _, t := range sub.Topics {
					if t == targetTopic {
						groupSet[g.GroupID] = struct{}{}
						break
					}
				}
			}
		}
	}

	// 3. 兜底：检查剩下的组，是否在该topic存在提交offset（Empty离线组）
	partitions, err := client.ReadPartitions(ctx, targetTopic)
	if err != nil {
		return nil, err
	}
	var pids []int
	for _, p := range partitions {
		pids = append(pids, p.ID)
	}

	for _, gid := range allGroupIDs {
		if _, ok := groupSet[gid]; ok {
			continue
		}
		ofReq := kafka.OffsetFetchRequest{
			GroupID: gid,
			Topics: map[string][]int{
				targetTopic: pids,
			},
		}
		ofResp, err := client.OffsetFetch(ctx, ofReq)
		if err != nil {
			continue
		}
		topicOffsets, ok := ofResp.Topics[targetTopic]
		if !ok {
			continue
		}
		// 只要任意一个分区offset != -1，说明这个组曾经消费过这个topic
		hasCommit := false
		for _, o := range topicOffsets {
			if o.Offset != -1 {
				hasCommit = true
				break
			}
		}
		if hasCommit {
			groupSet[gid] = struct{}{}
		}
	}

	// 转成slice
	var result []string
	for g := range groupSet {
		result = append(result, g)
	}
	return result, nil
}

func main() {
	ctx := context.Background()
	brokers := []string{"127.0.0.1:9092"}
	topic := "test-topic"

	groups, err := GetTopicConsumeGroups(ctx, brokers, topic)
	if err != nil {
		panic(err)
	}
	fmt.Printf("topic [%s] 被这些消费组消费：\n", topic)
	for _, g := range groups {
		fmt.Println("-", g)
	}
}

*/
