import { useState } from "react"
import RegisterView from "./RegisterView"
import MemoryView from "./MemoryView";
import CpuControl from "./CpuControl";
import { getParsedCpuState } from "../wasm/State";

function Cpu() {
    const [cpuState, setCpuState] = useState(getParsedCpuState())
    const [cpuMemory, setCpuMemory] = useState(getMemory())

    const updateCpuValues = () => {
        setCpuState(getParsedCpuState())
        setCpuMemory(getMemory())
    }

    return <>
        <RegisterView state={cpuState} />
        <CpuControl onStepClick={() => {
            stepCpu();
            updateCpuValues();
        }} />
        <MemoryView memory={cpuMemory} />
    </>
}

export default Cpu