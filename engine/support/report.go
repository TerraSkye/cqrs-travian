package support

type ReportType string

const (
	ReportTypeBattle    ReportType = "battle"
	ReportTypeReinforce ReportType = "reinforce"
	ReportTypeScout     ReportType = "scout"
	ReportTypeTrade     ReportType = "trade"
	ReportTypeOther     ReportType = "other"
)
