declare function getMemory(): Uint8Array;
declare function getCpuState(): Uint8Array;
declare function stepCpu();

declare class Go{
    importObject: WebAssembly.Imports
    run(instanc: WebAssembly.Instance); 
};