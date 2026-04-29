package model

import "time"

// SmartBox 智能药盒设备
type SmartBox struct {
	ID           string     `json:"id" gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	FamilyID     string     `json:"family_id" gorm:"type:uuid;not null;index"`
	UserID       string     `json:"user_id" gorm:"type:uuid;not null;index"` // 绑定用户
	DeviceID     string     `json:"device_id" gorm:"uniqueIndex"`            // 设备唯一标识
	DeviceName   string     `json:"device_name"`                             // 设备名称
	Model        string     `json:"model"`                                   // 型号
	FirmwareVer  string     `json:"firmware_ver"`                            // 固件版本
	BatteryLevel int        `json:"battery_level"`                           // 电量百分比
	IsOnline     bool       `json:"is_online" gorm:"default:false"`          // 是否在线
	LastSyncAt   *time.Time `json:"last_sync_at"`                            // 最后同步时间
	Slots        int        `json:"slots" gorm:"default:7"`                  // 药格数量
	// 硬件传感器数据
	Temperature    float64 `json:"temperature" gorm:"default:25"`           // 温度（摄氏度）
	Humidity       float64 `json:"humidity" gorm:"default:50"`              // 湿度（百分比）
	IsLidOpen      bool    `json:"is_lid_open" gorm:"default:false"`        // 盖子是否打开
	LastLidOpenAt  *time.Time `json:"last_lid_open_at"`                     // 最后开盖时间
	// 定位功能
	Latitude       float64 `json:"latitude"`                                // 纬度
	Longitude      float64 `json:"longitude"`                               // 经度
	LocationName   string  `json:"location_name"`                           // 位置名称
	LastLocateAt   *time.Time `json:"last_locate_at"`                       // 最后定位时间
	// 安全功能
	ChildLockEnabled bool   `json:"child_lock_enabled" gorm:"default:false"` // 儿童锁
	ChildLockPin     string `json:"child_lock_pin"`                          // 儿童锁密码
	// LED/蜂鸣提醒
	LedEnabled     bool `json:"led_enabled" gorm:"default:true"`           // LED提醒开关
	BuzzerEnabled  bool `json:"buzzer_enabled" gorm:"default:true"`        // 蜂鸣提醒开关
	// 时间戳
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Family Family `json:"-" gorm:"foreignKey:FamilyID"`
	User   User   `json:"user" gorm:"foreignKey:UserID"`
}

// BoxSlot 药盒格子配置
type BoxSlot struct {
	ID             string    `json:"id" gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	BoxID          string    `json:"box_id" gorm:"type:uuid;not null;index"`
	SlotIndex      int       `json:"slot_index" gorm:"not null"`              // 格子编号 1-7
	MedicineID     *string   `json:"medicine_id" gorm:"type:uuid"`            // 关联药品（可为空）
	ScheduleID     *string   `json:"schedule_id" gorm:"type:uuid"`            // 关联计划（可为空）
	AssignedUserID *string   `json:"assigned_user_id" gorm:"type:uuid"`       // 分配给的用户（多用户支持）
	Quantity       int       `json:"quantity"`                                // 当前数量
	Capacity       int       `json:"capacity" gorm:"default:14"`              // 最大容量
	DosePerTime    int       `json:"dose_per_time" gorm:"default:1"`          // 单次出药量
	AlertThreshold int       `json:"alert_threshold" gorm:"default:3"`        // 预警阈值（低于此数量预警）
	// 重量传感器
	Weight         float64   `json:"weight"`                                  // 当前重量（克）
	UnitWeight     float64   `json:"unit_weight"`                             // 单颗药品重量（克）
	// 自动化调度
	ScheduleEnabled bool      `json:"schedule_enabled" gorm:"default:false"`  // 是否启用自动调度
	StartDate       *time.Time `json:"start_date"`                            // 调度开始日期
	EndDate         *time.Time `json:"end_date"`                              // 调度结束日期
	ReminderTimes   string    `json:"reminder_times" gorm:"type:text"`        // 提醒时间列表 JSON ["08:00","12:00","18:00"]
	DispenseTimes   string    `json:"dispense_times" gorm:"type:text"`        // 出药时间列表 JSON ["08:00","12:00","18:00"]
	ReminderType    string    `json:"reminder_type" gorm:"default:'BOTH'"`    // 提醒类型: LED/BUZZER/BOTH
	AutoDispense    bool      `json:"auto_dispense" gorm:"default:false"`     // 是否自动出药
	// 时间戳
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`

	Box          SmartBox  `json:"-" gorm:"foreignKey:BoxID"`
	Medicine     *Medicine `json:"medicine" gorm:"foreignKey:MedicineID"`
	AssignedUser *User     `json:"assigned_user" gorm:"foreignKey:AssignedUserID"`
}

// BoxEvent 药盒事件记录
type BoxEvent struct {
	ID         string    `json:"id" gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	BoxID      string    `json:"box_id" gorm:"type:uuid;not null;index"`
	SlotIndex  int       `json:"slot_index"`                              // 格子编号
	EventType  string    `json:"event_type" gorm:"not null"`              // 事件类型
	MedicineID *string   `json:"medicine_id" gorm:"type:uuid"`            // 关联药品（可为空）
	Quantity   int       `json:"quantity"`                                // 取药/补药数量
	Timestamp  time.Time `json:"timestamp" gorm:"not null;index"`
	AutoLinked bool      `json:"auto_linked"`                             // 是否自动关联打卡
	LogID      *string   `json:"log_id" gorm:"type:uuid"`                 // 关联的服药记录（可为空）
	// 扩展字段
	UserID     *string   `json:"user_id" gorm:"type:uuid"`                // 操作用户（可为空）
	Details    string    `json:"details" gorm:"type:text"`                // 详细信息JSON
	CreatedAt  time.Time `json:"created_at"`

	Box      SmartBox  `json:"-" gorm:"foreignKey:BoxID"`
	Medicine *Medicine `json:"medicine" gorm:"foreignKey:MedicineID"`
	User     *User     `json:"user" gorm:"foreignKey:UserID"`
}

