package domain

type ActionType string

const (
	ActionUse           ActionType = "use"
	ActionEquip         ActionType = "equip"
	ActionUnequip       ActionType = "unequip"
	ActionPlace         ActionType = "place"
	ActionMove          ActionType = "move"
	ActionBuy           ActionType = "buy"
	ActionSell          ActionType = "sell"
	ActionActivate      ActionType = "activate"
	ActionDeactivate    ActionType = "deactivate"
	ActionComplete      ActionType = "complete"
	ActionRepair        ActionType = "repair"
	ActionRepairAll     ActionType = "repairAll"
	ActionUpgrade       ActionType = "upgrade"
	ActionBuyAndUpgrade ActionType = "buyAndUpgrade"
	ActionThrowAway     ActionType = "throwAway"
	ActionSkip          ActionType = "skip"
	ActionWait          ActionType = "wait"
	ActionLevelUp       ActionType = "levelUp"
	ActionSkillUp       ActionType = "skillUp"
	ActionCustomize     ActionType = "customize"
)

type ActionProperty string

const (
	ActionPropertyStrength     ActionProperty = "strength"
	ActionPropertyPhysique     ActionProperty = "physique"
	ActionPropertyAgility      ActionProperty = "agility"
	ActionPropertyEndurance    ActionProperty = "endurance"
	ActionPropertyIntelligence ActionProperty = "intelligence"
	ActionPropertyInitiative   ActionProperty = "initiative"
	ActionPropertyLuck         ActionProperty = "luck"
	ActionPropertyHealth       ActionProperty = "health"
	ActionPropertyStamina      ActionProperty = "stamina"
	ActionPropertyMana         ActionProperty = "mana"
)

type Action struct {
	Action        ActionType         `json:"action"`
	Uid           uint               `json:"uid,omitzero"`
	TargetUid     uint               `json:"targetUid,omitzero"`
	ItemUid       uint               `json:"itemUid,omitzero"`
	Quantity      uint               `json:"quantity,omitzero"`
	Property      ActionProperty     `json:"property,omitempty"`
	QuestCode     QuestCode          `json:"questCode,omitempty"`
	Position      *Position          `json:"position,omitempty"`
	Customization *UnitCustomization `json:"customization,omitempty"`
}
