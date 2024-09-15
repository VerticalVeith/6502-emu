package cpu

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestReads(t *testing.T) {
	cpu := NewCpu()
	cpu.Memory[0x0000] = 0x01
	cpu.Memory[0x0001] = 0x02
	cpu.Memory[0x0002] = 0x03
	cpu.Memory[0x0003] = 0x04
	cpu.Memory[0x0100] = 0x05
	cpu.Memory[0x0200] = 0x06
	cpu.Memory[0xFF00] = 0x07
	cpu.Memory[0x00FF] = 0x08
	cpu.Memory[0xFFFF] = 0x09

	memCopy := cpu.Memory

	memCopy[0] = 0
	assert.NotEqual(t, memCopy, cpu.Memory)
	memCopy[0] = cpu.Memory[0]

	assert.EqualValues(t, cpu.ReadByte(0x0000), 0x01)
	assert.EqualValues(t, cpu.ReadByte(0x0001), 0x02)
	assert.EqualValues(t, cpu.ReadByte(0x0002), 0x03)
	assert.EqualValues(t, cpu.ReadByte(0x0003), 0x04)
	assert.EqualValues(t, cpu.ReadByte(0x0100), 0x05)
	assert.EqualValues(t, cpu.ReadByte(0x0200), 0x06)
	assert.EqualValues(t, cpu.ReadByte(0xFF00), 0x07)
	assert.EqualValues(t, cpu.ReadByte(0x00FF), 0x08)
	assert.EqualValues(t, cpu.ReadByte(0xFFFF), 0x09)

	assert.EqualValues(t, cpu.ReadWord(0x0000), 0x0201)
	assert.EqualValues(t, cpu.ReadWord(0x0001), 0x0302)
	assert.EqualValues(t, cpu.ReadWord(0x0002), 0x0403)
	assert.EqualValues(t, cpu.ReadWord(0x0003), 0x0004)
	assert.EqualValues(t, cpu.ReadWord(0x0100), 0x0005)
	assert.EqualValues(t, cpu.ReadWord(0x0200), 0x0006)
	assert.EqualValues(t, cpu.ReadWord(0xFF00), 0x0007)
	assert.EqualValues(t, cpu.ReadWord(0x00FF), 0x0508)
	assert.EqualValues(t, cpu.ReadWord(0xFFFF), 0x0109)

	assert.Equal(t, memCopy, cpu.Memory)
}

func TestADCImm(t *testing.T) {
	cpu := NewCpu()
	cpu.Memory[0x0000] = 0x69
	cpu.Memory[0x0001] = 0x1
	cpu.Memory[0x0002] = 0x69
	cpu.Memory[0x0003] = 0x10

	cpu.Step()

	assert.EqualValues(t, 0x1, cpu.AC, "AC has the wrong value")
	assert.EqualValues(t, 0x2, cpu.PC, "PC has the wrong value")

	cpu.Step()

	assert.EqualValues(t, 0x11, cpu.AC, "AC has the wrong value")
	assert.EqualValues(t, 0x4, cpu.PC, "PC has the wrong value")
}
