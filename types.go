package wheel

// AnimationType задаёт стиль анимации колеса.
type AnimationType int

const (
	// AnimClassic — колесо вращается, стрелка сверху неподвижна.
	AnimClassic AnimationType = iota
	// AnimInnerSpin — колесо неподвижно, внутренний кружок с красной стрелкой вращается.
	AnimInnerSpin
	// AnimSlotMachine — участники прокручиваются как барабан игрового автомата,
	// победитель останавливается в центре выделенной строки.
	AnimSlotMachine
)

const (
	imgSize     = 500
	margin      = 30
	centerR     = 25
	spinnerR    = 42  // радиус кружка-спиннера для AnimInnerSpin
	fontSize    = 22.0
	totalFrames = 60
	fullSpins   = 5
	weightBase  = 3 // w = 1/(hits+base), не даёт весу обнулиться
)

// Participant — участник колеса с историей выпадений.
type Participant struct {
	Label string
	Hits  int
}
