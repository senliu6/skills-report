import type { SkillMeta } from '../api'

interface Props {
  skill: SkillMeta
  onClick: (skill: SkillMeta) => void
  selectable?: boolean
  selected?: boolean
  onSelect?: (id: string, checked: boolean) => void
}

const STARS = [1, 2, 3, 4, 5]

export function SkillCard({ skill, onClick, selectable, selected, onSelect }: Props) {
  return (
    <div className="relative group">
      {/* Checkbox — visible in select mode or on hover */}
      {selectable && (
        <label
          className="absolute top-2 left-2 z-10 cursor-pointer"
          onClick={(e) => e.stopPropagation()}
          aria-label={`Select ${skill.title}`}
        >
          <input
            type="checkbox"
            checked={selected ?? false}
            onChange={(e) => onSelect?.(skill.id, e.target.checked)}
            className="w-4 h-4 rounded border-gray-300 text-purple-600 focus:ring-purple-500 cursor-pointer"
          />
        </label>
      )}

      <button
        className={`w-full text-left bg-white dark:bg-gray-800 border rounded-lg p-4 transition-all cursor-pointer focus:outline-none focus:ring-2 focus:ring-purple-500 ${
          selected
            ? 'border-purple-400 dark:border-purple-500 ring-1 ring-purple-400 dark:ring-purple-500'
            : 'border-gray-200 dark:border-gray-700 hover:shadow-md hover:border-purple-400 dark:hover:border-purple-500'
        } ${selectable ? 'pl-8' : ''}`}
        onClick={() => {
          if (selectable) {
            onSelect?.(skill.id, !selected)
          } else {
            onClick(skill)
          }
        }}
        aria-label={`View details for ${skill.title}`}
        aria-pressed={selectable ? selected : undefined}
      >
        <div className="flex items-start justify-between gap-2 mb-2">
          <h3 className="font-semibold text-gray-900 dark:text-gray-100 text-base leading-tight">
            {skill.title}
          </h3>
          <span className="shrink-0 text-xs bg-purple-100 dark:bg-purple-900 text-purple-700 dark:text-purple-300 px-2 py-0.5 rounded-full">
            {skill.category}
          </span>
        </div>

        {skill.description && (
          <p className="text-sm text-gray-500 dark:text-gray-400 mb-3 line-clamp-2">
            {skill.description}
          </p>
        )}

        <div className="flex items-center justify-between gap-2">
          <div className="flex flex-wrap gap-1">
            {skill.tags?.map((tag) => (
              <span key={tag} className="text-xs bg-gray-100 dark:bg-gray-700 text-gray-600 dark:text-gray-300 px-2 py-0.5 rounded">
                {tag}
              </span>
            ))}
          </div>
          <div className="flex shrink-0" aria-label={`Rating: ${skill.rating} out of 5`}>
            {STARS.map((s) => (
              <span key={s} className={s <= skill.rating ? 'text-yellow-400' : 'text-gray-300 dark:text-gray-600'}>★</span>
            ))}
          </div>
        </div>
      </button>
    </div>
  )
}
