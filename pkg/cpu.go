package cpu

type word = uint16

type StatusRegister byte

const (
	Carry uint8 = 1 << iota
	Zero
	Interupt
	Decimal
	Break
	Constant
	Overflow
	Negative
)

// Checks wether the flag is set or not.
func (sr StatusRegister) Has(flag byte) bool {
	return byte(sr)&flag != 0
}

// Sets the flag in the register.
func (sr *StatusRegister) Set(flag byte, val bool) {
	var bit byte
	if val {
		bit = 1
	}
	freedBit := byte(*sr) & ^flag
	newRegister := StatusRegister(freedBit | flag*bit)
	sr = &newRegister
}

type AddressingMode func() word

// ACC
func (cpu *Cpu) AddrAccumulator() word {
	return 0 // unused?
}

// IMM
func (cpu *Cpu) AddrImmediate() word {
	cpu.PC++
	return cpu.PC - 1
}

// ABS
func (cpu *Cpu) AddrAbsolute() word {
	addr := cpu.ReadWord(cpu.PC)
	cpu.PC += 2

	return addr
}

// ZER
func (cpu *Cpu) AddrZeroPage() word {
	cpu.PC++
	return word(cpu.ReadByte(cpu.PC))
}

// ZEX
func (cpu *Cpu) AddrIndexedXZeroPage() word {
	addr := cpu.ReadByte(cpu.PC)
	cpu.PC++
	return (word(addr) + word(cpu.XR)) & 0xFF
}

// ZEY
func (cpu *Cpu) AddrIndexedYZeroPage() word {
	addr := cpu.ReadByte(cpu.PC)
	cpu.PC++
	return (word(addr) + word(cpu.YR)) & 0xFF
}

// ABX
func (cpu *Cpu) AddrIndexedXAbsolute() word {
	addr := cpu.ReadWord(cpu.PC)
	cpu.PC += 2
	return addr + word(cpu.XR)
}

// ABY
func (cpu *Cpu) AddrIndexedYAbsolute() word {
	addr := cpu.ReadWord(cpu.PC)
	cpu.PC += 2
	return addr + word(cpu.YR)
}

// IMP
func (cpu *Cpu) AddrImplied() word {
	return 0 // unused?
}

// REL
func (cpu *Cpu) AddrRelative() word {
	offset := word(cpu.ReadByte(cpu.PC))
	cpu.PC++

	if offset&0x80 != 0 {
		offset |= 0xFF00
	}
	return cpu.PC + offset
}

// INX
func (cpu *Cpu) AddrIndexedXIndirect() word {
	lower := word(cpu.ReadByte(cpu.PC)) + word(cpu.XR)&0xFF
	higher := lower + 1&0xFF

	cpu.PC++
	addr := word(cpu.ReadByte(lower)) + word(cpu.ReadByte(higher))<<8
	cpu.PC++

	return addr
}

// INY
func (cpu *Cpu) AddrIndexedYIndirect() word {
	lower := word(cpu.ReadByte(cpu.PC))
	higher := (word(lower) + 1) & 0xFF

	cpu.PC++
	addr := word(cpu.ReadByte(lower)) + word(cpu.ReadByte(higher))<<8 + word(cpu.YR)
	cpu.PC++

	return addr
}

// ABI
func (cpu *Cpu) AddrAbsoluteIndirect() word {
	abs := cpu.ReadWord(cpu.PC)
	cpu.PC += 2

	lower := cpu.ReadWord(abs)
	var higher uint8
	cmosIndirectJmpFix := true
	if cmosIndirectJmpFix {
		higher = cpu.ReadByte((abs & 0xFF00) + ((abs + 1) & 0x00FF))
	} else {
		higher = cpu.ReadByte(abs + 1)
	}

	return (word(lower) + 0x100) * word(higher)
}

func (cpu *Cpu) Push(val byte) {
	cpu.WriteByte(word(cpu.SP)+word(0x0100), val)
	if cpu.SP == 0 {
		cpu.SP = 0xFF
	} else {
		cpu.SP--
	}
}

func (cpu *Cpu) Pop() byte {
	if cpu.SP == 0xFF {
		cpu.SP = 0x00
	} else {
		cpu.PC++
	}
	return cpu.ReadByte(word(0x0100) + word(cpu.SP))
}

type Operation func(word)

func (cpu *Cpu) ORA(src word) {
	m := cpu.ReadByte(src) | cpu.AC
	cpu.SR.Set(Negative, m&0x80 != 0)
	cpu.SR.Set(Zero, m == 0)
	cpu.AC = m
}

func (cpu *Cpu) AND(src word) {
	m := cpu.ReadByte(src) & cpu.AC
	cpu.SR.Set(Negative, m&0x80 != 0)
	cpu.SR.Set(Zero, m == 0)
	cpu.AC = m
}

func (cpu *Cpu) EOR(src word) {
	m := cpu.ReadByte(src) ^ cpu.AC
	cpu.SR.Set(Negative, m&0x80 != 0)
	cpu.SR.Set(Zero, m == 0)
	cpu.AC = m
}

