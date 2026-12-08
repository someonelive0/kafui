package backend

import (
	"context"
	"fmt"
	"net"
	"time"

	"github.com/segmentio/kafka-go"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

type ConfigService struct {
	Appctx   *context.Context
	Filename string
	Myconfig *MyConfig
}

func (p *ConfigService) LoadConfig() error {
	myconfig, err := LoadConfig(p.Filename)
	if err != nil {
		runtime.LogInfof(*p.Appctx, "LoadConfig '%s' error: %v", p.Filename, err)
		return err
	}
	p.Myconfig = myconfig
	// runtime.LogInfof(*p.Appctx, "LoadConfig success: %s", p.Myconfig.Dump())

	return nil
}

func (p *ConfigService) GetKafkaConfigs() ([]KafkaConfig, error) {
	err := p.LoadConfig()
	if err != nil {
		return nil, err
	}

	return p.Myconfig.KafkaConfigs, nil
}

func (p *ConfigService) GetKafkaConfig(name string) (*KafkaConfig, error) {
	for _, v := range p.Myconfig.KafkaConfigs {
		if v.Name == name {
			return &v, nil
		}
	}
	return nil, fmt.Errorf("not found connection '%s'", name)
}

func (p *ConfigService) AddKafkaConfig(name, templateName string) (*KafkaConfig, error) {
	newKafkaConfig := NewKafkaConfig()
	for _, v := range p.Myconfig.KafkaConfigs {
		if v.Name == name {
			return nil, fmt.Errorf("connection '%s' had existed", name)
		}
		if v.Name == templateName {
			*newKafkaConfig = v
		}
	}

	// new a KafkaConfig and return it
	newKafkaConfig.Name = name
	// if name is a IP, set it as broker
	if ipaddr := net.ParseIP(name); ipaddr != nil {
		newKafkaConfig.Brokers = []string{name + ":9092"}
	}

	// append new kafkaConfig to config file
	p.Myconfig.KafkaConfigs = append(p.Myconfig.KafkaConfigs, *newKafkaConfig)
	SaveConfig(p.Myconfig, p.Filename)

	return newKafkaConfig, nil
}

func (p *ConfigService) UpdateKafkaConfig(kafkaConfig *KafkaConfig) error {
	for i := range p.Myconfig.KafkaConfigs {
		if p.Myconfig.KafkaConfigs[i].Name == kafkaConfig.Name {
			p.Myconfig.KafkaConfigs[i] = *kafkaConfig
			SaveConfig(p.Myconfig, p.Filename)
			return nil
		}
	}
	return fmt.Errorf("not found connection '%s'", kafkaConfig.Name)
}

func (p *ConfigService) DeleteKafkaConfig(name string) error {
	for i := range p.Myconfig.KafkaConfigs {
		if p.Myconfig.KafkaConfigs[i].Name == name {
			p.Myconfig.KafkaConfigs = append(p.Myconfig.KafkaConfigs[:i], p.Myconfig.KafkaConfigs[i+1:]...)
			SaveConfig(p.Myconfig, p.Filename)
			return nil
		}
	}
	return fmt.Errorf("not found connection '%s'", name)
}

// test conn config wether can connect database
// param kafkaConfig maybe not stored in config file, it can be temp var
// return db version by map
func (p *ConfigService) TestKafkaConfig(kafkaConfig *KafkaConfig) (*Broker, error) {
	for _, v := range p.Myconfig.KafkaConfigs {
		if v.Name == kafkaConfig.Name {

			brokers, err := TestKafa(kafkaConfig)
			// fmt.Printf("brokers: %v\n", brokers)
			return brokers, err
		}
	}

	return nil, fmt.Errorf("not found connection '%s'", kafkaConfig.Name)
}

func (p *ConfigService) GetConfigApiVersions(kafkaConfig *KafkaConfig) (string, error) {
	for _, v := range p.Myconfig.KafkaConfigs {
		if v.Name == kafkaConfig.Name {

			versions, err := ApiVersions(kafkaConfig)
			// fmt.Printf("brokers: %v\n", brokers)
			return versions, err
		}
	}

	return "", fmt.Errorf("not found connection '%s'", kafkaConfig.Name)
}

func (p *ConfigService) GetBrokerApiVersions(kafkaConfig *KafkaConfig) (string, error) {
	mechanism, err := KafkaMechanism(kafkaConfig.SaslMechanism,
		kafkaConfig.User, kafkaConfig.Password)
	if err != nil {
		return "", err
	}

	client := &kafka.Client{
		Addr: kafka.TCP(kafkaConfig.Brokers[0]),
		Transport: &kafka.Transport{
			DialTimeout: time.Duration(kafkaConfig.Timeout) * time.Second,
			IdleTimeout: 600 * time.Second,
			SASL:        mechanism,
		},
	}

	verreq := kafka.ApiVersionsRequest{
		Addr: kafka.TCP(kafkaConfig.Brokers[0]),
	}
	verresp, err := client.ApiVersions(context.Background(), &verreq)
	if err != nil {
		return "", err
	}
	// fmt.Printf("verresp: %#v\n", verresp)
	for _, v := range verresp.ApiKeys {
		if v.ApiName == "ApiVersions" { // v.ApiKey == 18
			return fmt.Sprintf("%d", v.MaxVersion), nil
		}
	}

	return "", fmt.Errorf("not found ApiVersions")
}

/*
kafka server 4.0 return ApiVersion looks like:
[
	{"ApiKey":0,"ApiName":"Produce","MinVersion":0,"MaxVersion":12},
	{"ApiKey":1,"ApiName":"Fetch","MinVersion":4,"MaxVersion":17},
	{"ApiKey":2,"ApiName":"ListOffsets","MinVersion":1,"MaxVersion":10},
	{"ApiKey":3,"ApiName":"Metadata","MinVersion":0,"MaxVersion":13},
	{"ApiKey":8,"ApiName":"OffsetCommit","MinVersion":2,"MaxVersion":9},
	{"ApiKey":9,"ApiName":"OffsetFetch","MinVersion":1,"MaxVersion":9},
	{"ApiKey":10,"ApiName":"FindCoordinator","MinVersion":0,"MaxVersion":6},
	{"ApiKey":11,"ApiName":"JoinGroup","MinVersion":2,"MaxVersion":9},
	{"ApiKey":12,"ApiName":"Heartbeat","MinVersion":0,"MaxVersion":4},
	{"ApiKey":13,"ApiName":"LeaveGroup","MinVersion":0,"MaxVersion":5},
	{"ApiKey":14,"ApiName":"SyncGroup","MinVersion":0,"MaxVersion":5},
	{"ApiKey":15,"ApiName":"DescribeGroups","MinVersion":0,"MaxVersion":6},
	{"ApiKey":16,"ApiName":"ListGroups","MinVersion":0,"MaxVersion":5},
	{"ApiKey":17,"ApiName":"SaslHandshake","MinVersion":0,"MaxVersion":1},
	{"ApiKey":18,"ApiName":"ApiVersions","MinVersion":0,"MaxVersion":4},
	{"ApiKey":19,"ApiName":"CreateTopics","MinVersion":2,"MaxVersion":7},
	{"ApiKey":20,"ApiName":"DeleteTopics","MinVersion":1,"MaxVersion":6},
	{"ApiKey":21,"ApiName":"DeleteRecords","MinVersion":0,"MaxVersion":2},
	{"ApiKey":22,"ApiName":"InitProducerId","MinVersion":0,"MaxVersion":5},
	{"ApiKey":23,"ApiName":"OffsetForLeaderEpoch","MinVersion":2,"MaxVersion":4},
	{"ApiKey":24,"ApiName":"AddPartitionsToTxn","MinVersion":0,"MaxVersion":5},
	{"ApiKey":25,"ApiName":"AddOffsetsToTxn","MinVersion":0,"MaxVersion":4},
	{"ApiKey":26,"ApiName":"EndTxn","MinVersion":0,"MaxVersion":5},
	{"ApiKey":27,"ApiName":"WriteTxnMarkers","MinVersion":1,"MaxVersion":1},
	{"ApiKey":28,"ApiName":"TxnOffsetCommit","MinVersion":0,"MaxVersion":5},
	{"ApiKey":29,"ApiName":"DescribeAcls","MinVersion":1,"MaxVersion":3},
	{"ApiKey":30,"ApiName":"CreateAcls","MinVersion":1,"MaxVersion":3},
	{"ApiKey":31,"ApiName":"DeleteAcls","MinVersion":1,"MaxVersion":3},
	{"ApiKey":32,"ApiName":"DescribeConfigs","MinVersion":1,"MaxVersion":4},
	{"ApiKey":33,"ApiName":"AlterConfigs","MinVersion":0,"MaxVersion":2},
	{"ApiKey":34,"ApiName":"AlterReplicaLogDirs","MinVersion":1,"MaxVersion":2},
	{"ApiKey":35,"ApiName":"DescribeLogDirs","MinVersion":1,"MaxVersion":4},
	{"ApiKey":36,"ApiName":"SaslAuthenticate","MinVersion":0,"MaxVersion":2},
	{"ApiKey":37,"ApiName":"CreatePartitions","MinVersion":0,"MaxVersion":3},
	{"ApiKey":38,"ApiName":"CreateDelegationToken","MinVersion":1,"MaxVersion":3},
	{"ApiKey":39,"ApiName":"RenewDelegationToken","MinVersion":1,"MaxVersion":2},
	{"ApiKey":40,"ApiName":"ExpireDelegationToken","MinVersion":1,"MaxVersion":2},
	{"ApiKey":41,"ApiName":"DescribeDelegationToken","MinVersion":1,"MaxVersion":3},
	{"ApiKey":42,"ApiName":"DeleteGroups","MinVersion":0,"MaxVersion":2},
	{"ApiKey":43,"ApiName":"ElectLeaders","MinVersion":0,"MaxVersion":2},
	{"ApiKey":44,"ApiName":"IncrementalAlterConfigs","MinVersion":0,"MaxVersion":1},
	{"ApiKey":45,"ApiName":"AlterPartitionReassignments","MinVersion":0,"MaxVersion":0},
	{"ApiKey":46,"ApiName":"ListPartitionReassignments","MinVersion":0,"MaxVersion":0},
	{"ApiKey":47,"ApiName":"OffsetDelete","MinVersion":0,"MaxVersion":0},
	{"ApiKey":48,"ApiName":"DescribeClientQuotas","MinVersion":0,"MaxVersion":1},
	{"ApiKey":49,"ApiName":"AlterClientQuotas","MinVersion":0,"MaxVersion":1},
	{"ApiKey":50,"ApiName":"DescribeUserScramCredentials","MinVersion":0,"MaxVersion":0},
	{"ApiKey":51,"ApiName":"AlterUserScramCredentials","MinVersion":0,"MaxVersion":0},
	{"ApiKey":55,"ApiName":"55","MinVersion":0,"MaxVersion":2},
	{"ApiKey":57,"ApiName":"57","MinVersion":0,"MaxVersion":2},
	{"ApiKey":60,"ApiName":"60","MinVersion":0,"MaxVersion":2},
	{"ApiKey":61,"ApiName":"61","MinVersion":0,"MaxVersion":0},
	{"ApiKey":64,"ApiName":"64","MinVersion":0,"MaxVersion":0},
	{"ApiKey":65,"ApiName":"65","MinVersion":0,"MaxVersion":0},
	{"ApiKey":66,"ApiName":"66","MinVersion":0,"MaxVersion":1},
	{"ApiKey":68,"ApiName":"68","MinVersion":0,"MaxVersion":1},
	{"ApiKey":69,"ApiName":"69","MinVersion":0,"MaxVersion":1},
	{"ApiKey":74,"ApiName":"74","MinVersion":0,"MaxVersion":0},
	{"ApiKey":75,"ApiName":"75","MinVersion":0,"MaxVersion":0},
	{"ApiKey":80,"ApiName":"80","MinVersion":0,"MaxVersion":0},
	{"ApiKey":81,"ApiName":"81","MinVersion":0,"MaxVersion":0}
]
*/
