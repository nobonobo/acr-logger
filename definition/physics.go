package definition

// Physics は Assetto Corsa の acpmf_physics 共有メモリ構造体を表します。
// 1KHzサイクルで更新される（*コメントの項目のみ）
// フィールド順序・型は acc-telemetry-rs の PageFilePhysics (shared_memory.rs)
// に完全準拠しています。Do NOT reorder fields.
type Physics struct {
	PacketId            int32          `json:"packet_id"`             // *パケットID
	Gas                 float32        `json:"gas"`                   // *0.0–1.0 アクセル
	Brake               float32        `json:"brake"`                 // *0.0–1.0 ブレーキ
	Fuel                float32        `json:"fuel"`                  // *燃料残量 kg
	Gear                int32          `json:"gear"`                  // *ギア (-1=R, 0=N, 1–7)
	Rpms                int32          `json:"rpms"`                  // *エンジン回転数
	SteerAngle          float32        `json:"steer_angle"`           // *ステアリング角度
	SpeedKmh            float32        `json:"speed_kmh"`             // *速度 km/h
	Velocity            [3]float32     `json:"velocity"`              // *ワールド座標速度 (X,Y,Z) m/s
	AccG                [3]float32     `json:"acc_g"`                 // *G力 (X,Y,Z)
	WheelSlip           [4]float32     `json:"wheel_slip"`            // *タイヤスリップ [FL,FR,RL,RR]
	WheelLoad           [4]float32     `json:"wheel_load"`            // *タイヤ荷重 [FL,FR,RL,RR]
	WheelsPressure      [4]float32     `json:"wheels_pressure"`       // *タイヤ空気圧 [FL,FR,RL,RR] psi
	WheelAngularSpeed   [4]float32     `json:"wheel_angular_speed"`   // *タイヤ角速度 [FL,FR,RL,RR] rad/s
	TyreWear            [4]float32     `json:"tyre_wear"`             // タイヤ摩耗 [FL,FR,RL,RR]
	TyreDirtyLevel      [4]float32     `json:"-"`                     // タイヤ汚れ [FL,FR,RL,RR]
	TyreCoreTemperature [4]float32     `json:"tyre_core_temperature"` // *タイヤコア温度 [FL,FR,RL,RR] K
	CamberRad           [4]float32     `json:"-"`                     // キャンバー角 [FL,FR,RL,RR] rad
	SuspensionTravel    [4]float32     `json:"suspension_travel"`     // *サスペンションストローク [FL,FR,RL,RR] m
	Drs                 float32        `json:"-"`                     // DRS (0=closed, 1=open)
	TC                  float32        `json:"-"`                     // TCトリガー値
	Heading             float32        `json:"heading"`               // *ヘディング角 (rad)
	Pitch               float32        `json:"pitch"`                 // *ピッチ角 (rad)
	Roll                float32        `json:"roll"`                  // *ロール角 (rad)
	CgHeight            float32        `json:"-"`                     // 重心高さ m
	CarDamage           [5]float32     `json:"-"`                     // ボディダメージ [前,後,左,右,センター]
	NumberOfTyresOut    int32          `json:"-"`                     // コース外タイヤ本数
	PitLimiterOn        int32          `json:"-"`                     // ピットリミッター (0/1)
	Abs                 float32        `json:"-"`                     // ABSトリガー値
	KersCharge          float32        `json:"-"`                     // KERSチャージ量
	KersInput           float32        `json:"-"`                     // KERS入力量
	AutoShifterOn       int32          `json:"-"`                     // オートシフター (0/1)
	RideHeight          [2]float32     `json:"-"`                     // 車高 [前,後] m
	TurboBoost          float32        `json:"-"`                     // ターボブースト
	Ballast             float32        `json:"-"`                     // バラスト kg
	AirDensity          float32        `json:"-"`                     // 空気密度
	AirTemp             float32        `json:"-"`                     // 気温 K
	RoadTemp            float32        `json:"-"`                     // 路面温度 K
	LocalAngularVel     [3]float32     `json:"-"`                     // ローカル角速度 (X,Y,Z) rad/s
	FinalFF             float32        `json:"-"`                     // *最終FFB出力
	PerformanceMeter    float32        `json:"-"`                     // パフォーマンスメーター
	EngineBrake         int32          `json:"-"`                     // エンジンブレーキ設定
	ErsRecoveryLevel    int32          `json:"-"`                     // ERS回生レベル
	ErsPowerLevel       int32          `json:"-"`                     // ERS出力レベル
	ErsHeatCharging     int32          `json:"-"`                     // ERS熱充電
	ErsIsCharging       int32          `json:"-"`                     // ERS充電中 (0/1)
	KersCurrentKJ       float32        `json:"-"`                     // KERS現在蓄電量 KJ
	DrsAvailable        int32          `json:"-"`                     // DRS使用可能 (0/1)
	DrsEnabled          int32          `json:"-"`                     // DRS有効 (0/1)
	BrakeTemp           [4]float32     `json:"-"`                     // *ブレーキ温度 [FL,FR,RL,RR] K
	Clutch              float32        `json:"-"`                     // *0.0–1.0 クラッチ
	TyreTempI           [4]float32     `json:"-"`                     // タイヤ温度 内側 [FL,FR,RL,RR] K
	TyreTempM           [4]float32     `json:"-"`                     // タイヤ温度 中央 [FL,FR,RL,RR] K
	TyreTempO           [4]float32     `json:"-"`                     // タイヤ温度 外側 [FL,FR,RL,RR] K
	IsAIControlled      int32          `json:"-"`                     // AI制御中 (0/1)
	TyreContactPoint    [4]Coordinates `json:"tyre_contact_point"`    // *タイヤ接触点 [FL,FR,RL,RR]
	TyreContactNormal   [4]Coordinates `json:"tyre_contact_normal"`   // *タイヤ接触法線 [FL,FR,RL,RR]
	TyreContactHeading  [4]Coordinates `json:"tyre_contact_heading"`  // *タイヤ接触向き [FL,FR,RL,RR]
	BrakeBias           float32        `json:"brake_bias"`            // *ブレーキバランス前後比
	LocalVelocity       [3]float32     `json:"local_velocity"`        // *ローカル座標速度 (X,Y,Z) m/s
	P2PActivations      int32          `json:"-"`                     // P2P有効化数
	P2PStatus           int32          `json:"-"`                     // P2P状態
	CurrentMaxRpm       int32          `json:"current_max_rpm"`       // *現在の最大回転数
	Mz                  [4]float32     `json:"mz"`                    // *タイヤ Mz モーメント [FL,FR,RL,RR]
	Fx                  [4]float32     `json:"fx"`                    // *タイヤ Fx 力 [FL,FR,RL,RR]
	Fy                  [4]float32     `json:"fy"`                    // *タイヤ Fy 力 [FL,FR,RL,RR]
	SlipRatio           [4]float32     `json:"slip_ratio"`            // *スリップ比 [FL,FR,RL,RR]
	SlipAngle           [4]float32     `json:"slip_angle"`            // *スリップ角 [FL,FR,RL,RR]
	TcinAction          int32          `json:"-"`                     // TC動作中 (0/1)
	AbsinAction         int32          `json:"-"`                     // ABS動作中 (0/1)
	SuspensionDamage    [4]float32     `json:"-"`                     // サスペンションダメージ [FL,FR,RL,RR]
	TyreTemp            [4]float32     `json:"tyre_temp"`             // *タイヤ温度 第4ブロック [FL,FR,RL,RR] K
}
