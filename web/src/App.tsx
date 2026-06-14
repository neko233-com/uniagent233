import LeftPanel from './components/LeftPanel'
import CenterPanel from './components/CenterPanel'
import RightPanel from './components/RightPanel'

function App() {
  return (
    <div className="flex h-screen bg-gray-100">
      <LeftPanel />
      <CenterPanel />
      <RightPanel />
    </div>
  )
}

export default App
