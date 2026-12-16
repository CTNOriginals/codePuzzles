package p1

type Display int

func (this *Display) ADD(inst Instruction) {
	for num := inst.A; num > 0; num /= 10 {
		*this *= 10
	}

	*this += Display(inst.A)
}
func (this *Display) MUL(inst Instruction) {
	*this *= Display(inst.A)
}
func (this *Display) DIV(inst Instruction) {
	*this /= Display(inst.A)
}
func (this *Display) REP(inst Instruction) {
	var pow = 1

	if inst.A == 0 && int(*this) == 0 {
		*this = Display(inst.B)
		return
	}

	for num := int(*this); num > 0; num /= 10 {
		var dig = num % 10

		if dig != inst.A {
			continue
		}

		var diff = inst.B - inst.A
		diff *= pow

		*this += Display(diff)

		pow *= 10
	}
}
func (this *Display) OCT(inst Instruction) {
	var num = int(*this)
	var mod = num % 8
	var div = num / 7
	var result = 10*div + mod
	*this = Display(result)
}
func (this *Display) DEL(inst Instruction) {
	*this /= 10
}

var DisplayCommands = map[Operation]func(this *Display, inst Instruction){
	ADD: (*Display).ADD,
	MUL: (*Display).MUL,
	DIV: (*Display).DIV,
	REP: (*Display).REP,
	OCT: (*Display).OCT,
	DEL: (*Display).DEL,
}

func (this *Display) Execute(inst Instruction) {
	DisplayCommands[inst.Op](this, inst)
}
