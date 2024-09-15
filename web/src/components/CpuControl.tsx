function CpuControl(props: { onClick: () => void }) {
    return <button onClick={() => {
        stepCpu();
        props.onClick?.();
    }}>Step</button>
}

export default CpuControl