package v2

import (
	bc "application/blockchain"
	"encoding/base64"
	"encoding/json"
	"strings"
)

func isAuditLogRelatedToDevice(row map[string]interface{}, deviceID string) bool {
	// 1) 最直接：操作人就是该设备
	if s, _ := row["operator"].(string); strings.TrimSpace(s) == deviceID {
		return true
	}

	// 2) 新版审计：带业务交易ID则优先用业务交易做归属判断
	refTxID, _ := row["ref_tx_id"].(string)
	refTxID = strings.TrimSpace(refTxID)
	if refTxID != "" {
		if ok := txContainsDevice(refTxID, deviceID); ok {
			return true
		}
		return false
	}

	// 3) 老数据兜底：尝试用审计自身 tx_id 判断（仅当审计是设备发起时能命中）
	txID, _ := row["tx_id"].(string)
	txID = strings.TrimSpace(txID)
	if txID == "" {
		return false
	}
	return txContainsDevice(txID, deviceID)
}

func txContainsDevice(txID, deviceID string) bool {
	resp, err := bc.QueryTransactionByID(txID)
	if err != nil {
		return false
	}
	decoded, err := decodeProcessedTransaction(resp.Payload)
	if err != nil {
		return false
	}

	// 优先看链码返回值（业务正文）
	if rp, ok := decoded["response_payload"]; ok {
		if containsDeviceInPayload(rp, deviceID) {
			return true
		}
	}
	// 次选：入参里是否出现 deviceID（例如 query/update/delete 时常带 device）
	if args, ok := decoded["args"].([]any); ok {
		for _, a := range args {
			if s, ok := a.(string); ok && strings.TrimSpace(s) == deviceID {
				return true
			}
		}
	}
	// 再次：写集里 value 是否包含 device 字段
	if writes, ok := decoded["writes"].([]rwWrite); ok {
		for _, w := range writes {
			if containsDeviceInPayload(w.Value, deviceID) {
				return true
			}
		}
	}

	return false
}

func containsDeviceInPayload(payload any, deviceID string) bool {
	switch v := payload.(type) {
	case string:
		s := strings.TrimSpace(v)
		if s == deviceID {
			return true
		}
		// payload 是 JSON 字符串时，尝试解析
		if strings.HasPrefix(s, "{") && strings.HasSuffix(s, "}") {
			var m map[string]any
			if json.Unmarshal([]byte(s), &m) == nil {
				return containsDeviceInPayload(m, deviceID)
			}
		}
		return strings.Contains(s, deviceID)
	case map[string]any:
		// 常见字段：device / device_account_id
		if s, _ := v["device"].(string); strings.TrimSpace(s) == deviceID {
			return true
		}
		if s, _ := v["device_account_id"].(string); strings.TrimSpace(s) == deviceID {
			return true
		}
		// 递归扫描（避免业务结构变化）
		for _, vv := range v {
			if containsDeviceInPayload(vv, deviceID) {
				return true
			}
		}
		return false
	case []any:
		for _, vv := range v {
			if containsDeviceInPayload(vv, deviceID) {
				return true
			}
		}
		return false
	case []byte:
		// 不太会到这里，兜底
		return containsDeviceInPayload(string(v), deviceID)
	case nil:
		return false
	default:
		// decodeArg 二进制会返回 {"base64": "..."}
		if m, ok := v.(map[string]any); ok {
			if b64, _ := m["base64"].(string); b64 != "" {
				if raw, err := base64.StdEncoding.DecodeString(b64); err == nil {
					return containsDeviceInPayload(string(raw), deviceID)
				}
			}
		}
		return false
	}
}

