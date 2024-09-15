import { useEffect, useState } from "react";
import { toHex } from "../util/converter";

interface CpuState {
    PC: number,
    SP: number
}

function getParsedCpuState(): CpuState {
    const memState = getCpuState();
    return {
        PC: (memState[0] << 8) | memState[1],
        SP: memState[2],
    }
}

function RegisterView(props: { rerenderKey: number }) {
    const [cpuState, setCpuState] = useState(getParsedCpuState());
    useEffect(() => {
        setCpuState(getParsedCpuState())
    }, [props.rerenderKey])

    return <>
        <p>PC: {toHex(cpuState.PC, 4)}</p>
        <p>SP: {toHex(cpuState.SP, 2)}</p>
    </>
}

export default RegisterView