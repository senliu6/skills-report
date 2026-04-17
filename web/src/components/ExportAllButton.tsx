import { useState } from 'react'
import { triggerDownload, exportAllUrl } from '../api'

export function ExportAllButton() {
  const [exporting, setExporting] = useState(false)

  const handleExport = async () => {
    try {
      setExporting(true)
      await triggerDownload(exportAllUrl(), 'skills-export.zip')
    } catch {
      // silently ignore
    } finally {
      setExporting(false)
    }
  }

  return (
    <button
      onClick={handleExport}
      disabled={exporting}
      aria-label="Export all skills"
      className="border border-purple-300 dark:border-purple-600 text-purple-700 dark:text-purple-300 text-sm font-medium px-4 py-2 rounded-md hover:bg-purple-50 dark:hover:bg-purple-900/20 disabled:opacity-50 transition-colors focus:outline-none focus:ring-2 focus:ring-purple-500 focus:ring-offset-2"
    >
      {exporting ? (
        <span className="flex items-center gap-1.5">
          <span className="animate-spin inline-block">⟳</span> Exporting…
        </span>
      ) : (
        'Export All'
      )}
    </button>
  )
}
