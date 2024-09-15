import MemoryView from './components/MemoryView'
import './App.css'
import RegisterView from './components/RegisterView'
import CpuControl from './components/CpuControl'
import { useReducer } from 'react';

function App() {
  const [rerenderKey, forceUpdate] = useReducer(x => x + 1, 0);
  return (
    <>
      <RegisterView rerenderKey={rerenderKey}/>
      <CpuControl onClick={forceUpdate}/>
      <MemoryView />
    </>
  )
}

export default App
