const ReviewPanel: React.FC = () => {
  return (
    <div className="p-4">
      <h3 className="text-lg font-semibold mb-4">Review Panel</h3>
      <div className="space-y-4">
        <div className="bg-gray-50 p-4 rounded-lg">
          <h4 className="font-medium">Task Review</h4>
          <p className="text-sm text-gray-600 mt-2">
            Review and approve agent actions here.
          </p>
        </div>
      </div>
    </div>
  )
}

export default ReviewPanel
