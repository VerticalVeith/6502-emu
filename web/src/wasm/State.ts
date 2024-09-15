export function getParsedCpuState(): CpuState {
    const memState = getCpuState();
    return {
        PC: (memState[0] << 8) | memState[1],
        SP: memState[2],
        SR: new StatusRegister(memState[3]),
        AC: memState[4],
        XR: memState[5],
        YR: memState[6],
    }
}

export interface CpuState {
    readonly PC: number,
    readonly SP: number,
    readonly SR: StatusRegister,
    readonly AC: number,
    readonly XR: number,
    readonly YR: number,
}

export class StatusRegister {
    data: number;

    constructor(data: number) {
        this.data = data;
    }

    hasNegative() {
        return (this.data & (1 << 7)) != 0;
    }

    hasOverflow() {
        return (this.data & (1 << 6)) != 0;
    }

    hasConstant() {
        return (this.data & (1 << 5)) != 0;
    }

    hasBreak() {
        return (this.data & (1 << 4)) != 0;
    }

    hasDecimal() {
        return (this.data & (1 << 3)) != 0;
    }

    hasInterrupt() {
        return (this.data & (1 << 2)) != 0;
    }

    hasZero() {
        return (this.data & (1 << 1)) != 0;
    }

    hasCarry() {
        return (this.data & (1 << 0)) != 0;
    }
}