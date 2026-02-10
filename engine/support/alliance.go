package support

type AllianceRole string

const (
	AllianceRoleLeader    AllianceRole = "leader"
	AllianceRoleDeputy    AllianceRole = "deputy"
	AllianceRoleDiplomat  AllianceRole = "diplomat"
	AllianceRoleRecruiter AllianceRole = "recruiter"
	AllianceRoleMember    AllianceRole = "member"
)

type DiplomacyType string

const (
	DiplomacyNAP     DiplomacyType = "nap"
	DiplomacyAlly    DiplomacyType = "ally"
	DiplomacyWar     DiplomacyType = "war"
	DiplomacyNeutral DiplomacyType = "neutral"
)
