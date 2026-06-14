import { useState } from 'react'
import AnimationCanvas from './AnimationCanvas'
import ReviewPanel from './ReviewPanel'

const RightPanel: React.FC = () => {
  const [activeTab, setActiveTab] = useState<'animation' | 'review'>('animation')

  return (
    <div className="w-96 bg-white border-l border-gray-200 flex flex-col">
      <div className="flex border-b border-gray-200">
        <button
          className={`flex-1 py-2 px-4 ${
            activeTab === 'animation'
              ? 'bg-blue-500 text-white'
              : 'bg-gray-100 text-gray-700'
          }`}
          onClick={() => setActiveTab('animation')}
        >
          Animation
        </button>
        <button
          className={`flex-1 py-2 px-4 ${
            activeTab === 'review'
              ? 'bg-blue-500 text-white'
              : 'bg-gray-100 text-gray-700'
          }`}
          onClick={() => setActiveTab('review')}
        >
          Review
        </button>
      </div>
      <div className="flex-1">
        {activeTab === 'animation' ? <AnimationCanvas /> : <ReviewPanel />}
      </div>
    </div>
  )
}

export default RightPanel
