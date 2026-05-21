package v2

import (
	bc "application/blockchain"
	"application/pkg/app"
	"encoding/base64"
	"fmt"
	"net/http"
	"time"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
	"github.com/golang/protobuf/proto"
	cb "github.com/hyperledger/fabric-protos-go/common"
	rwset "github.com/hyperledger/fabric-protos-go/ledger/rwset"
	kvrwset "github.com/hyperledger/fabric-protos-go/ledger/rwset/kvrwset"
	pb "github.com/hyperledger/fabric-protos-go/peer"
)

type queryTransactionDetailBody struct {
	TxID string `json:"tx_id" binding:"required"`
}

// QueryTransactionDetail 按交易ID查询交易内容（用于审计页面展示）
func QueryTransactionDetail(c *gin.Context) {
	appG := app.Gin{C: c}
	body := new(queryTransactionDetailBody)
	if err := c.ShouldBind(body); err != nil {
		appG.Response(http.StatusBadRequest, "失败", fmt.Sprintf("参数出错%s", err.Error()))
		return
	}

	resp, err := bc.QueryTransactionByID(body.TxID)
	if err != nil {
		appG.Response(http.StatusInternalServerError, "失败", err.Error())
		return
	}

	out, err := decodeProcessedTransaction(resp.Payload)
	if err != nil {
		// 解不出来也别让前端空白：返回原始 payload 便于排查
		appG.Response(http.StatusOK, "成功", map[string]any{
			"tx_id":      body.TxID,
			"raw_base64": base64.StdEncoding.EncodeToString(resp.Payload),
			"decode_err": err.Error(),
		})
		return
	}
	out["raw_base64"] = base64.StdEncoding.EncodeToString(resp.Payload)
	appG.Response(http.StatusOK, "成功", out)
}

func decodeProcessedTransaction(b []byte) (map[string]any, error) {
	var pt pb.ProcessedTransaction
	if err := proto.Unmarshal(b, &pt); err != nil {
		return nil, fmt.Errorf("processedTransaction反序列化失败: %w", err)
	}
	if pt.TransactionEnvelope == nil {
		return nil, fmt.Errorf("TransactionEnvelope为空")
	}
	var payload cb.Payload
	if err := proto.Unmarshal(pt.TransactionEnvelope.Payload, &payload); err != nil {
		return nil, fmt.Errorf("payload反序列化失败: %w", err)
	}

	out := map[string]any{}

	if payload.Header != nil && payload.Header.ChannelHeader != nil {
		var ch cb.ChannelHeader
		if err := proto.Unmarshal(payload.Header.ChannelHeader, &ch); err == nil {
			out["tx_id"] = ch.TxId
			out["channel_id"] = ch.ChannelId
			out["type"] = ch.Type
			if ch.Timestamp != nil {
				out["timestamp"] = time.Unix(ch.Timestamp.Seconds, int64(ch.Timestamp.Nanos)).Format("2006-01-02 15:04:05")
			}
		}
	}

	// 仅解析常见的 ENDORSER_TRANSACTION，其他类型保持 raw_base64 即可
	var tx pb.Transaction
	if err := proto.Unmarshal(payload.Data, &tx); err != nil {
		return out, fmt.Errorf("transaction反序列化失败: %w", err)
	}
	if len(tx.Actions) == 0 {
		return out, nil
	}

	// 取第一条 action（本项目的 invoke/submit 通常只有 1 条）
	var cap pb.ChaincodeActionPayload
	if err := proto.Unmarshal(tx.Actions[0].Payload, &cap); err != nil {
		return out, fmt.Errorf("chaincodeActionPayload反序列化失败: %w", err)
	}

	// 解析背书执行结果：链码返回值（正文）+ 读写集（写入的 key/value）
	if cap.Action != nil && len(cap.Action.ProposalResponsePayload) > 0 {
		var prp pb.ProposalResponsePayload
		if err := proto.Unmarshal(cap.Action.ProposalResponsePayload, &prp); err == nil && len(prp.Extension) > 0 {
			var cca pb.ChaincodeAction
			if err := proto.Unmarshal(prp.Extension, &cca); err == nil {
				// 链码返回值（最接近“正文”）
				if cca.Response != nil && len(cca.Response.Payload) > 0 {
					out["response_payload"] = decodeArg(cca.Response.Payload)
				}
				// 写集（把真正落账本的内容也解析出来）
				if len(cca.Results) > 0 {
					if writes, err := decodeRwsetWrites(cca.Results); err == nil {
						out["writes"] = writes
					} else {
						out["writes_decode_err"] = err.Error()
					}
				}
			}
		}
	}

	// 解析提案 payload -> 调用信息（chaincode / fcn / args）
	var cpp pb.ChaincodeProposalPayload
	if err := proto.Unmarshal(cap.ChaincodeProposalPayload, &cpp); err == nil {
		var cis pb.ChaincodeInvocationSpec
		if err := proto.Unmarshal(cpp.Input, &cis); err == nil && cis.ChaincodeSpec != nil && cis.ChaincodeSpec.Input != nil {
			if cis.ChaincodeSpec.ChaincodeId != nil {
				out["chaincode"] = cis.ChaincodeSpec.ChaincodeId.Name
			}
			args := make([]any, 0, len(cis.ChaincodeSpec.Input.Args))
			for _, a := range cis.ChaincodeSpec.Input.Args {
				args = append(args, decodeArg(a))
			}
			if len(args) > 0 {
				out["function"] = args[0]
				if len(args) > 1 {
					out["args"] = args[1:]
				} else {
					out["args"] = []any{}
				}
			}
		}
	}

	return out, nil
}

type rwWrite struct {
	Namespace string `json:"namespace"`
	Key       string `json:"key"`
	Value     any    `json:"value"`
}

func decodeRwsetWrites(b []byte) ([]rwWrite, error) {
	var txrw rwset.TxReadWriteSet
	if err := proto.Unmarshal(b, &txrw); err != nil {
		return nil, fmt.Errorf("txrwset反序列化失败: %w", err)
	}
	out := make([]rwWrite, 0, 8)
	for _, ns := range txrw.NsRwset {
		if ns == nil || len(ns.Rwset) == 0 {
			continue
		}
		var kv kvrwset.KVRWSet
		if err := proto.Unmarshal(ns.Rwset, &kv); err != nil {
			continue
		}
		for _, w := range kv.Writes {
			if w == nil {
				continue
			}
			out = append(out, rwWrite{
				Namespace: ns.Namespace,
				Key:       w.Key,
				Value:     decodeArg(w.Value),
			})
		}
	}
	return out, nil
}

func decodeArg(b []byte) any {
	if len(b) == 0 {
		return ""
	}
	if utf8.Valid(b) {
		s := string(b)
		// 粗略判断是否“可读”
		for _, r := range s {
			if r == '\u0000' {
				return map[string]any{"base64": base64.StdEncoding.EncodeToString(b)}
			}
		}
		return s
	}
	return map[string]any{"base64": base64.StdEncoding.EncodeToString(b)}
}