// BoxEventTypes 事件类型
var BoxEventTypes = []string{
	"OPEN",           // 开盖
	"CLOSE",          // 关盖
	"TAKE",           // 取药
	"REFILL",         // 补药
	"ALERT",          // 提醒触发
	"SYNC",           // 同步
	"LOW_STOCK",      // 库存不足
	"EMPTY",          // 药格空
	"LED_REMIND",     // LED提醒
	"BUZZER_REMIND",  // 蜂鸣提醒
	"DUPLICATE_TAKE", // 重复取药警告
	"EXPIRE_WARN",    // 过期预警
	"TEMP_WARN",      // 温度异常
	"HUMIDITY_WARN",  // 湿度异常
	"CHILD_LOCK",     // 儿童锁操作
	"LOCATION",       // 定位更新
	"FAMILY_NOTIFY",  // 家庭通知
}

// BoxAlert 药盒预警记录
type BoxAlert struct {
	ID          string    `json:"id" gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	BoxID       string    `json:"box_id" gorm:"type:uuid;not null;index"`
	SlotIndex   int       `json:"slot_index"`
	AlertType   string    `json:"alert_type" gorm:"not null"`             // 预警类型
	Level       string    `json:"level" gorm:"default:'INFO'"`            // INFO/WARNING/CRITICAL
	Title       string    `json:"title"`
	Message     string    `json:"message"`
	IsRead      bool      `json:"is_read" gorm:"default:false"`
	IsResolved  bool      `json:"is_resolved" gorm:"default:false"`
	ResolvedAt  *time.Time `json:"resolved_at"`
	NotifyUsers string    `json:"notify_users" gorm:"type:text"`          // 通知的用户ID列表JSON
	CreatedAt   time.Time `json:"created_at"`
	
	Box SmartBox `json:"-" gorm:"foreignKey:BoxID"`
}

// AlertTypes 预警类型
var AlertTypes = []string{
	"LOW_STOCK",       // 库存不足
	"EMPTY",           // 药格空
	"EXPIRE_SOON",     // 即将过期
	"EXPIRED",         // 已过期
	"MISSED_DOSE",     // 漏服
	"CONSECUTIVE_MISS",// 连续漏服
	"DUPLICATE_TAKE",  // 重复取药
	"TEMP_HIGH",       // 温度过高
	"TEMP_LOW",        // 温度过低
	"HUMIDITY_HIGH",   // 湿度过高
	"BATTERY_LOW",     // 电量低
	"OFFLINE",         // 设备离线
	"LID_OPEN_LONG",   // 盖子长时间打开
}

// ComplianceReport 依从性报告
type ComplianceReport struct {
	ID           string    `json:"id" gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	FamilyID     string    `json:"family_id" gorm:"type:uuid;not null;index"`
	UserID       string    `json:"user_id" gorm:"type:uuid;not null;index"`
	ReportDate   time.Time `json:"report_date" gorm:"not null;index"`     // 报告日期
	PeriodDays   int       `json:"period_days" gorm:"default:7"`          // 统计周期
	TotalDoses   int       `json:"total_doses"`                           // 总剂量次数
	TakenDoses   int       `json:"taken_doses"`                           // 已服用次数
	MissedDoses  int       `json:"missed_doses"`                          // 漏服次数
	SkippedDoses int       `json:"skipped_doses"`                         // 跳过次数
	Compliance   float64   `json:"compliance"`                            // 依从率 0-100
	Streak       int       `json:"streak"`                                // 连续服药天数
	BestStreak   int       `json:"best_streak"`                           // 最佳连续天数
	AvgDelay     int       `json:"avg_delay"`                             // 平均延迟分钟
	RiskLevel    string    `json:"risk_level"`                            // LOW/MEDIUM/HIGH
	Suggestions  string    `json:"suggestions" gorm:"type:text"`          // AI 建议 JSON
	CreatedAt    time.Time `json:"created_at"`

	Family Family `json:"-" gorm:"foreignKey:FamilyID"`
	User   User   `json:"user" gorm:"foreignKey:UserID"`
}

// RiskLevels 风险等级
var RiskLevels = []string{
	"LOW",    // 依从率 >= 80%
	"MEDIUM", // 依从率 60-80%
	"HIGH",   // 依从率 < 60%
}
