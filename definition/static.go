package definition

// StaticInfo は Assetto Corsa の acpmf_static 共有メモリ構造体を表します。
// セッション開始時のみ更新される（*コメントの項目のみ）
// フィールド順序・型は AssettoCorsaRallyTelemetryReader の StaticInfo.cs
// (StructLayout Pack=4, CharSet=Unicode) に完全準拠しています。
type StaticInfo struct {
	SMVersion                [15]uint16 `json:"-"`                   // SMバージョン
	ACVersion                [15]uint16 `json:"-"`                   // ACバージョン
	NumberOfSessions         int32      `json:"-"`                   // セッション数
	NumCars                  int32      `json:"-"`                   // 車両数
	CarModel                 [33]uint16 `json:"car_model"`           // *カーモデル名
	Track                    [33]uint16 `json:"-"`                   // トラック
	PlayerName               [33]uint16 `json:"-"`                   // プレイヤー名
	PlayerSurname            [33]uint16 `json:"-"`                   // プレイヤー姓
	PlayerNick               [33]uint16 `json:"-"`                   // プレイヤーニックネーム
	SectorCount              int32      `json:"-"`                   // セクター数
	MaxTorque                float32    `json:"-"`                   // 最大トルク
	MaxPower                 float32    `json:"-"`                   // 最大パワー
	MaxRpm                   int32      `json:"-"`                   // 最大回転数
	MaxFuel                  float32    `json:"-"`                   // 最大燃料
	SuspensionMaxTravel      [4]float32 `json:"-"`                   // サスペンション最大トラベル
	TyreRadius               [4]float32 `json:"-"`                   // タイヤ半径
	MaxTurboBoost            float32    `json:"-"`                   // 最大ターボブースト
	Deprecated_1             float32    `json:"-"`                   // 廃止
	Deprecated_2             float32    `json:"-"`                   // 廃止
	PenaltiesEnabled         int32      `json:"-"`                   // ペナルティ有効
	AidFuelRate              float32    `json:"-"`                   // 燃料アシスト
	AidTireRate              float32    `json:"-"`                   // タイヤアシスト
	AidMechanicalDamage      float32    `json:"-"`                   // メカニカルダメージアシスト
	AidAllowTyreBlankets     int32      `json:"-"`                   // タイヤブランケット許可
	AidStability             float32    `json:"-"`                   // スタビリティアシスト
	AidAutoClutch            int32      `json:"-"`                   // オートクラッチアシスト
	AidAutoBlip              int32      `json:"-"`                   // オートブリップアシスト
	HasDRS                   int32      `json:"-"`                   // DRS有効
	HasERS                   int32      `json:"-"`                   // ERS有効
	HasKERS                  int32      `json:"-"`                   // KERS有効
	KersMaxJ                 float32    `json:"-"`                   // KERS最大エネルギー
	EngineBrakeSettingsCount int32      `json:"-"`                   // エンジンブレーキ設定数
	ErsPowerControllerCount  int32      `json:"-"`                   // ERSパワーコントロール数
	TrackSplineLength        float32    `json:"track_spline_length"` // *トラックの標準長 m
	TrackConfiguration       [33]uint16 `json:"-"`                   // トラックコンフィギュレーション
	ErsMaxJ                  float32    `json:"-"`                   // ERS最大エネルギー
	IsTimedRace              int32      `json:"-"`                   // タイムレース
	HasExtraLap              int32      `json:"-"`                   // エキストララップ
	CarSkin                  [33]uint16 `json:"-"`                   // 車両スキン
	ReversedGridPositions    int32      `json:"-"`                   // リバースグリッドポジション
	PitWindowStart           int32      `json:"-"`                   // ピットウィンドウ開始
	PitWindowEnd             int32      `json:"-"`                   // ピットウィンドウ終了
	IsOnline                 int32      `json:"-"`                   // オンライン
	DryTyresName             [33]uint16 `json:"-"`                   // ドライタイヤ名
	WetTyresName             [33]uint16 `json:"-"`                   // ウェットタイヤ名
}

func (s *StaticInfo) SMVersionString() string {
	return DecodeString(s.SMVersion[:])
}

func (s *StaticInfo) ACVersionString() string {
	return DecodeString(s.ACVersion[:])
}

func (s *StaticInfo) CarModelString() string {
	return DecodeString(s.CarModel[:])
}

func (s *StaticInfo) TrackString() string {
	return DecodeString(s.Track[:])
}

func (s *StaticInfo) PlayerNameString() string {
	return DecodeString(s.PlayerName[:])
}

func (s *StaticInfo) PlayerSurnameString() string {
	return DecodeString(s.PlayerSurname[:])
}

func (s *StaticInfo) PlayerNickString() string {
	return DecodeString(s.PlayerNick[:])
}

func (s *StaticInfo) TrackConfigurationString() string {
	return DecodeString(s.TrackConfiguration[:])
}

func (s *StaticInfo) CarSkinString() string {
	return DecodeString(s.CarSkin[:])
}

func (s *StaticInfo) DryTyresNameString() string {
	return DecodeString(s.DryTyresName[:])
}

func (s *StaticInfo) WetTyresNameString() string {
	return DecodeString(s.WetTyresName[:])
}
