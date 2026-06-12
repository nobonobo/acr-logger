package definition

// StaticInfo は Assetto Corsa の acpmf_static 共有メモリ構造体を表します。
// セッション開始時のみ更新される（*コメントの項目のみ）
// フィールド順序・型は AssettoCorsaRallyTelemetryReader の StaticInfo.cs
// (StructLayout Pack=4, CharSet=Unicode) に完全準拠しています。
type StaticInfo struct {
	SMVersion                [15]uint16 // wchar_t[15]
	ACVersion                [15]uint16 // wchar_t[15]
	NumberOfSessions         int32
	NumCars                  int32
	CarModel                 [33]uint16 // *カーモデル名
	Track                    [33]uint16 // wchar_t[33]
	PlayerName               [33]uint16 // wchar_t[33]
	PlayerSurname            [33]uint16 // wchar_t[33]
	PlayerNick               [33]uint16 // wchar_t[33]
	SectorCount              int32
	MaxTorque                float32
	MaxPower                 float32
	MaxRpm                   int32
	MaxFuel                  float32
	SuspensionMaxTravel      [4]float32
	TyreRadius               [4]float32
	MaxTurboBoost            float32
	Deprecated_1             float32
	Deprecated_2             float32
	PenaltiesEnabled         int32
	AidFuelRate              float32
	AidTireRate              float32
	AidMechanicalDamage      float32
	AidAllowTyreBlankets     int32
	AidStability             float32
	AidAutoClutch            int32
	AidAutoBlip              int32
	HasDRS                   int32
	HasERS                   int32
	HasKERS                  int32
	KersMaxJ                 float32
	EngineBrakeSettingsCount int32
	ErsPowerControllerCount  int32
	TrackSplineLength        float32    // *トラックの標準長 m
	TrackConfiguration       [33]uint16 // wchar_t[33]
	ErsMaxJ                  float32
	IsTimedRace              int32
	HasExtraLap              int32
	CarSkin                  [33]uint16 // wchar_t[33]
	ReversedGridPositions    int32
	PitWindowStart           int32
	PitWindowEnd             int32
	IsOnline                 int32
	DryTyresName             [33]uint16 // wchar_t[33]
	WetTyresName             [33]uint16 // wchar_t[33]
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
