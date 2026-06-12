package definition

// Physics は Assetto Corsa の acpmf_physics 共有メモリ構造体を表します。
// 1KHzサイクルで更新される（*コメントの項目のみ）
// フィールド順序・型は acc-telemetry-rs の PageFilePhysics (shared_memory.rs)
// に完全準拠しています。Do NOT reorder fields.
type Physics struct {
	PacketId            int32
	Gas                 float32        // *0.0–1.0 アクセル
	Brake               float32        // *0.0–1.0 ブレーキ
	Fuel                float32        // *燃料残量 kg
	Gear                int32          // *ギア (-1=R, 0=N, 1–7)
	Rpms                int32          // *エンジン回転数
	SteerAngle          float32        // *ステアリング角度
	SpeedKmh            float32        // *速度 km/h
	Velocity            [3]float32     // *ワールド座標速度 (X,Y,Z) m/s
	AccG                [3]float32     // *G力 (X,Y,Z)
	WheelSlip           [4]float32     // *タイヤスリップ [FL,FR,RL,RR]
	WheelLoad           [4]float32     // *タイヤ荷重 [FL,FR,RL,RR]
	WheelsPressure      [4]float32     // *タイヤ空気圧 [FL,FR,RL,RR] psi
	WheelAngularSpeed   [4]float32     // *タイヤ角速度 [FL,FR,RL,RR] rad/s
	TyreWear            [4]float32     // タイヤ摩耗 [FL,FR,RL,RR]
	TyreDirtyLevel      [4]float32     // タイヤ汚れ [FL,FR,RL,RR]
	TyreCoreTemperature [4]float32     // *タイヤコア温度 [FL,FR,RL,RR] K
	CamberRad           [4]float32     // キャンバー角 [FL,FR,RL,RR] rad
	SuspensionTravel    [4]float32     // *サスペンションストローク [FL,FR,RL,RR] m
	Drs                 float32        // DRS (0=closed, 1=open)
	TC                  float32        // TCトリガー値
	Heading             float32        // *ヘディング角 (rad)
	Pitch               float32        // *ピッチ角 (rad)
	Roll                float32        // *ロール角 (rad)
	CgHeight            float32        // 重心高さ m
	CarDamage           [5]float32     // ボディダメージ [前,後,左,右,センター]
	NumberOfTyresOut    int32          // コース外タイヤ本数
	PitLimiterOn        int32          // ピットリミッター (0/1)
	Abs                 float32        // ABSトリガー値
	KersCharge          float32        // KERSチャージ量
	KersInput           float32        // KERS入力量
	AutoShifterOn       int32          // オートシフター (0/1)
	RideHeight          [2]float32     // 車高 [前,後] m
	TurboBoost          float32        // ターボブースト
	Ballast             float32        // バラスト kg
	AirDensity          float32        // 空気密度
	AirTemp             float32        // 気温 K
	RoadTemp            float32        // 路面温度 K
	LocalAngularVel     [3]float32     // ローカル角速度 (X,Y,Z) rad/s
	FinalFF             float32        // *最終FFB出力
	PerformanceMeter    float32        // パフォーマンスメーター
	EngineBrake         int32          // エンジンブレーキ設定
	ErsRecoveryLevel    int32          // ERS回生レベル
	ErsPowerLevel       int32          // ERS出力レベル
	ErsHeatCharging     int32          // ERS熱充電
	ErsIsCharging       int32          // ERS充電中 (0/1)
	KersCurrentKJ       float32        // KERS現在蓄電量 KJ
	DrsAvailable        int32          // DRS使用可能 (0/1)
	DrsEnabled          int32          // DRS有効 (0/1)
	BrakeTemp           [4]float32     // *ブレーキ温度 [FL,FR,RL,RR] K
	Clutch              float32        // *0.0–1.0 クラッチ
	TyreTempI           [4]float32     // タイヤ温度 内側 [FL,FR,RL,RR] K
	TyreTempM           [4]float32     // タイヤ温度 中央 [FL,FR,RL,RR] K
	TyreTempO           [4]float32     // タイヤ温度 外側 [FL,FR,RL,RR] K
	IsAIControlled      int32          // AI制御中 (0/1)
	TyreContactPoint    [4]Coordinates // *タイヤ接触点 [FL,FR,RL,RR]
	TyreContactNormal   [4]Coordinates // *タイヤ接触法線 [FL,FR,RL,RR]
	TyreContactHeading  [4]Coordinates // *タイヤ接触向き [FL,FR,RL,RR]
	BrakeBias           float32        // *ブレーキバランス前後比
	LocalVelocity       [3]float32     // *ローカル座標速度 (X,Y,Z) m/s
	P2PActivations      int32          // P2P有効化数
	P2PStatus           int32          // P2P状態
	CurrentMaxRpm       int32          // *現在の最大回転数
	Mz                  [4]float32     // *タイヤ Mz モーメント [FL,FR,RL,RR]
	Fx                  [4]float32     // *タイヤ Fx 力 [FL,FR,RL,RR]
	Fy                  [4]float32     // *タイヤ Fy 力 [FL,FR,RL,RR]
	SlipRatio           [4]float32     // *スリップ比 [FL,FR,RL,RR]
	SlipAngle           [4]float32     // *スリップ角 [FL,FR,RL,RR]
	TcinAction          int32          // TC動作中 (0/1)
	AbsinAction         int32          // ABS動作中 (0/1)
	SuspensionDamage    [4]float32     // サスペンションダメージ [FL,FR,RL,RR]
	TyreTemp            [4]float32     // *タイヤ温度 第4ブロック [FL,FR,RL,RR] K
}
