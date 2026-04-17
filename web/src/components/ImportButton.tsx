import { useRef, useState } from 'react'
import { importSkills, type ImportResult } from '../api'

interface Props {
  onImported: () => void
}

export function ImportButton({ onImported }: Props) {
  const inputRef = useRef<HTMLInputElement>(null)
  const [loading, setLoading] = useState(false)
  const [result, setResult] = useState<ImportResult | null>(null)
  const [error, setError] = useState<string | null>(null)

  const handleFileChange = async (e: React.ChangeEvent<HTMLInputElement>) => {
    const file = e.target.files?.[0]
    if (!file) return

    setLoading(true)
    setResult(null)
    setError(null)

    try {
      const res = await importSkills(file)
      setResult(res)
      if ((res.imported?.length ?? 0) > 0) {
        onImported()
      }
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Import failed')
    } finally {
      setLoading(false)
      // Reset input so the same file can be re-selected
      if (inputRef.current) inputRef.current.value = ''
    }
  }

  const dismiss = () => { setResult(null); setError(null) }

  return (
    <div className="relative">
      <input
        ref={inputRef}
        type="file"
        accept=".md,.zip,.tar,.tar.gz,.tgz"
        className="hidden"
        aria-label="Import skills file"
        onChange={handleFileChange}
      />

      <button
        onClick={() => inputRef.current?.click()}
        disabled={loading}
        className="border border-gray-300 dark:border-gray-600 text-gray-700 dark:text-gray-300 text-sm font-medium px-4 py-2 rounded-md hover:bg-gray-50 dark:hover:bg-gray-700 transition-colors disabled:opacity-50 focus:outline-none focus:ring-2 focus:ring-purple-500 focus:ring-offset-2"
      >
        {loading ? 'Importing…' : '↑ Import'}
      </button>

      {/* Result toast */}
      {(result || error) && (
        <div
          className={`absolute right-0 top-full mt-2 w-72 rounded-lg shadow-lg border p-3 z-50 text-sm ${
            error
              ? 'bg-red-50 dark:bg-red-900/30 border-red-200 dark:border-red-700 text-red-700 dark:text-red-300'
              : 'bg-white dark:bg-gray-800 border-gray-200 dark:border-gray-700 text-gray-800 dark:text-gray-200'
          }`}
        >
          <div className="flex items-start justify-between gap-2">
            <div className="flex-1">
              {error && <p>{error}</p>}
              {result && (
                <>
                  {result.imported?.length > 0 && (
                    <p className="text-green-700 dark:text-green-400 font-medium">
                      ✓ Imported {result.imported.length} skill{result.imported.length !== 1 ? 's' : ''}
                    </p>
                  )}
                  {result.errors?.map((e, i) => (
                    <p key={i} className="text-red-600 dark:text-red-400 mt-1">{e}</p>
                  ))}
                  {result.imported?.length === 0 && !result.errors?.length && (
                    <p className="text-gray-500">No skills found in file.</p>
                  )}
                </>
              )}
            </div>
            <button
              onClick={dismiss}
              aria-label="Dismiss"
              className="text-gray-400 hover:text-gray-600 dark:hover:text-gray-200 shrink-0"
            >
              ✕
            </button>
          </div>
        </div>
      )}
    </div>
  )
}
