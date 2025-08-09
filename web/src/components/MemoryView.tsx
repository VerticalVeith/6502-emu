import { toHex } from "../util/converter";

const rowIndexArray = Array(0xF).fill(undefined)



function row(memoryMap: Uint8Array, row: number) {
    const offset = row * 0xF;
    const mapped = Array.from(memoryMap.slice(offset, offset + 0xF)).map(x => toHex(x, 2))
    return <p>{mapped.join(" ")}</p>
}

function MemoryView(props: { memory: Uint8Array }) {
    return rowIndexArray.map((_, i) => row(props.memory, i))
}

export default MemoryView