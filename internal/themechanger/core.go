package themechanger

type AutoMode int

const (
	BasedOnTime AutoMode = iota
	BasedOnPosition
	BasedOnSystem
)

var (
	mode         = BasedOnTime
	defaultDark  = "18:00"
	defaultLight = "06:00"
	autoStart    = true
)
