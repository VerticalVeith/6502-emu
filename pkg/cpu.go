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

func (cpu *Cpu) BRK(src word) {
	cpu.PC += 1
	cpu.Push(byte(cpu.PC >> 8))
	cpu.Push(byte(cpu.PC))
	cpu.Push(byte(cpu.SR) | Constant | Break)
	panic("not implemented")
	// SET_INTERRUPT(1);
	// cpu.PC = (Read(irqVectorH) << 8) + Read(irqVectorL);
}

func (cpu *Cpu) CLC(src word) {
	cpu.SR.Set(Carry, false)
}

func (cpu *Cpu) SEC(src word) {
	cpu.SR.Set(Carry, true)
}

func (cpu *Cpu) CLD(src word) {
	cpu.SR.Set(Decimal, false)
}

func (cpu *Cpu) SED(src word) {
	cpu.SR.Set(Decimal, true)
}

func (cpu *Cpu) CLI(src word) {
	cpu.SR.Set(Interupt, false)
}

func (cpu *Cpu) SEI(src word) {
	cpu.SR.Set(Interupt, true)
}

func (cpu *Cpu) CLV(src word) {
	cpu.SR.Set(Overflow, false)
}

func (cpu *Cpu) PHP(src word) {
	cpu.Push(byte(cpu.SR) | Constant | Break)
}

func (cpu *Cpu) PLP(src word) {
	cpu.SR = StatusRegister(cpu.Pop() | Constant | Break)
}

func (cpu *Cpu) PHA(src word) {
	cpu.Push(cpu.AC)
}

func (cpu *Cpu) PLA(src word) {
	cpu.AC = cpu.Pop()
	cpu.SR.Set(Negative, cpu.AC&0x80 != 0)
	cpu.SR.Set(Zero, cpu.AC == 0)
}

func (cpu *Cpu) BVC(src word) {
	if !cpu.SR.Has(Overflow) {
		cpu.PC = src
	}
}

func (cpu *Cpu) BVS(src word) {
	if cpu.SR.Has(Overflow) {
		cpu.PC = src
	}
}

func (cpu *Cpu) BCC(src word) {
	if !cpu.SR.Has(Carry) {
		cpu.PC = src
	}
}

func (cpu *Cpu) BCS(src word) {
	if cpu.SR.Has(Carry) {
		cpu.PC = src
	}
}

func (cpu *Cpu) BEQ(src word) {
	if cpu.SR.Has(Zero) {
		cpu.PC = src
	}
}

func (cpu *Cpu) BNE(src word) {
	if !cpu.SR.Has(Zero) {
		cpu.PC = src
	}
}

func (cpu *Cpu) BPL(src word) {
	if !cpu.SR.Has(Negative) {
		cpu.PC = src
	}
}

func (cpu *Cpu) JSR(src word) {
	cpu.PC -= 1
	cpu.Push(byte(cpu.PC >> 8))
	cpu.Push(byte(cpu.PC))
	cpu.PC = src
}

func (cpu *Cpu) BMI(src word) {
	if cpu.SR.Has(Negative) {
		cpu.PC = src
	}
}

func (cpu *Cpu) RTI(src word) {
	cpu.SR = StatusRegister(cpu.Pop() | Constant | Break)
	lo := cpu.Pop()
	hi := cpu.Pop()
	cpu.PC = (word(hi) << 8) | word(lo)
}

func (cpu *Cpu) RTS(src word) {
	lo := cpu.Pop()
	hi := cpu.Pop()
	cpu.PC = (word(hi) << 8) | word(lo) + 1
}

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
		floatMath := ((cpu.AC & 0xF) + (m & 0xF))
		if cpu.SR.Has(Carry) {
			floatMath += 1
		}
		if floatMath > 9 {
			tmp += 6
		}
		cpu.SR.Set(Negative, m&0x80 != 0)
		cpu.SR.Set(Overflow, !((cpu.AC^m)&0x80 > 0) && ((cpu.AC^byte(tmp))&0x80 > 0))
		if tmp > 0x99 {
			tmp += 96
		}
		cpu.SR.Set(Carry, tmp > 0x99)
	} else {
		cpu.SR.Set(Negative, m&0x80 != 0)
		cpu.SR.Set(Carry, tmp > 0xFF)
		cpu.SR.Set(Overflow, !((cpu.AC^m)&0x80 > 0) && ((cpu.AC^byte(tmp))&0x80 > 0))
	}

	cpu.AC = byte(tmp)
}

