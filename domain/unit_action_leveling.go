package domain

import "math"

func (u *Unit) LevelUp() *ActionResult {
	result := NewActionResult()
	if u.Stats.Progress.Experience < u.Stats.Progress.ExperienceNext {
		return result.WithResult(ResultNotEnoughResources)
	}
	u.Stats.Progress.Level++
	u.Stats.Progress.Experience -= u.Stats.Progress.ExperienceNext
	u.Stats.Progress.AttributesPoints += LEVEL_UP_ATTRIBUTES_POINTS
	u.Stats.Progress.BaseAttributesPoints += LEVEL_UP_BASE_ATTRIBUTES_POINTS
	u.Stats.Progress.ExperienceNext = u.NextLevelExp()
	return result.WithResult(ResultAccomplished)
}

func (u *Unit) NextLevelExp() uint {
	raw := EXPERIENCE_SEED * math.Pow(float64(u.Stats.Progress.Level), EXPERIENCE_POWER)
	return uint(raw/EXPERIENCE_SCALE) * uint(EXPERIENCE_SCALE)
}

func (u *Unit) SkillUp(skill ActionProperty) *ActionResult {
	result := NewActionResult()
	switch skill {
	case ActionPropertyStrength:
		if !u.tryToIncreaseAttribute(&u.Stats.Attributes.Strength) {
			return result.WithResult(ResultNotEnoughResources)
		}
	case ActionPropertyPhysique:
		if !u.tryToIncreaseAttribute(&u.Stats.Attributes.Physique) {
			return result.WithResult(ResultNotEnoughResources)
		}
	case ActionPropertyAgility:
		if !u.tryToIncreaseAttribute(&u.Stats.Attributes.Agility) {
			return result.WithResult(ResultNotEnoughResources)
		}
	case ActionPropertyEndurance:
		if !u.tryToIncreaseAttribute(&u.Stats.Attributes.Endurance) {
			return result.WithResult(ResultNotEnoughResources)
		}
	case ActionPropertyIntelligence:
		if !u.tryToIncreaseAttribute(&u.Stats.Attributes.Intelligence) {
			return result.WithResult(ResultNotEnoughResources)
		}
	case ActionPropertyInitiative:
		if !u.tryToIncreaseAttribute(&u.Stats.Attributes.Initiative) {
			return result.WithResult(ResultNotEnoughResources)
		}
	case ActionPropertyLuck:
		if !u.tryToIncreaseAttribute(&u.Stats.Attributes.Luck) {
			return result.WithResult(ResultNotEnoughResources)
		}
	case ActionPropertyHealth:
		if !u.tryToIncreaseBaseAttribute(&u.Stats.BaseAttributes.Health) {
			return result.WithResult(ResultNotEnoughResources)
		}
	case ActionPropertyStamina:
		if !u.tryToIncreaseBaseAttribute(&u.Stats.BaseAttributes.Stamina) {
			return result.WithResult(ResultNotEnoughResources)
		}
	case ActionPropertyMana:
		if !u.tryToIncreaseBaseAttribute(&u.Stats.BaseAttributes.Mana) {
			return result.WithResult(ResultNotEnoughResources)
		}
	default:
		return result.WithResult(ResultNotFound)
	}
	return result.WithResult(ResultAccomplished)
}

func (u *Unit) tryToIncreaseAttribute(attribute *float32) bool {
	price := uint(*attribute)/ATTRIBUTE_COST_STEP + 1
	if u.Stats.Progress.AttributesPoints < price {
		return false
	}
	u.Stats.Progress.AttributesPoints -= price
	*attribute++
	return true
}

func (u *Unit) tryToIncreaseBaseAttribute(attribute *float32) bool {
	price := uint(*attribute)/BASE_ATTRIBUTE_COST_STEP + 1
	if u.Stats.Progress.BaseAttributesPoints < price {
		return false
	}
	u.Stats.Progress.BaseAttributesPoints -= price
	*attribute++
	return true
}
