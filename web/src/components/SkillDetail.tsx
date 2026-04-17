import { useState } from 'react'
import { deleteSkill, triggerDownload, exportSkillUrl, getShareLink, type SkillMeta } from '../api'

interface Props {
  skill: SkillMeta
  onClose: () => void
  onEdit: (skill: SkillMeta) => void
  onDeleted: () => void
}

const STARS = [1, 2, 3, 4, 5]

/** Build a tree from flat file paths like ["src/foo.md", "README.md"] */
type FileTree = { [key: string]: FileTree | null }

function buildTree(files: string[]): FileTree {
  const tree: FileTree = {}
  for (const f of files) {
    const parts = f.replace(/\\/g, '/').split('/')
    let node = tree
    for (let i = 0; i < parts.length; i++) {
      const part = parts[i]
      if (i === parts.length - 1) {
        node[part] = null // leaf
      } else {
        if (!node[part]) node[part] = {}
        node = node[part] as FileTree
      }
    }
  }
  return tree
}

function FileTreeNode({ name, node, depth }: { name: string; node: FileTree | null; depth: number }) {
  const [open, setOpen] = useState(true)
  const isDir = node !== null
  const indent = depth * 12

  if (!isDir) {
    return (
      <li style={{ paddingLeft: indent }} className="flex items-center gap-1 py-0.5">
        <span className="text-gray-400 text-xs">📄</span>
        <span className="font-mono text-xs text-gray-600 dark:text-gray-400">{name}</span>
      </li>
    )
  }

  return (
    <li style={{ paddingLeft: indent }}>
      <button
        onClick={() => setOpen((o) => !o)}
        className="flex items-center gap-1 py-0.5 text-left w-full hover:text-purple-600 dark:hover:text-purple-400"
      >
        <span className="text-xs">{open ? '▾' : '▸'}</span>
        <span className="text-xs">📁</span>
        <span className="font-mono text-xs text-gray-700 dark:text-gray-300 font-medium">{name}</span>
      </button>
      {open && (
        <ul>
          {Object.entries(node).map(([k, v]) => (
            <FileTreeNode key={k} name={k} node={v} depth={0} />
          ))}
        </ul>
      )}
    </li>
  )
}

function FileTree({ files }: { files: string[] }) {
  const tree = buildTree(files)
  return (
    <ul className="space-y-0.5">
      {Object.entries(tree).map(([k, v]) => (
        <FileTreeNode key={k} name={k} node={v} depth={0} />
      ))}
    </ul>
  )
}

