interface Props {
  keyword: string
  onKeywordChange: (v: string) => void
  category: string
  onCategoryChange: (v: string) => void
  categories: string[]
  allTags: string[]
  selectedTags: string[]
  onTagToggle: (tag: string) => void
  onReset: () => void
}

export function FilterPanel({
  keyword,
  onKeywordChange,
  category,
  onCategoryChange,
  categories,
  allTags,
  selectedTags,
  onTagToggle,
  onReset,
}: Props) {
  const hasFilters = keyword || category || selectedTags.length > 0

  return (
    <aside className="w-64 shrink-0 flex flex-col gap-5">
      <div>
        <label htmlFor="keyword-input" className="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-1">
          Search
        </label>
        <input
          id="keyword-input"
          type="search"
          value={keyword}
          onChange={(e) => onKeywordChange(e.target.value)}
          placeholder="Search skills…"
          className="w-full border border-gray-300 dark:border-gray-600 rounded-md px-3 py-2 text-sm bg-white dark:bg-gray-800 text-gray-900 dark:text-gray-100 placeholder-gray-400 focus:outline-none focus:ring-2 focus:ring-purple-500"
        />
      </div>

      <div>
        <label htmlFor="category-select" className="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-1">
          Category
        </label>
        <select
          id="category-select"
          value={category}
          onChange={(e) => onCategoryChange(e.target.value)}
          className="w-full border border-gray-300 dark:border-gray-600 rounded-md px-3 py-2 text-sm bg-white dark:bg-gray-800 text-gray-900 dark:text-gray-100 focus:outline-none focus:ring-2 focus:ring-purple-500"
        >
          <option value="">All categories</option>
          {categories.map((c) => (
            <option key={c} value={c}>
              {c}
            </option>
          ))}
        </select>
      </div>

      {allTags.length > 0 && (
        <div>
          <p className="text-sm font-medium text-gray-700 dark:text-gray-300 mb-2">Tags</p>
          <div className="flex flex-wrap gap-1.5">
            {allTags.map((tag) => {
              const active = selectedTags.includes(tag)
              return (
                <button
                  key={tag}
                  onClick={() => onTagToggle(tag)}
                  aria-pressed={active}
                  className={`text-xs px-2 py-1 rounded-full border transition-colors ${
                    active
                      ? 'bg-purple-600 border-purple-600 text-white'
                      : 'bg-white dark:bg-gray-800 border-gray-300 dark:border-gray-600 text-gray-600 dark:text-gray-300 hover:border-purple-400'
                  }`}
                >
                  {tag}
                </button>
              )
            })}
          </div>
        </div>
      )}

      {hasFilters && (
        <button
          onClick={onReset}
          className="text-sm text-purple-600 dark:text-purple-400 hover:underline text-left"
        >
          Clear filters
        </button>
      )}
    </aside>
  )
}
