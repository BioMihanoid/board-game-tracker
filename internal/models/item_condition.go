package models

type ItemCondition string

const (
	ConditionNew  ItemCondition = "new"
	ConditionUsed ItemCondition = "used"
)

func (c ItemCondition) IsValid() bool {
	switch c {
	case ConditionNew, ConditionUsed:
		return true
	default:
		return false
	}
}

func (c ItemCondition) IsNew() bool {
	return c == ConditionNew
}

func (c ItemCondition) IsUsed() bool {
	return c == ConditionUsed
}
