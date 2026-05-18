package domain

type Skill interface {
	Execute(attacker *Pokemon, defender *Pokemon) string
	GetName() string
	GetPP() int
}

type BaseSkill struct {
	Name  string
	PP    int
	MaxPP int
}

func (s *BaseSkill) GetName() string {
	return s.Name
}

func (s *BaseSkill) GetPP() int {
	return s.PP
}