func (cpu *Cpu) STA(src word) {
	cpu.WriteByte(src, cpu.AC)
}

func (cpu *Cpu) LDA(src word) {
	cpu.AC = cpu.ReadByte(src)
	cpu.SR.Set(Negative, cpu.AC&0x80 != 0)
	cpu.SR.Set(Zero, cpu.AC == 0)
}

func (cpu *Cpu) STX(src word) {
	cpu.WriteByte(src, cpu.XR)
}

func (cpu *Cpu) LDX(src word) {
	cpu.XR = cpu.ReadByte(src)
	cpu.SR.Set(Negative, cpu.XR&0x80 != 0)
	cpu.SR.Set(Zero, cpu.XR == 0)
}

func (cpu *Cpu) STY(src word) {
	cpu.WriteByte(src, cpu.YR)
}

func (cpu *Cpu) LDY(src word) {
	cpu.YR = cpu.ReadByte(src)
	cpu.SR.Set(Negative, cpu.YR&0x80 != 0)
	cpu.SR.Set(Zero, cpu.YR == 0)
}

func (cpu *Cpu) CMP(src word) {
	tmp := word(cpu.AC) - word(cpu.ReadByte(src))
	cpu.SR.Set(Negative, tmp&0x80 != 0)
	cpu.SR.Set(Zero, byte(tmp) == 0)
	cpu.SR.Set(Carry, tmp < 0x100)
}

func (cpu *Cpu) CPY(src word) {
	tmp := word(cpu.YR) - word(cpu.ReadByte(src))
	cpu.SR.Set(Negative, tmp&0x80 != 0)
	cpu.SR.Set(Zero, byte(tmp) == 0)
	cpu.SR.Set(Carry, tmp < 0x100)
}

func (cpu *Cpu) CPX(src word) {
	tmp := word(cpu.XR) - word(cpu.ReadByte(src))
	cpu.SR.Set(Negative, tmp&0x80 != 0)
	cpu.SR.Set(Zero, byte(tmp) == 0)
	cpu.SR.Set(Carry, tmp < 0x100)
}

func (cpu *Cpu) JMP(src word) {
	cpu.PC = src
}

func (cpu *Cpu) BIT(src word) {
	m := cpu.ReadByte(src)
	res := m & cpu.AC
	cpu.SR.Set(Negative, res&0x80 != 0)
	cpu.SR = StatusRegister(byte(cpu.SR)&0x3F | m&0xC0 | Constant | Break)
	cpu.SR.Set(Zero, res == 0)
}

func (cpu *Cpu) SBC(src word) {
	m := cpu.ReadByte(src)
	tmp := word(cpu.AC) - word(m)
	if !cpu.SR.Has(Carry) {
		tmp -= 1
	}
	cpu.SR.Set(Negative, tmp&0x80 != 0)
	cpu.SR.Set(Zero, tmp == 0)
	cpu.SR.Set(Overflow, ((cpu.AC^byte(tmp))&0x80 > 0) && ((cpu.AC^m)&0x80 > 0))

	if cpu.SR.Has(Decimal) {
		floatMath := (cpu.AC & 0x0F)
		if !cpu.SR.Has(Carry) {
			floatMath -= 1
		}
		if floatMath < (m & 0x0F) {
			if tmp > 0x99 {
				tmp -= 0x60
			}
		}
	}

	cpu.SR.Set(Carry, tmp < 0x100)
	cpu.AC = byte(tmp)
}

