
export function toHex(num: number, len: number): string {
    const filler = '0'.repeat(len) + num.toString(16).toUpperCase()
    return filler.substring(filler.length - len)
}