import { useState, useEffect, useMemo } from 'react'
import { listSkills, deleteSkill, type SkillMeta } from '../api'
import { SkillCard } from './SkillCard'
import { FilterPanel } from './FilterPanel'
import { SkillDetail } from './SkillDetail'
import { SkillForm } from './SkillForm'
import { ExportAllButton } from './ExportAllButton'
import { ImportButton } from './ImportButton'

export function SkillList() {
  const [skills, setSkills] = useState<SkillMeta[]>([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<string | null>(null)

  // filters
  const [keyword, setKeyword] = useState('')
  const [category, setCategory] = useState('')
  const [selectedTags, setSelectedTags] = useState<string[]>([])

  // detail / form state
  const [selected, setSelected] = useState<SkillMeta | null>(null)
  const [showForm, setShowForm] = useState(false)
  const [editTarget, setEditTarget] = useState<SkillMeta | null>(null)

  // multi-select state
  const [selectMode, setSelectMode] = useState(false)
  const [checkedIds, setCheckedIds] = useState<Set<string>>(new Set())
  const [bulkDeleting, setBulkDeleting] = useState(false)
  const [confirmBulk, setConfirmBulk] = useState(false)

  const load = async () => {
    try {
      setLoading(true)
      setError(null)
      const data = await listSkills()
      setSkills(data ?? [])
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Failed to load skills')
    } finally {
      setLoading(false)
    }
  }

  useEffect(() => { load() }, [])

  const categories = useMemo(() => [...new Set(skills.map((s) => s.category))].sort(), [skills])
  const allTags = useMemo(() => [...new Set(skills.flatMap((s) => s.tags ?? []))].sort(), [skills])

  const filtered = useMemo(() => {
    const kw = keyword.toLowerCase().trim()
    return skills.filter((s) => {
      if (kw && !s.title.toLowerCase().includes(kw) && !s.description?.toLowerCase().includes(kw)) return false
      if (category && !s.category.startsWith(category)) return false
      if (selectedTags.length > 0 && !selectedTags.every((t) => s.tags?.includes(t))) return false
      return true
    })
  }, [skills, keyword, category, selectedTags])

  const handleTagToggle = (tag: string) => {
    setSelectedTags((prev) => prev.includes(tag) ? prev.filter((t) => t !== tag) : [...prev, tag])
  }

  const handleReset = () => { setKeyword(''); setCategory(''); setSelectedTags([]) }

  const handleEdit = (skill: SkillMeta) => {
    setSelected(null)
    setEditTarget(skill)
    setShowForm(true)
  }

  const handleFormClose = () => { setShowForm(false); setEditTarget(null) }
  const handleSaved = () => { handleFormClose(); load() }
  const handleDeleted = () => { setSelected(null); load() }

  // ── Multi-select helpers ──
  const exitSelectMode = () => { setSelectMode(false); setCheckedIds(new Set()); setConfirmBulk(false) }

  const handleSelect = (id: string, checked: boolean) => {
    setCheckedIds((prev) => {
      const next = new Set(prev)
      checked ? next.add(id) : next.delete(id)
      return next
    })
  }

  const handleSelectAll = () => {
    if (checkedIds.size === filtered.length) {
      setCheckedIds(new Set())
    } else {
      setCheckedIds(new Set(filtered.map((s) => s.id)))
    }
  }

  const handleBulkDelete = async () => {
    setBulkDeleting(true)
    await Promise.allSettled([...checkedIds].map((id) => deleteSkill(id)))
    setBulkDeleting(false)
    exitSelectMode()
    load()
  }

  const allChecked = filtered.length > 0 && checkedIds.size === filtered.length

  return (
    <div className="min-h-screen bg-gray-50 dark:bg-gray-900">
      {/* ── Header ── */}
      <header className="bg-white dark:bg-gray-800 border-b border-gray-200 dark:border-gray-700 px-6 py-4 flex items-center justify-between">
        <h1 className="text-xl font-semibold text-gray-900 dark:text-gray-100">Skills Repository</h1>
        <div className="flex items-center gap-2">
          <ImportButton onImported={load} />
          <ExportAllButton />
          <button
            onClick={() => {
              if (selectMode) {
                exitSelectMode()
              } else {
                setSelectMode(true)
                setSelected(null)
              }
            }}
            className={`text-sm font-medium px-4 py-2 rounded-md transition-colors focus:outline-none focus:ring-2 focus:ring-purple-500 focus:ring-offset-2 border ${
              selectMode
                ? 'border-gray-300 dark:border-gray-600 text-gray-700 dark:text-gray-300 hover:bg-gray-50 dark:hover:bg-gray-700'
                : 'border-gray-300 dark:border-gray-600 text-gray-700 dark:text-gray-300 hover:bg-gray-50 dark:hover:bg-gray-700'
            }`}
          >
            {selectMode ? 'Cancel' : 'Select'}
          </button>
          <button
            onClick={() => { setEditTarget(null); setShowForm(true) }}
            className="bg-purple-600 hover:bg-purple-700 text-white text-sm font-medium px-4 py-2 rounded-md transition-colors focus:outline-none focus:ring-2 focus:ring-purple-500 focus:ring-offset-2"
          >
            + Add Skill
          </button>
        </div>
      </header>

      {/* ── Bulk-delete action bar ── */}
      {selectMode && (
        <div className="bg-purple-50 dark:bg-purple-900/20 border-b border-purple-200 dark:border-purple-700 px-6 py-2 flex items-center gap-4">
          <label className="flex items-center gap-2 text-sm text-gray-700 dark:text-gray-300 cursor-pointer select-none">
            <input
              type="checkbox"
              checked={allChecked}
              onChange={handleSelectAll}
              className="w-4 h-4 rounded border-gray-300 text-purple-600 focus:ring-purple-500"
            />
            {checkedIds.size > 0 ? `${checkedIds.size} selected` : 'Select all'}
          </label>

          {checkedIds.size > 0 && (
            confirmBulk ? (
              <div className="flex items-center gap-2 ml-auto">
                <span className="text-sm text-gray-700 dark:text-gray-300">
                  Delete {checkedIds.size} skill{checkedIds.size !== 1 ? 's' : ''}?
                </span>
                <button
                  onClick={handleBulkDelete}
                  disabled={bulkDeleting}
                  className="bg-red-600 hover:bg-red-700 disabled:opacity-50 text-white text-sm font-medium px-3 py-1 rounded-md transition-colors"
                >
                  {bulkDeleting ? 'Deleting…' : 'Confirm'}
                </button>
                <button
                  onClick={() => setConfirmBulk(false)}
                  className="border border-gray-300 dark:border-gray-600 text-gray-700 dark:text-gray-300 text-sm font-medium px-3 py-1 rounded-md hover:bg-gray-50 dark:hover:bg-gray-700 transition-colors"
                >
                  Cancel
                </button>
              </div>
            ) : (
              <button
                onClick={() => setConfirmBulk(true)}
                className="ml-auto border border-red-300 dark:border-red-700 text-red-600 dark:text-red-400 text-sm font-medium px-3 py-1 rounded-md hover:bg-red-50 dark:hover:bg-red-900/20 transition-colors"
              >
                Delete selected ({checkedIds.size})
              </button>
            )
          )}
        </div>
      )}

      <div className="flex gap-6 p-6 max-w-7xl mx-auto">
        <FilterPanel
          keyword={keyword}
          onKeywordChange={setKeyword}
          category={category}
          onCategoryChange={setCategory}
          categories={categories}
          allTags={allTags}
          selectedTags={selectedTags}
          onTagToggle={handleTagToggle}
          onReset={handleReset}
        />

        <main className="flex-1 min-w-0">
          {loading && (
            <div className="flex items-center justify-center py-20 text-gray-400">
              <span className="animate-spin mr-2">⟳</span> Loading…
            </div>
          )}

          {error && (
            <div className="bg-red-50 dark:bg-red-900/20 border border-red-200 dark:border-red-800 rounded-lg p-4 text-red-700 dark:text-red-400 text-sm">
              {error}
            </div>
          )}

          {!loading && !error && filtered.length === 0 && (
            <div className="flex flex-col items-center justify-center py-20 text-gray-400 gap-3">
              <span className="text-4xl">🔍</span>
              <p className="text-base">
                {skills.length === 0 ? 'No skills yet. Add your first skill!' : 'No skills match your filters.'}
              </p>
              {skills.length > 0 && (
                <button onClick={handleReset} className="text-sm text-purple-600 dark:text-purple-400 hover:underline">
                  Clear filters
                </button>
              )}
            </div>
          )}

          {!loading && !error && filtered.length > 0 && (
            <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-4">
              {filtered.map((skill) => (
                <SkillCard
                  key={skill.id}
                  skill={skill}
                  onClick={setSelected}
                  selectable={selectMode}
                  selected={checkedIds.has(skill.id)}
                  onSelect={handleSelect}
                />
              ))}
            </div>
          )}
        </main>
      </div>

      {selected && !selectMode && (
        <SkillDetail
          skill={selected}
          onClose={() => setSelected(null)}
          onEdit={handleEdit}
          onDeleted={handleDeleted}
        />
      )}

      {showForm && (
        <SkillForm
          initial={editTarget}
          onClose={handleFormClose}
          onSaved={handleSaved}
        />
      )}
    </div>
  )
}
