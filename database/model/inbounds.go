package model

import (
	"encoding/json"
)

type Inbound struct {
	Id   uint   `json:"id" form:"id" gorm:"primaryKey;autoIncrement"`
	Type string `json:"type" form:"type"`
	Tag  string `json:"tag" form:"tag" gorm:"unique"`

	// Foreign key to tls table
	TlsId uint `json:"tls_id" form:"tls_id"`
	Tls   *Tls `json:"tls" form:"tls" gorm:"foreignKey:TlsId;references:Id"`

	Addrs   json.RawMessage `json:"addrs" form:"addrs"`
	OutJson json.RawMessage `json:"out_json" form:"out_json"`
	Options json.RawMessage `json:"-" form:"-"`

	MaxDevices        int    `json:"max_devices" form:"max_devices" gorm:"default:0"`
	OverLimitAction   string `json:"over_limit_action" form:"over_limit_action" gorm:"default:'invalidate'"`
	Invalidated       bool   `json:"invalidated" form:"invalidated" gorm:"default:false"`
	InvalidatedAt     int64  `json:"invalidated_at" form:"invalidated_at" gorm:"default:0"`
	InvalidatedReason string `json:"invalidated_reason" form:"invalidated_reason"`
}

func (i *Inbound) UnmarshalJSON(data []byte) error {
	var err error
	var raw map[string]interface{}
	if err = json.Unmarshal(data, &raw); err != nil {
		return err
	}

	// Extract fixed fields and store the rest in Options
	if val, exists := raw["id"].(float64); exists {
		i.Id = uint(val)
	}
	delete(raw, "id")
	i.Type, _ = raw["type"].(string)
	delete(raw, "type")
	i.Tag, _ = raw["tag"].(string)
	delete(raw, "tag")

	// TlsId
	if val, exists := raw["tls_id"].(float64); exists {
		i.TlsId = uint(val)
	}
	delete(raw, "tls_id")
	delete(raw, "tls")
	delete(raw, "users")

	// Addrs
	i.Addrs, _ = json.MarshalIndent(raw["addrs"], "", "  ")
	delete(raw, "addrs")

	// OutJson
	i.OutJson, _ = json.MarshalIndent(raw["out_json"], "", "  ")
	delete(raw, "out_json")

	// Device limits & invalidation state (panel metadata, excluded from sing-box Options)
	if val, exists := raw["max_devices"].(float64); exists && val > 0 {
		i.MaxDevices = int(val)
	} else {
		i.MaxDevices = 0
	}
	delete(raw, "max_devices")

	if val, exists := raw["over_limit_action"].(string); exists && val == "delete" {
		i.OverLimitAction = "delete"
	} else {
		i.OverLimitAction = "invalidate"
	}
	delete(raw, "over_limit_action")

	if val, exists := raw["invalidated"].(bool); exists {
		i.Invalidated = val
	}
	delete(raw, "invalidated")

	if val, exists := raw["invalidated_at"].(float64); exists && val > 0 {
		i.InvalidatedAt = int64(val)
	}
	delete(raw, "invalidated_at")

	if val, exists := raw["invalidated_reason"].(string); exists {
		i.InvalidatedReason = val
	}
	delete(raw, "invalidated_reason")
	delete(raw, "device_count")
	delete(raw, "online_device_count")
	delete(raw, "devices")

	// Remaining fields
	i.Options, err = json.MarshalIndent(raw, "", "  ")
	return err
}

// MarshalJSON customizes marshalling
func (i Inbound) MarshalJSON() ([]byte, error) {
	// Combine fixed fields and dynamic fields into one map
	combined := make(map[string]interface{})
	combined["type"] = i.Type
	combined["tag"] = i.Tag
	if i.Tls != nil {
		combined["tls"] = i.Tls.Server
	}

	if i.Options != nil {
		var restFields map[string]json.RawMessage
		if err := json.Unmarshal(i.Options, &restFields); err != nil {
			return nil, err
		}

		for k, v := range restFields {
			combined[k] = v
		}
	}

	return json.Marshal(combined)
}

func (i Inbound) MarshalFull() (*map[string]interface{}, error) {
	combined := make(map[string]interface{})
	combined["id"] = i.Id
	combined["type"] = i.Type
	combined["tag"] = i.Tag
	combined["tls_id"] = i.TlsId
	combined["addrs"] = i.Addrs
	combined["out_json"] = i.OutJson
	combined["max_devices"] = i.MaxDevices
	if i.OverLimitAction == "delete" {
		combined["over_limit_action"] = "delete"
	} else {
		combined["over_limit_action"] = "invalidate"
	}
	combined["invalidated"] = i.Invalidated
	combined["invalidated_at"] = i.InvalidatedAt
	combined["invalidated_reason"] = i.InvalidatedReason

	if i.Options != nil {
		var restFields map[string]interface{}
		if err := json.Unmarshal(i.Options, &restFields); err != nil {
			return nil, err
		}

		for k, v := range restFields {
			combined[k] = v
		}
	}
	return &combined, nil
}
