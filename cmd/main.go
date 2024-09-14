package main

import cpu "emu/6502/pkg"

func main() {
	unit := cpu.NewCpu()
	unit.Memory[0] = 0x00
	unit.Memory[1] = 0x01

	unit.Step()
}