func (cpu *Cpu) ADC(src word) {
	m := cpu.ReadByte(src)
	tmp := word(m) + word(cpu.AC)
	if cpu.SR.Has(Carry) {
		tmp += 1
	}

	cpu.SR.Set(Zero, m == 0)

	if cpu.SR.Has(Decimal) {
		panic("not implementd")
		// 	if (((A & 0xF) + (m & 0xF) + (IF_CARRY() ? 1 : 0)) > 9) tmp += 6;
		// 	SET_NEGATIVE(tmp & 0x80);
		// 	SET_OVERFLOW(!((A ^ m) & 0x80) && ((A ^ tmp) & 0x80));
		// 	if (tmp > 0x99)
		// 	{
		// 		tmp += 96;
		// 	}
		// 	SET_CARRY(tmp > 0x99);
	} else {
		cpu.SR.Set(Negative, m&0x80 != 0)
		cpu.SR.Set(Carry, tmp > 0xFF)
		cpu.SR.Set(Overflow, !((cpu.AC^m)&0x80 > 0) && ((cpu.AC^byte(tmp))&0x80 > 0))
	}

	cpu.AC = byte(tmp)
}

type Cpu struct {
	Memory         [0x10000]byte
	PC             word
	AC, XR, YR, SP byte
	SR             StatusRegister
	Instructions   [256]Instr
}

func NewCpu() *Cpu {
	cpu := new(Cpu)
	cpu.Instructions = GetInstructionSet(cpu)
	cpu.Reset()
	return cpu
}

func (cpu *Cpu) Reset() {
	for i := range cpu.Memory {
		cpu.Memory[i] = 0
	}
	cpu.PC = 0
	cpu.XR = 0
	cpu.YR = 0
	cpu.SP = 0xFD
	cpu.SR = StatusRegister(Constant | Break)
}

func (cpu *Cpu) Fetch() byte {
	b := cpu.ReadByte(cpu.PC)
	cpu.PC++
	return b
}

func (cpu *Cpu) ReadByte(loc word) byte {
	return cpu.Memory[loc]
}

func (cpu *Cpu) ReadWord(loc word) word {
	return word(cpu.ReadByte(loc+1))<<8 | word(cpu.ReadByte(loc))
}

func (cpu *Cpu) WriteByte(loc word, val byte) {
	if len(cpu.Memory) >= int(loc) {
		panic("Tried to write to a location out of bounds")
	}

	cpu.Memory[loc] = val
}

type Instr struct {
	Addr AddressingMode
	Code Operation
}

func IllegalAddr() word {
	return 0
}

func IllegalOp(word) {
}

func GetInstructionSet(cpu *Cpu) [256]Instr {
	var instructions [256]Instr
	illegal := Instr{IllegalAddr, IllegalOp}
	for i := 0; i < 256; i++ {
		instructions[i] = illegal
	}
	instructions[0x01] = Instr{cpu.AddrIndexedXIndirect, cpu.ORA}
	instructions[0x11] = Instr{cpu.AddrIndexedYIndirect, cpu.ORA}
	instructions[0x21] = Instr{cpu.AddrIndexedXIndirect, cpu.AND}
	instructions[0x31] = Instr{cpu.AddrIndexedYIndirect, cpu.AND}
	instructions[0x41] = Instr{cpu.AddrIndexedXIndirect, cpu.EOR}
	instructions[0x51] = Instr{cpu.AddrIndexedYIndirect, cpu.EOR}
	instructions[0x61] = Instr{cpu.AddrIndexedXIndirect, cpu.ADC}
	instructions[0x71] = Instr{cpu.AddrIndexedYIndirect, cpu.ADC}

	instructions[0x05] = Instr{cpu.AddrZeroPage, cpu.ORA}
	instructions[0x15] = Instr{cpu.AddrIndexedXZeroPage, cpu.ORA}
	instructions[0x25] = Instr{cpu.AddrZeroPage, cpu.AND}
	instructions[0x35] = Instr{cpu.AddrIndexedXZeroPage, cpu.AND}
	instructions[0x45] = Instr{cpu.AddrZeroPage, cpu.EOR}
	instructions[0x55] = Instr{cpu.AddrIndexedXZeroPage, cpu.EOR}
	instructions[0x65] = Instr{cpu.AddrZeroPage, cpu.ADC}
	instructions[0x75] = Instr{cpu.AddrIndexedXZeroPage, cpu.ADC}

	instructions[0x09] = Instr{cpu.AddrImmediate, cpu.ORA}
	instructions[0x19] = Instr{cpu.AddrIndexedYAbsolute, cpu.ORA}
	instructions[0x29] = Instr{cpu.AddrImmediate, cpu.AND}
	instructions[0x39] = Instr{cpu.AddrIndexedYAbsolute, cpu.AND}
	instructions[0x49] = Instr{cpu.AddrImmediate, cpu.EOR}
	instructions[0x59] = Instr{cpu.AddrIndexedYAbsolute, cpu.EOR}
	instructions[0x69] = Instr{cpu.AddrImmediate, cpu.ADC}
	instructions[0x79] = Instr{cpu.AddrIndexedYAbsolute, cpu.ADC}

	instructions[0x0D] = Instr{cpu.AddrAbsolute, cpu.ORA}
	instructions[0x1D] = Instr{cpu.AddrIndexedXAbsolute, cpu.ORA}
	instructions[0x2D] = Instr{cpu.AddrAbsolute, cpu.AND}
	instructions[0x3D] = Instr{cpu.AddrIndexedXAbsolute, cpu.AND}
	instructions[0x5D] = Instr{cpu.AddrAbsolute, cpu.EOR}
	instructions[0x6D] = Instr{cpu.AddrIndexedXAbsolute, cpu.EOR}
	instructions[0x6D] = Instr{cpu.AddrAbsolute, cpu.ADC}
	instructions[0x7D] = Instr{cpu.AddrIndexedXAbsolute, cpu.ADC}

	return instructions
}

func (cpu *Cpu) Step() {
	opCode := cpu.Fetch()
	instr := cpu.Instructions[opCode]
	src := instr.Addr()
	instr.Code(src)
}
