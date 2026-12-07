package model

type DeviceRecord struct {
	Id           uint   `json:"id" gorm:"primaryKey;autoIncrement"`
	InboundId    uint   `json:"inbound_id" gorm:"uniqueIndex:idx_inbound_device;index;not null"`
	InboundTag   string `json:"inbound_tag" gorm:"index;not null"`
	ClientId     uint   `json:"client_id" gorm:"index"`
	ClientName   string `json:"client_name" gorm:"index;not null"`
	DeviceKey    string `json:"device_key" gorm:"uniqueIndex:idx_inbound_device;not null"`
	Source       string `json:"source" gorm:"not null"` // "sub", "conn", "concurrent"
	Sid          string `json:"sid"`
	Hwid         string `json:"hwid"`
	UaFamily     string `json:"ua_family"`
	RawUa        string `json:"raw_ua"`
	Ip           string `json:"ip"`
	RawIp        string `json:"raw_ip"`
	ConnBound    bool   `json:"conn_bound" gorm:"default:false"`
	FirstSeenAt  int64  `json:"first_seen_at"`
	LastActiveAt int64  `json:"last_active_at"`
}

func (DeviceRecord) TableName() string {
	return "device_records"
}

type DeviceLimitLog struct {
	Id          uint64 `json:"id" gorm:"primaryKey;autoIncrement"`
	InboundId   uint   `json:"inbound_id" gorm:"index"`
	InboundTag  string `json:"inbound_tag" gorm:"index"`
	InboundType string `json:"inbound_type"`
	Action      string `json:"action"` // "invalidate", "delete", "restore"
	DeviceCount int    `json:"device_count"`
	MaxDevices  int    `json:"max_devices"`
	Reason      string `json:"reason"`
	Details     string `json:"details"` // JSON snapshot of device records / clients
	CreatedAt   int64  `json:"created_at" gorm:"index"`
}

func (DeviceLimitLog) TableName() string {
	return "device_limit_logs"
}
