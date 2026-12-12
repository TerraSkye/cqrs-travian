package support

// AlliancePermissions is the legacy ali_permission bitmask: opt1..opt8 of
// Database::createAlliPermissions, one bit per option, as the
// Templates/Alliance/changepos.tpl checkboxes e1..e7 set them.
type AlliancePermissions uint8

const (
	PermAssignPositions AlliancePermissions = 1 << iota // opt1: assign to position (changepos.tpl:53-55)
	PermKick                                            // opt2: kick player (changepos.tpl:59-60)
	PermEditDescription                                 // opt3: change alliance description and name (changepos.tpl:65-66, Alliance.php:391)
	PermInvite                                          // opt4: invite a player into the alliance (changepos.tpl:80-81)
	PermManageForum                                     // opt5: manage forums (changepos.tpl:86-87)
	PermDiplomacy                                       // opt6: alliance diplomacy (changepos.tpl:70-71)
	PermCircular                                        // opt7: IGMs to every alliance member (changepos.tpl:75-76)
	PermReserved                                        // opt8: granted to the founder, never shown (Alliance.php:367)
)

// AllPermissions is what the founder gets (Alliance.php:367: '1' × 8).
const AllPermissions AlliancePermissions = 0xFF

// Has reports whether every bit of want is set.
func (p AlliancePermissions) Has(want AlliancePermissions) bool { return p&want == want }

// Option returns the legacy optN flag (1-based), for the forms.
func (p AlliancePermissions) Option(n int) bool {
	if n < 1 || n > 8 {
		return false
	}
	return p&(1<<(n-1)) != 0
}

// AlliancePermissionLabels are the changepos.tpl rows, in the order the
// template lists them, keyed by the legacy option number.
var AlliancePermissionLabels = []struct {
	Option int
	Bit    AlliancePermissions
	Label  string
}{
	{1, PermAssignPositions, "Assign to position"},
	{2, PermKick, "Kick player"},
	{3, PermEditDescription, "Change alliance description"},
	{6, PermDiplomacy, "Alliance diplomacy"},
	{7, PermCircular, "IGMs to every alliance member"},
	{4, PermInvite, "Invite a player into the alliance"},
	{5, PermManageForum, "Manage forums"},
}

const (
	// FounderTitle is the founder's position (Alliance.php:367).
	FounderTitle = "Alliance founder"
	// LeaderTitle is the position of a founder's elected replacement
	// (Alliance.php:551).
	LeaderTitle = "Alliance Leader"
	// MaxAllianceTagLength and MaxAllianceNameLength are the maxlength of
	// the found-alliance form (Templates/Build/18_create.tpl:11,18) and the
	// change-name form (Templates/Alliance/changename.tpl:19,25).
	MaxAllianceTagLength  = 15
	MaxAllianceNameLength = 50
	// MaxAllianceTitleLength is the position field's maxlength
	// (changepos.tpl:40).
	MaxAllianceTitleLength = 50
	// EmbassyLevelToFound is the Embassy level founding needs
	// (Alliance.php:352, Templates/Build/18.tpl:8).
	EmbassyLevelToFound = 3
	// EmbassyLevelToJoin is the Embassy level the join table needs
	// (Templates/Build/18.tpl:35).
	EmbassyLevelToJoin = 1
	// DiplomacyLimit is how many confederations or non-aggression pacts
	// an alliance can have offered, and how many it can have received, of
	// one kind (Database::diplomacyCheckLimits, Database.php:3455-3463).
	DiplomacyLimit = 3
)

// AllianceCapacity is how many members the leader's Embassy allows: the
// 'attri' of bid18 in GameEngine/Data/buidata.php:30 (0, 0, 9, 12, … 60),
// which Database::getAllianceCapacity (Database.php:4920-4934) states as
// 3 × level; levels 1 and 2 allow none.
func AllianceCapacity(embassyLevel int) int {
	if embassyLevel < EmbassyLevelToFound {
		return 0
	}
	return 3 * min(embassyLevel, 20)
}

// MinEmbassyLevelForLeader is the Embassy level a founder's replacement
// needs for an alliance of members (Database::getMinEmbassyLevel,
// Database.php:4897-4909: ceil(20/60 × members), capped at 60 members),
// floored at 3 by Templates/Alliance/quitalli.tpl:43-46.
func MinEmbassyLevelForLeader(members int) int {
	members = max(0, min(members, 60))
	level := (members*20 + 59) / 60
	return max(level, EmbassyLevelToFound)
}

// DiplomacyStatus is where a diplomacy row stands: offered and waiting
// for the other alliance (legacy accepted = 0), accepted (accepted = 1),
// or gone (declined, cancelled before acceptance, or ended afterwards;
// the legacy deleted the row).
type DiplomacyStatus string

const (
	DiplomacyOffered   DiplomacyStatus = "offered"
	DiplomacyAccepted  DiplomacyStatus = "accepted"
	DiplomacyDeclined  DiplomacyStatus = "declined"
	DiplomacyCancelled DiplomacyStatus = "cancelled"
	DiplomacyEnded     DiplomacyStatus = "ended"
)

// DiplomacyTypeOf maps the legacy dipl radio value (chgdiplo.tpl:47-55:
// 1 confederation, 2 non-aggression pact, 3 war) to a DiplomacyType.
func DiplomacyTypeOf(legacy int) (DiplomacyType, bool) {
	switch legacy {
	case 1:
		return DiplomacyAlly, true
	case 2:
		return DiplomacyNAP, true
	case 3:
		return DiplomacyWar, true
	}
	return "", false
}

// LegacyDiplomacyValue is the inverse of DiplomacyTypeOf.
func LegacyDiplomacyValue(t DiplomacyType) int {
	switch t {
	case DiplomacyAlly:
		return 1
	case DiplomacyNAP:
		return 2
	case DiplomacyWar:
		return 3
	}
	return 0
}

// DiplomacyLabel is the short label the diplomacy tables show
// (chgdiplo.tpl:97: "Conf", "Nap", "War").
func DiplomacyLabel(t DiplomacyType) string {
	switch t {
	case DiplomacyAlly:
		return "Conf"
	case DiplomacyNAP:
		return "Nap"
	case DiplomacyWar:
		return "War"
	}
	return "-"
}