func (cpu *Cpu) ASL(src word) {
	m := cpu.ReadByte(src)
	cpu.SR.Set(Carry, m&0x80 != 0)
	m = m << 1
	cpu.SR.Set(Negative, m&0x80 != 0)
	cpu.SR.Set(Zero, m == 0)
	cpu.WriteByte(src, m)
}

func (cpu *Cpu) ASL_ACC(src word) {
	m := cpu.ReadByte(src)
	cpu.SR.Set(Carry, m&0x80 != 0)
	m <<= 1
	cpu.SR.Set(Negative, m&0x80 != 0)
	cpu.SR.Set(Zero, m == 0)
	cpu.AC = m
}

func (cpu *Cpu) ROL(src word) {
	m := word(cpu.ReadByte(src)) << 1

	if cpu.SR.Has(Carry) {
		m |= 1
	}

	cpu.SR.Set(Carry, m > 0xFF)
	cpu.SR.Set(Negative, m&0x80 != 0)
	cpu.SR.Set(Zero, byte(m) == 0)

	cpu.WriteByte(src, byte(m))
}

func (cpu *Cpu) ROL_ACC(src word) {
	m := word(cpu.ReadByte(src)) << 1

	if cpu.SR.Has(Carry) {
		m |= 1
	}

	cpu.SR.Set(Carry, m > 0xFF)
	cpu.SR.Set(Negative, m&0x80 != 0)
	cpu.SR.Set(Zero, byte(m) == 0)

	cpu.AC = byte(m)
}

func (cpu *Cpu) LSR(src word) {
	m := cpu.ReadByte(src)
	cpu.SR.Set(Carry, m&1 > 0)
	m >>= 1

	cpu.SR.Set(Negative, m&0x80 != 0)
	cpu.SR.Set(Zero, m == 0)

	cpu.WriteByte(src, m)
}

func (cpu *Cpu) LSR_ACC(src word) {
	m := cpu.ReadByte(src)
	cpu.SR.Set(Carry, m&1 > 0)
	m >>= 1

	cpu.SR.Set(Negative, m&0x80 != 0)
	cpu.SR.Set(Zero, m == 0)

	cpu.AC = m
}

func (cpu *Cpu) ROR(src word) {
	m := word(cpu.ReadByte(src))

	if cpu.SR.Has(Carry) {
		m |= 0x100
	}

	cpu.SR.Set(Carry, m&1 > 0)
	m >>= 1
	cpu.SR.Set(Negative, m&0x80 != 0)
	cpu.SR.Set(Zero, byte(m) == 0)

	cpu.WriteByte(src, byte(m))
}

func (cpu *Cpu) ROR_ACC(src word) {
	m := word(cpu.ReadByte(src))

	if cpu.SR.Has(Carry) {
		m |= 0x100
	}

	cpu.SR.Set(Carry, m&1 > 0)
	m >>= 1
	cpu.SR.Set(Negative, m&0x80 != 0)
	cpu.SR.Set(Zero, byte(m) == 0)

	cpu.AC = byte(m)
}

func (cpu *Cpu) DEC(src word) {
	m := cpu.ReadByte(src) - 1
	cpu.SR.Set(Negative, m&0x80 != 0)
	cpu.SR.Set(Zero, byte(m) == 0)
	cpu.WriteByte(src, m)
}

func (cpu *Cpu) INC(src word) {
	m := cpu.ReadByte(src) + 1
	cpu.SR.Set(Negative, m&0x80 != 0)
	cpu.SR.Set(Zero, byte(m) == 0)
	cpu.WriteByte(src, m)
}

func (cpu *Cpu) INY(src word) {
	cpu.YR += 1
	cpu.SR.Set(Negative, cpu.YR&0x80 != 0)
	cpu.SR.Set(Zero, cpu.YR == 0)
}

func (cpu *Cpu) INX(src word) {
	cpu.XR += 1
	cpu.SR.Set(Negative, cpu.XR&0x80 != 0)
	cpu.SR.Set(Zero, cpu.XR == 0)
}

func (cpu *Cpu) TSX(src word) {
	cpu.SR.Set(Negative, cpu.SP&0x80 != 0)
	cpu.SR.Set(Zero, cpu.SP == 0)
	cpu.XR = cpu.SP
}

