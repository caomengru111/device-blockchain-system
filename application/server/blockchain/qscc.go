package blockchain

import (
	"github.com/hyperledger/fabric-sdk-go/pkg/client/channel"
	"github.com/hyperledger/fabric-sdk-go/pkg/fabsdk"
)

// QueryTransactionByID 通过系统链码 QSCC 查询交易（返回 ProcessedTransaction protobuf bytes）
func QueryTransactionByID(txID string) (channel.Response, error) {
	ctx := sdk.ChannelContext(channelName, fabsdk.WithUser(user))
	cli, err := channel.New(ctx)
	if err != nil {
		return channel.Response{}, err
	}
	return cli.Query(channel.Request{
		ChaincodeID: "qscc",
		Fcn:         "GetTransactionByID",
		Args:        [][]byte{[]byte(channelName), []byte(txID)},
	}, channel.WithTargetEndpoints(endpoints...))
}

