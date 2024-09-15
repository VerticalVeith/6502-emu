package main

import cpu "emu/6502/pkg"

func main() {
	unit := cpu.NewCpu()
	unit.Memory[0x0000] = 0x69
	unit.Memory[0x0001] = 0x6
	unit.Memory[0x0002] = 0x69
	unit.Memory[0x0003] = 0x25

	unit.Step()
}
