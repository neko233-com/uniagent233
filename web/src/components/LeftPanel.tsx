import { useState, useEffect } from 'react'

interface Project {
  id: number
  name: string
  description: string
  path: string
  mode: string
}

const LeftPanel: React.FC = () => {
  const [projects, setProjects] = useState<Project[]>([])
  const [selectedProject, setSelectedProject] = useState<number | null>(null)

  useEffect(() => {
    let cancelled = false
    fetch('/api/projects')
      .then((res) => res.json())
      .then((data) => {
        if (!cancelled) setProjects(data || [])
      })
      .catch((error) => console.error('Failed to fetch projects:', error))
    return () => { cancelled = true }
  }, [])

  return (
    <div className="w-64 bg-white border-r border-gray-200 flex flex-col">
      <div className="p-4 border-b border-gray-200">
        <h2 className="text-lg font-semibold">Projects</h2>
        <button className="mt-2 w-full bg-blue-500 text-white py-2 px-4 rounded hover:bg-blue-600">
          New Project
        </button>
      </div>
      <div className="flex-1 overflow-y-auto">
        {projects.map((project) => (
          <div
            key={project.id}
            className={`p-4 cursor-pointer hover:bg-gray-100 ${
              selectedProject === project.id ? 'bg-blue-50 border-l-4 border-blue-500' : ''
            }`}
            onClick={() => setSelectedProject(project.id)}
          >
            <h3 className="font-medium">{project.name}</h3>
            <p className="text-sm text-gray-500 mt-1">{project.description}</p>
            <p className="text-xs text-gray-400 mt-1">Mode: {project.mode}</p>
          </div>
        ))}
      </div>
    </div>
  )
}

export default LeftPanel
