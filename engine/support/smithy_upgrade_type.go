package support

// SmithyUpgradeType distinguishes a Blacksmith (weapon/attack) upgrade from
// an Armoury (armor/defence) upgrade. The two are separate queues (see
// EVENTMODELING.md "CORRECTION: Blacksmith vs Armoury").
type SmithyUpgradeType string

const (
	WeaponUpgrade SmithyUpgradeType = "weapon"
	ArmorUpgrade  SmithyUpgradeType = "armor"
)
