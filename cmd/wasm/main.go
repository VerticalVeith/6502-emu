//go:build js && wasm

package main

import (
	cpu "emu/6502/pkg"
	js "syscall/js"
)

var unit = cpu.NewCpu()
var memoryMapJs = js.Global().Get("Uint8Array").New(len(unit.Memory))
var cpuStateJs = js.Global().Get("Uint8Array").New(7)

func refreshJsState() {
	var cpuState = []byte{
		byte(0xFF & (unit.PC >> 8)), byte(0xFF & unit.PC),
		unit.SP,
		byte(unit.SR),
		unit.AC, unit.XR, unit.YR,
	}

	js.CopyBytesToJS(cpuStateJs, cpuState)
	js.CopyBytesToJS(memoryMapJs, unit.Memory[:])
}

func getCpuState(this js.Value, args []js.Value) any {
	return cpuStateJs
}

func getMemory(this js.Value, args []js.Value) any {
	return memoryMapJs
}

func stepCpu(this js.Value, args []js.Value) any {
	unit.Step()
	refreshJsState()
	return js.Undefined()
}

func registerCallbacks() {
	js.Global().Set("stepCpu", js.FuncOf(stepCpu))
	js.Global().Set("getMemory", js.FuncOf(getMemory))
	js.Global().Set("getCpuState", js.FuncOf(getCpuState))
}

func main() {
	unit.Reset()
	unit.Memory[0x0000] = 0x69
	unit.Memory[0x0001] = 0x69
	unit.Memory[0x0002] = 0x69
	unit.Memory[0x0003] = 0x69
	unit.Memory[0x0004] = 0x69
	refreshJsState()

	c := make(chan struct{}, 0)
	registerCallbacks()
	println("WASM Go Initialized")
	<-c
}