func (cpu *Cpu) TAX(src word) {
	cpu.SR.Set(Negative, cpu.XR&0x80 != 0)
	cpu.SR.Set(Zero, cpu.XR == 0)
	cpu.AC = cpu.XR
}

func (cpu *Cpu) TXA(src word) {
	cpu.SR.Set(Negative, cpu.XR&0x80 != 0)
	cpu.SR.Set(Zero, cpu.XR == 0)
	cpu.AC = cpu.XR
}

func (cpu *Cpu) TXS(src word) {
	cpu.SP = cpu.XR
}

func (cpu *Cpu) DEX(src word) {
	cpu.XR -= 1
	cpu.SR.Set(Negative, cpu.XR&0x80 != 0)
	cpu.SR.Set(Zero, cpu.XR == 0)
}

func (cpu *Cpu) DEY(src word) {
	cpu.YR -= 1
	cpu.SR.Set(Negative, cpu.YR&0x80 != 0)
	cpu.SR.Set(Zero, cpu.YR == 0)
}

func (cpu *Cpu) TYA(src word) {
	cpu.AC = cpu.YR
	cpu.SR.Set(Negative, cpu.AC&0x80 != 0)
	cpu.SR.Set(Zero, cpu.AC == 0)
}

func (cpu *Cpu) TAY(src word) {
	cpu.YR = cpu.AC
	cpu.SR.Set(Negative, cpu.YR&0x80 != 0)
	cpu.SR.Set(Zero, cpu.YR == 0)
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

	instructions[0x00] = Instr{cpu.AddrImplied, cpu.BRK}
	instructions[0x10] = Instr{cpu.AddrRelative, cpu.BPL}
	instructions[0x20] = Instr{cpu.AddrAbsolute, cpu.JSR}
	instructions[0x30] = Instr{cpu.AddrRelative, cpu.BMI}
	instructions[0x40] = Instr{cpu.AddrImmediate, cpu.RTI}
	instructions[0x50] = Instr{cpu.AddrRelative, cpu.BVC}
	instructions[0x60] = Instr{cpu.AddrImmediate, cpu.RTS}
	instructions[0x70] = Instr{cpu.AddrRelative, cpu.BVS}
	instructions[0x90] = Instr{cpu.AddrRelative, cpu.BCC}
	instructions[0xA0] = Instr{cpu.AddrImmediate, cpu.LDY}
	instructions[0xB0] = Instr{cpu.AddrRelative, cpu.BCS}
	instructions[0xC0] = Instr{cpu.AddrImmediate, cpu.CPY}
	instructions[0xD0] = Instr{cpu.AddrRelative, cpu.BNE}
	instructions[0xE0] = Instr{cpu.AddrImmediate, cpu.CPX}
	instructions[0xF0] = Instr{cpu.AddrRelative, cpu.BEQ}

	instructions[0x01] = Instr{cpu.AddrIndexedXIndirect, cpu.ORA}
	instructions[0x11] = Instr{cpu.AddrIndexedYIndirect, cpu.ORA}
	instructions[0x21] = Instr{cpu.AddrIndexedXIndirect, cpu.AND}
	instructions[0x31] = Instr{cpu.AddrIndexedYIndirect, cpu.AND}
	instructions[0x41] = Instr{cpu.AddrIndexedXIndirect, cpu.EOR}
	instructions[0x51] = Instr{cpu.AddrIndexedYIndirect, cpu.EOR}
	instructions[0x61] = Instr{cpu.AddrIndexedXIndirect, cpu.ADC}
	instructions[0x71] = Instr{cpu.AddrIndexedYIndirect, cpu.ADC}
	instructions[0x81] = Instr{cpu.AddrIndexedXIndirect, cpu.STA}
	instructions[0x91] = Instr{cpu.AddrIndexedYIndirect, cpu.STA}
	instructions[0xA1] = Instr{cpu.AddrIndexedXIndirect, cpu.LDA}
	instructions[0xB1] = Instr{cpu.AddrIndexedYIndirect, cpu.LDA}
	instructions[0xC1] = Instr{cpu.AddrIndexedXIndirect, cpu.CMP}
	instructions[0xD1] = Instr{cpu.AddrIndexedYIndirect, cpu.CMP}
	instructions[0xE1] = Instr{cpu.AddrIndexedXIndirect, cpu.SBC}
	instructions[0xF1] = Instr{cpu.AddrIndexedYIndirect, cpu.SBC}

	instructions[0xA2] = Instr{cpu.AddrImmediate, cpu.LDX}

	instructions[0x84] = Instr{cpu.AddrZeroPage, cpu.BIT}
	instructions[0x84] = Instr{cpu.AddrZeroPage, cpu.STY}
	instructions[0x94] = Instr{cpu.AddrIndexedXZeroPage, cpu.STY}
	instructions[0xA4] = Instr{cpu.AddrZeroPage, cpu.LDY}
	instructions[0xB4] = Instr{cpu.AddrIndexedXZeroPage, cpu.LDY}
	instructions[0xC4] = Instr{cpu.AddrZeroPage, cpu.CPY}
	instructions[0xE4] = Instr{cpu.AddrZeroPage, cpu.CPX}

	instructions[0x05] = Instr{cpu.AddrZeroPage, cpu.ORA}
	instructions[0x15] = Instr{cpu.AddrIndexedXZeroPage, cpu.ORA}
	instructions[0x25] = Instr{cpu.AddrZeroPage, cpu.AND}
	instructions[0x35] = Instr{cpu.AddrIndexedXZeroPage, cpu.AND}
	instructions[0x45] = Instr{cpu.AddrZeroPage, cpu.EOR}
	instructions[0x55] = Instr{cpu.AddrIndexedXZeroPage, cpu.EOR}
	instructions[0x65] = Instr{cpu.AddrZeroPage, cpu.ADC}
	instructions[0x75] = Instr{cpu.AddrIndexedXZeroPage, cpu.ADC}
	instructions[0x85] = Instr{cpu.AddrIndexedXZeroPage, cpu.STA}
	instructions[0x95] = Instr{cpu.AddrZeroPage, cpu.STA}
	instructions[0xA5] = Instr{cpu.AddrIndexedXZeroPage, cpu.LDA}
	instructions[0xB5] = Instr{cpu.AddrZeroPage, cpu.LDA}
	instructions[0xC5] = Instr{cpu.AddrIndexedXZeroPage, cpu.CMP}
	instructions[0xD5] = Instr{cpu.AddrZeroPage, cpu.CMP}
	instructions[0xE5] = Instr{cpu.AddrIndexedXZeroPage, cpu.SBC}
	instructions[0xF5] = Instr{cpu.AddrZeroPage, cpu.SBC}

	instructions[0x06] = Instr{cpu.AddrZeroPage, cpu.ASL}
	instructions[0x16] = Instr{cpu.AddrIndexedXZeroPage, cpu.ASL}
	instructions[0x26] = Instr{cpu.AddrZeroPage, cpu.ROL}
	instructions[0x36] = Instr{cpu.AddrIndexedXZeroPage, cpu.ROL}
	instructions[0x46] = Instr{cpu.AddrZeroPage, cpu.LSR}
	instructions[0x56] = Instr{cpu.AddrIndexedXZeroPage, cpu.LSR}
	instructions[0x66] = Instr{cpu.AddrZeroPage, cpu.ROR}
	instructions[0x76] = Instr{cpu.AddrIndexedXZeroPage, cpu.ROR}
	instructions[0x86] = Instr{cpu.AddrIndexedXZeroPage, cpu.STX}
	instructions[0x96] = Instr{cpu.AddrZeroPage, cpu.STX}
	instructions[0xA6] = Instr{cpu.AddrIndexedXZeroPage, cpu.LDX}
	instructions[0xB6] = Instr{cpu.AddrZeroPage, cpu.LDX}
	instructions[0xC6] = Instr{cpu.AddrIndexedXZeroPage, cpu.DEC}
	instructions[0xD6] = Instr{cpu.AddrZeroPage, cpu.DEC}
	instructions[0xE6] = Instr{cpu.AddrIndexedXZeroPage, cpu.INC}
	instructions[0xF6] = Instr{cpu.AddrZeroPage, cpu.INC}

	instructions[0x08] = Instr{cpu.AddrImplied, cpu.PHP}
	instructions[0x18] = Instr{cpu.AddrImplied, cpu.CLC}
	instructions[0x28] = Instr{cpu.AddrImplied, cpu.PLP}
	instructions[0x38] = Instr{cpu.AddrImplied, cpu.SEC}
	instructions[0x48] = Instr{cpu.AddrImplied, cpu.PHA}
	instructions[0x58] = Instr{cpu.AddrImplied, cpu.CLI}
	instructions[0x68] = Instr{cpu.AddrImplied, cpu.PLA}
	instructions[0x78] = Instr{cpu.AddrImplied, cpu.SEI}
	instructions[0x88] = Instr{cpu.AddrImplied, cpu.DEY}
	instructions[0x98] = Instr{cpu.AddrImplied, cpu.TYA}
	instructions[0xA8] = Instr{cpu.AddrImplied, cpu.TAY}
	instructions[0xB8] = Instr{cpu.AddrImplied, cpu.CLV}
	instructions[0xC8] = Instr{cpu.AddrImplied, cpu.INY}
	instructions[0xD8] = Instr{cpu.AddrImplied, cpu.CLD}
	instructions[0xE8] = Instr{cpu.AddrImplied, cpu.INX}
	instructions[0xF8] = Instr{cpu.AddrImplied, cpu.SED}

	instructions[0x09] = Instr{cpu.AddrImmediate, cpu.ORA}
	instructions[0x19] = Instr{cpu.AddrIndexedYAbsolute, cpu.ORA}
	instructions[0x29] = Instr{cpu.AddrImmediate, cpu.AND}
	instructions[0x39] = Instr{cpu.AddrIndexedYAbsolute, cpu.AND}
	instructions[0x49] = Instr{cpu.AddrImmediate, cpu.EOR}
	instructions[0x59] = Instr{cpu.AddrIndexedYAbsolute, cpu.EOR}
	instructions[0x69] = Instr{cpu.AddrImmediate, cpu.ADC}
	instructions[0x79] = Instr{cpu.AddrIndexedYAbsolute, cpu.ADC}
	instructions[0x89] = Instr{cpu.AddrImmediate, cpu.STA}
	instructions[0x99] = Instr{cpu.AddrIndexedYAbsolute, cpu.STA}
	instructions[0xA9] = Instr{cpu.AddrImmediate, cpu.LDA}
	instructions[0xB9] = Instr{cpu.AddrIndexedYAbsolute, cpu.LDA}
	instructions[0xC9] = Instr{cpu.AddrImmediate, cpu.CMP}
	instructions[0xD9] = Instr{cpu.AddrIndexedYAbsolute, cpu.CMP}
	instructions[0xE9] = Instr{cpu.AddrImmediate, cpu.SBC}
	instructions[0xF9] = Instr{cpu.AddrIndexedYAbsolute, cpu.SBC}

	instructions[0x0A] = Instr{cpu.AddrAccumulator, cpu.ASL_ACC}
	instructions[0x2A] = Instr{cpu.AddrAccumulator, cpu.ROL_ACC}
	instructions[0x4A] = Instr{cpu.AddrAccumulator, cpu.LSR_ACC}
	instructions[0x6A] = Instr{cpu.AddrAccumulator, cpu.ROR_ACC}
	instructions[0x8A] = Instr{cpu.AddrImplied, cpu.TXA}
	instructions[0x9A] = Instr{cpu.AddrImplied, cpu.TXS}
	instructions[0xAA] = Instr{cpu.AddrImplied, cpu.TAX}
	instructions[0xBA] = Instr{cpu.AddrImplied, cpu.TSX}
	instructions[0xCA] = Instr{cpu.AddrImplied, cpu.DEX}

	instructions[0x2C] = Instr{cpu.AddrAbsolute, cpu.BIT}
	instructions[0x4C] = Instr{cpu.AddrAbsolute, cpu.JMP}
	instructions[0x6C] = Instr{cpu.AddrAbsoluteIndirect, cpu.JMP}
	instructions[0x8C] = Instr{cpu.AddrAbsolute, cpu.STY}
	instructions[0xAC] = Instr{cpu.AddrAbsolute, cpu.LDY}
	instructions[0xBC] = Instr{cpu.AddrIndexedXAbsolute, cpu.LDY}
	instructions[0xCC] = Instr{cpu.AddrAbsolute, cpu.CPY}
	instructions[0xEC] = Instr{cpu.AddrAbsolute, cpu.CPX}

	instructions[0x0D] = Instr{cpu.AddrAbsolute, cpu.ORA}
	instructions[0x1D] = Instr{cpu.AddrIndexedXAbsolute, cpu.ORA}
	instructions[0x2D] = Instr{cpu.AddrAbsolute, cpu.AND}
	instructions[0x3D] = Instr{cpu.AddrIndexedXAbsolute, cpu.AND}
	instructions[0x5D] = Instr{cpu.AddrAbsolute, cpu.EOR}
	instructions[0x6D] = Instr{cpu.AddrIndexedXAbsolute, cpu.EOR}
	instructions[0x6D] = Instr{cpu.AddrAbsolute, cpu.ADC}
	instructions[0x7D] = Instr{cpu.AddrIndexedXAbsolute, cpu.ADC}
	instructions[0x8D] = Instr{cpu.AddrAbsolute, cpu.STA}
	instructions[0x9D] = Instr{cpu.AddrIndexedYAbsolute, cpu.STA}
	instructions[0xAD] = Instr{cpu.AddrAbsolute, cpu.LDA}
	instructions[0xBD] = Instr{cpu.AddrIndexedYAbsolute, cpu.LDA}
	instructions[0xCD] = Instr{cpu.AddrAbsolute, cpu.CMP}
	instructions[0xDD] = Instr{cpu.AddrIndexedYAbsolute, cpu.CMP}
	instructions[0xED] = Instr{cpu.AddrAbsolute, cpu.SBC}
	instructions[0xFD] = Instr{cpu.AddrIndexedYAbsolute, cpu.SBC}

	instructions[0x0E] = Instr{cpu.AddrAbsolute, cpu.ASL}
	instructions[0x1E] = Instr{cpu.AddrIndexedXAbsolute, cpu.ASL}
	instructions[0x2E] = Instr{cpu.AddrAbsolute, cpu.ROL}
	instructions[0x3E] = Instr{cpu.AddrIndexedXAbsolute, cpu.ROL}
	instructions[0x5E] = Instr{cpu.AddrAbsolute, cpu.LSR}
	instructions[0x6E] = Instr{cpu.AddrIndexedXAbsolute, cpu.LSR}
	instructions[0x6E] = Instr{cpu.AddrAbsolute, cpu.ROR}
	instructions[0x7E] = Instr{cpu.AddrIndexedXAbsolute, cpu.ROR}
	instructions[0x8E] = Instr{cpu.AddrAbsolute, cpu.STX}
	instructions[0xAE] = Instr{cpu.AddrAbsolute, cpu.LDX}
	instructions[0xBE] = Instr{cpu.AddrIndexedYAbsolute, cpu.LDX}
	instructions[0xCE] = Instr{cpu.AddrAbsolute, cpu.DEC}
	instructions[0xDE] = Instr{cpu.AddrIndexedYAbsolute, cpu.DEC}
	instructions[0xEE] = Instr{cpu.AddrAbsolute, cpu.INC}
	instructions[0xFE] = Instr{cpu.AddrIndexedYAbsolute, cpu.INC}

	return instructions
}

func (cpu *Cpu) Step() {
	opCode := cpu.Fetch()
	instr := cpu.Instructions[opCode]
	src := instr.Addr()
	instr.Code(src)
}
