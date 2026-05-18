package battle

var TypeChart = map[string]map[string]float64{
	"불": {
		"풀": 2.0,
		"물": 0.5,
		"불": 0.5,
	},
	"물": {
		"불": 2.0,
		"풀": 0.5,
		"물": 0.5,
	},
	"풀": {
		"물": 2.0,
		"불": 0.5,
		"풀": 0.5,
	},
	"전기": {
		"물":  2.0,
		"전기": 0.5,
		"풀":  0.5,
	},
}

func GetEffectiveness(attackerType, defenderType string) float64 {
	if defenders, ok := TypeChart[attackerType]; ok {
		if eff, ok := defenders[defenderType]; ok {
			return eff
		}
	}
	return 1.0
}
