import { useRef, useEffect } from 'react'

const AnimationCanvas: React.FC = () => {
  const canvasRef = useRef<HTMLCanvasElement>(null)

  useEffect(() => {
    const canvas = canvasRef.current
    if (!canvas) return

    const ctx = canvas.getContext('2d')
    if (!ctx) return

    canvas.width = canvas.offsetWidth
    canvas.height = canvas.offsetHeight

    const draw = () => {
      ctx.clearRect(0, 0, canvas.width, canvas.height)

      ctx.fillStyle = '#f0f0f0'
      ctx.fillRect(0, 0, canvas.width, canvas.height)

      ctx.fillStyle = '#4CAF50'
      ctx.beginPath()
      ctx.arc(100, 100, 20, 0, Math.PI * 2)
      ctx.fill()

      ctx.fillStyle = '#333'
      ctx.font = '14px Arial'
      ctx.fillText('Agent Animation', 50, 50)

      requestAnimationFrame(draw)
    }

    draw()
  }, [])

  return (
    <div className="w-full h-full">
      <canvas
        ref={canvasRef}
        className="w-full h-full"
      />
    </div>
  )
}

export default AnimationCanvas