export function SkillDetail({ skill, onClose, onEdit, onDeleted }: Props) {
  const [confirmDelete, setConfirmDelete] = useState(false)
  const [deleting, setDeleting] = useState(false)
  const [exporting, setExporting] = useState(false)
  const [deleteError, setDeleteError] = useState<string | null>(null)
  const [shareUrl, setShareUrl] = useState<string | null>(null)
  const [sharing, setSharing] = useState(false)
  const [copied, setCopied] = useState(false)

  const handleDelete = async () => {
    try {
      setDeleting(true)
      setDeleteError(null)
      await deleteSkill(skill.id)
      onDeleted()
    } catch (e) {
      setDeleteError(e instanceof Error ? e.message : 'Delete failed')
      setDeleting(false)
    }
  }

  const handleExport = async () => {
    try {
      setExporting(true)
      await triggerDownload(exportSkillUrl(skill.id), `${skill.id}.zip`)
    } catch {
      // ignore
    } finally {
      setExporting(false)
    }
  }

  const handleShare = async () => {
    try {
      setSharing(true)
      const { url } = await getShareLink(skill.id)
      setShareUrl(url)
    } catch {
      // ignore
    } finally {
      setSharing(false)
    }
  }

  const handleCopy = () => {
    if (!shareUrl) return
    navigator.clipboard.writeText(shareUrl).then(() => {
      setCopied(true)
      setTimeout(() => setCopied(false), 2000)
    })
  }

  return (
    <>
      <div className="fixed inset-0 bg-black/40 z-40" onClick={onClose} aria-hidden="true" />

      <aside
        role="dialog"
        aria-modal="true"
        aria-label={`Skill details: ${skill.title}`}
        className="fixed inset-y-0 right-0 w-full max-w-lg bg-white dark:bg-gray-800 shadow-xl z-50 flex flex-col"
      >
        {/* ── Header with title + action buttons ── */}
        <div className="flex flex-col gap-3 p-4 border-b border-gray-200 dark:border-gray-700">
          <div className="flex items-start justify-between gap-3">
            <div className="min-w-0">
              <h2 className="text-lg font-semibold text-gray-900 dark:text-gray-100 break-words leading-tight">
                {skill.title}
              </h2>
              <span className="inline-block mt-1 text-xs bg-purple-100 dark:bg-purple-900 text-purple-700 dark:text-purple-300 px-2 py-0.5 rounded-full">
                {skill.category}
              </span>
            </div>
            <button
              onClick={onClose}
              aria-label="Close"
              className="shrink-0 text-gray-400 hover:text-gray-600 dark:hover:text-gray-200 text-xl leading-none focus:outline-none focus:ring-2 focus:ring-purple-500 rounded"
            >
              ✕
            </button>
          </div>

          {/* Action buttons — always visible at top */}
          {confirmDelete ? (
            <div className="flex flex-col gap-2">
              <p className="text-sm text-gray-700 dark:text-gray-300">
                Delete <strong>{skill.title}</strong>? This cannot be undone.
              </p>
              {deleteError && <p className="text-xs text-red-600 dark:text-red-400">{deleteError}</p>}
              <div className="flex gap-2">
                <button
                  onClick={handleDelete}
                  disabled={deleting}
                  className="flex-1 bg-red-600 hover:bg-red-700 disabled:opacity-50 text-white text-sm font-medium px-3 py-1.5 rounded-md transition-colors"
                >
                  {deleting ? 'Deleting…' : 'Yes, delete'}
                </button>
                <button
                  onClick={() => setConfirmDelete(false)}
                  disabled={deleting}
                  className="flex-1 border border-gray-300 dark:border-gray-600 text-gray-700 dark:text-gray-300 text-sm font-medium px-3 py-1.5 rounded-md hover:bg-gray-50 dark:hover:bg-gray-700 transition-colors"
                >
                  Cancel
                </button>
              </div>
            </div>
          ) : (
            <>
            <div className="flex gap-2">
              <button
                onClick={() => onEdit(skill)}
                className="flex-1 border border-gray-300 dark:border-gray-600 text-gray-700 dark:text-gray-300 text-sm font-medium px-3 py-1.5 rounded-md hover:bg-gray-50 dark:hover:bg-gray-700 transition-colors"
              >
                Edit
              </button>
              <button
                onClick={handleExport}
                disabled={exporting}
                className="flex-1 border border-purple-300 dark:border-purple-600 text-purple-700 dark:text-purple-300 text-sm font-medium px-3 py-1.5 rounded-md hover:bg-purple-50 dark:hover:bg-purple-900/20 disabled:opacity-50 transition-colors"
              >
                {exporting ? 'Exporting…' : 'Export'}
              </button>
              <button
                onClick={handleShare}
                disabled={sharing}
                className="flex-1 border border-green-300 dark:border-green-600 text-green-700 dark:text-green-300 text-sm font-medium px-3 py-1.5 rounded-md hover:bg-green-50 dark:hover:bg-green-900/20 disabled:opacity-50 transition-colors"
              >
                {sharing ? '获取中…' : '分享'}
              </button>
              <button
                onClick={() => setConfirmDelete(true)}
                className="flex-1 border border-red-300 dark:border-red-700 text-red-600 dark:text-red-400 text-sm font-medium px-3 py-1.5 rounded-md hover:bg-red-50 dark:hover:bg-red-900/20 transition-colors"
              >
                Delete
              </button>
            </div>

            {/* Share link panel */}
            {shareUrl && (
              <div className="mt-2 p-3 bg-green-50 dark:bg-green-900/20 border border-green-200 dark:border-green-700 rounded-md">
                <p className="text-xs text-green-700 dark:text-green-300 mb-1.5 font-medium">局域网下载链接（同网络设备可访问）</p>
                <div className="flex items-center gap-2">
                  <input
                    readOnly
                    value={shareUrl}
                    className="flex-1 text-xs font-mono bg-white dark:bg-gray-800 border border-green-200 dark:border-green-700 rounded px-2 py-1 text-gray-700 dark:text-gray-300 truncate"
                    onFocus={(e) => e.target.select()}
                  />
                  <button
                    onClick={handleCopy}
                    className="shrink-0 text-xs px-2 py-1 bg-green-600 hover:bg-green-700 text-white rounded transition-colors"
                  >
                    {copied ? '已复制' : '复制'}
                  </button>
                  <button
                    onClick={() => setShareUrl(null)}
                    className="shrink-0 text-gray-400 hover:text-gray-600 dark:hover:text-gray-200 text-sm leading-none"
                    aria-label="Close share panel"
                  >
                    ✕
                  </button>
                </div>
              </div>
            )}
            </>
          )}
        </div>

        {/* ── Scrollable body ── */}
        <div className="flex-1 overflow-y-auto p-5 flex flex-col gap-5">
          {/* Rating */}
          <div>
            <p className="text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wide mb-1">Rating</p>
            <div className="flex" aria-label={`${skill.rating} out of 5 stars`}>
              {STARS.map((s) => (
                <span key={s} className={`text-lg ${s <= skill.rating ? 'text-yellow-400' : 'text-gray-300 dark:text-gray-600'}`}>★</span>
              ))}
            </div>
          </div>

          {/* Description */}
          {skill.description && (
            <div>
              <p className="text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wide mb-1">Description</p>
              <p className="text-sm text-gray-700 dark:text-gray-300 whitespace-pre-wrap">{skill.description}</p>
            </div>
          )}

          {/* Tags */}
          {skill.tags?.length > 0 && (
            <div>
              <p className="text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wide mb-2">Tags</p>
              <div className="flex flex-wrap gap-1.5">
                {skill.tags.map((tag) => (
                  <span key={tag} className="text-xs bg-gray-100 dark:bg-gray-700 text-gray-600 dark:text-gray-300 px-2 py-0.5 rounded">{tag}</span>
                ))}
              </div>
            </div>
          )}

          {/* Compatibility */}
          {skill.compatibility?.length > 0 && (
            <div>
              <p className="text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wide mb-2">Compatibility</p>
              <div className="flex flex-wrap gap-1.5">
                {skill.compatibility.map((c) => (
                  <span key={c} className="text-xs bg-blue-50 dark:bg-blue-900/30 text-blue-700 dark:text-blue-300 px-2 py-0.5 rounded border border-blue-200 dark:border-blue-700">{c}</span>
                ))}
              </div>
            </div>
          )}

          {/* Meta */}
          <div className="grid grid-cols-2 gap-3 text-sm">
            <div>
              <p className="text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wide mb-0.5">Version</p>
              <p className="text-gray-700 dark:text-gray-300">{skill.version || '—'}</p>
            </div>
            <div>
              <p className="text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wide mb-0.5">Usage count</p>
              <p className="text-gray-700 dark:text-gray-300">{skill.usageCount ?? 0}</p>
            </div>
          </div>

          {/* Files — tree view */}
          {skill.files?.length > 0 && (
            <div>
              <p className="text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wide mb-2">
                Files ({skill.files.length})
              </p>
              <div className="bg-gray-50 dark:bg-gray-900 rounded-md p-3 border border-gray-200 dark:border-gray-700">
                <FileTree files={skill.files} />
              </div>
            </div>
          )}
        </div>
      </aside>
    </>
  )
}
