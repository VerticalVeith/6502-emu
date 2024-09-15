import { toHex } from "../util/converter";
import { CpuState } from "../wasm/State";

function RegisterView(props: { state: CpuState }) {
    return <>
        <p>PC: {toHex(props.state.PC, 4)}</p>
        <p>SP: {toHex(props.state.SP, 2)}</p>
        <p>SR: {toHex(props.state.SR.data, 2)}</p>
        <p>Negative: {props.state.SR.hasNegative() ? 1 : 0} Overflow: {props.state.SR.hasOverflow() ? 1 : 0} Constant: {props.state.SR.hasConstant() ? 1 : 0} Break: {props.state.SR.hasBreak() ? 1 : 0} Decimal: {props.state.SR.hasDecimal() ? 1 : 0} Interrupt: {props.state.SR.hasInterrupt() ? 1 : 0} Zero: {props.state.SR.hasZero() ? 1 : 0} Carry: {props.state.SR.hasCarry() ? 1 : 0}</p>
        <p>AC: {toHex(props.state.AC, 2)}</p>
        <p>XR: {toHex(props.state.XR, 2)}</p>
        <p>YR: {toHex(props.state.YR, 2)}</p>
    </>
}

export default RegisterView
