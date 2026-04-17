import { useState } from 'react'
import { createSkill, updateSkill, type SkillMeta, type SkillInput } from '../api'

interface Props {
  initial: SkillMeta | null
  onClose: () => void
  onSaved: () => void
}

interface FormState {
  title: string
  category: string
  description: string
  tags: string          // comma-separated
  compatibility: string // comma-separated
  rating: number
}

interface FormErrors {
  title?: string
  category?: string
  description?: string
}

function toFormState(skill: SkillMeta | null): FormState {
  if (!skill) {
    return { title: '', category: '', description: '', tags: '', compatibility: '', rating: 3 }
  }
  return {
    title: skill.title,
    category: skill.category,
    description: skill.description ?? '',
    tags: (skill.tags ?? []).join(', '),
    compatibility: (skill.compatibility ?? []).join(', '),
    rating: skill.rating ?? 3,
  }
}

function validate(form: FormState): FormErrors {
  const errors: FormErrors = {}
  if (!form.title.trim()) errors.title = 'Title is required'
  if (!form.category.trim()) errors.category = 'Category is required'
  if (!form.description.trim()) errors.description = 'Description is required'
  return errors
}

function splitCSV(s: string): string[] {
  return s.split(',').map((t) => t.trim()).filter(Boolean)
}

const STARS = [1, 2, 3, 4, 5]

export function SkillForm({ initial, onClose, onSaved }: Props) {
  const isEdit = initial !== null
  const [form, setForm] = useState<FormState>(() => toFormState(initial))
  const [errors, setErrors] = useState<FormErrors>({})
  const [submitting, setSubmitting] = useState(false)
  const [apiError, setApiError] = useState<string | null>(null)

  const set = (field: keyof FormState) => (
    e: React.ChangeEvent<HTMLInputElement | HTMLTextAreaElement | HTMLSelectElement>,
  ) => setForm((prev) => ({ ...prev, [field]: e.target.value }))

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault()
    const errs = validate(form)
    if (Object.keys(errs).length > 0) {
      setErrors(errs)
      return
    }
    setErrors({})
    setApiError(null)

    const payload: SkillInput = {
      title: form.title.trim(),
      category: form.category.trim(),
      description: form.description.trim(),
      tags: splitCSV(form.tags),
      compatibility: splitCSV(form.compatibility),
      rating: form.rating,
    }

    try {
      setSubmitting(true)
      if (isEdit) {
        await updateSkill(initial.id, payload)
      } else {
        await createSkill(payload)
      }
      onSaved()
    } catch (err) {
      setApiError(err instanceof Error ? err.message : 'Save failed')
    } finally {
      setSubmitting(false)
    }
  }

  return (
    <>
      {/* Backdrop */}
      <div className="fixed inset-0 bg-black/40 z-40" onClick={onClose} aria-hidden="true" />

      {/* Modal */}
      <div
        role="dialog"
        aria-modal="true"
        aria-label={isEdit ? 'Edit skill' : 'Add skill'}
        className="fixed inset-0 z-50 flex items-center justify-center p-4"
      >
        <div className="bg-white dark:bg-gray-800 rounded-xl shadow-2xl w-full max-w-lg max-h-[90vh] flex flex-col overflow-hidden">
          {/* Header */}
          <div className="flex items-center justify-between px-6 py-4 border-b border-gray-200 dark:border-gray-700">
            <h2 className="text-lg font-semibold text-gray-900 dark:text-gray-100">
              {isEdit ? 'Edit Skill' : 'Add Skill'}
            </h2>
            <button
              onClick={onClose}
              aria-label="Close"
              className="text-gray-400 hover:text-gray-600 dark:hover:text-gray-200 text-xl leading-none focus:outline-none focus:ring-2 focus:ring-purple-500 rounded"
            >
              ✕
            </button>
          </div>

          {/* Form */}
          <form onSubmit={handleSubmit} noValidate className="flex-1 overflow-y-auto px-6 py-5 flex flex-col gap-4">
            {/* Title */}
            <div>
              <label htmlFor="form-title" className="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-1">
                Title <span className="text-red-500">*</span>
              </label>
              <input
                id="form-title"
                type="text"
                value={form.title}
                onChange={set('title')}
                aria-invalid={!!errors.title}
                aria-describedby={errors.title ? 'form-title-error' : undefined}
                className={`w-full border rounded-md px-3 py-2 text-sm bg-white dark:bg-gray-700 text-gray-900 dark:text-gray-100 focus:outline-none focus:ring-2 focus:ring-purple-500 ${
                  errors.title ? 'border-red-400' : 'border-gray-300 dark:border-gray-600'
                }`}
              />
              {errors.title && (
                <p id="form-title-error" className="mt-1 text-xs text-red-600 dark:text-red-400">{errors.title}</p>
              )}
            </div>

            {/* Category */}
            <div>
              <label htmlFor="form-category" className="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-1">
                Category <span className="text-red-500">*</span>
              </label>
              <input
                id="form-category"
                type="text"
                value={form.category}
                onChange={set('category')}
                placeholder="e.g. frontend/react"
                aria-invalid={!!errors.category}
                aria-describedby={errors.category ? 'form-category-error' : undefined}
                className={`w-full border rounded-md px-3 py-2 text-sm bg-white dark:bg-gray-700 text-gray-900 dark:text-gray-100 focus:outline-none focus:ring-2 focus:ring-purple-500 ${
                  errors.category ? 'border-red-400' : 'border-gray-300 dark:border-gray-600'
                }`}
              />
              {errors.category && (
                <p id="form-category-error" className="mt-1 text-xs text-red-600 dark:text-red-400">{errors.category}</p>
              )}
            </div>

            {/* Description */}
            <div>
              <label htmlFor="form-description" className="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-1">
                Description <span className="text-red-500">*</span>
              </label>
              <textarea
                id="form-description"
                rows={3}
                value={form.description}
                onChange={set('description')}
                aria-invalid={!!errors.description}
                aria-describedby={errors.description ? 'form-description-error' : undefined}
                className={`w-full border rounded-md px-3 py-2 text-sm bg-white dark:bg-gray-700 text-gray-900 dark:text-gray-100 focus:outline-none focus:ring-2 focus:ring-purple-500 resize-none ${
                  errors.description ? 'border-red-400' : 'border-gray-300 dark:border-gray-600'
                }`}
              />
              {errors.description && (
                <p id="form-description-error" className="mt-1 text-xs text-red-600 dark:text-red-400">{errors.description}</p>
              )}
            </div>

            {/* Tags */}
            <div>
              <label htmlFor="form-tags" className="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-1">
                Tags <span className="text-xs text-gray-400">(comma-separated)</span>
              </label>
              <input
                id="form-tags"
                type="text"
                value={form.tags}
                onChange={set('tags')}
                placeholder="e.g. hook, performance, react"
                className="w-full border border-gray-300 dark:border-gray-600 rounded-md px-3 py-2 text-sm bg-white dark:bg-gray-700 text-gray-900 dark:text-gray-100 focus:outline-none focus:ring-2 focus:ring-purple-500"
              />
            </div>

            {/* Compatibility */}
            <div>
              <label htmlFor="form-compatibility" className="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-1">
                Compatibility <span className="text-xs text-gray-400">(comma-separated)</span>
              </label>
              <input
                id="form-compatibility"
                type="text"
                value={form.compatibility}
                onChange={set('compatibility')}
                placeholder="e.g. react>=16.8, node>=14"
                className="w-full border border-gray-300 dark:border-gray-600 rounded-md px-3 py-2 text-sm bg-white dark:bg-gray-700 text-gray-900 dark:text-gray-100 focus:outline-none focus:ring-2 focus:ring-purple-500"
              />
            </div>

            {/* Rating */}
            <div>
              <p className="text-sm font-medium text-gray-700 dark:text-gray-300 mb-2">Rating</p>
              <div className="flex gap-1">
                {STARS.map((s) => (
                  <button
                    key={s}
                    type="button"
                    onClick={() => setForm((prev) => ({ ...prev, rating: s }))}
                    aria-label={`Rate ${s} out of 5`}
                    aria-pressed={form.rating === s}
                    className={`text-2xl transition-colors focus:outline-none focus:ring-2 focus:ring-purple-500 rounded ${
                      s <= form.rating ? 'text-yellow-400' : 'text-gray-300 dark:text-gray-600 hover:text-yellow-300'
                    }`}
                  >
                    ★
                  </button>
                ))}
              </div>
            </div>

            {apiError && (
              <p className="text-sm text-red-600 dark:text-red-400">{apiError}</p>
            )}
          </form>

          {/* Footer */}
          <div className="px-6 py-4 border-t border-gray-200 dark:border-gray-700 flex gap-3 justify-end">
            <button
              type="button"
              onClick={onClose}
              className="border border-gray-300 dark:border-gray-600 text-gray-700 dark:text-gray-300 text-sm font-medium px-4 py-2 rounded-md hover:bg-gray-50 dark:hover:bg-gray-700 transition-colors"
            >
              Cancel
            </button>
            <button
              type="submit"
              form=""
              onClick={handleSubmit}
              disabled={submitting}
              className="bg-purple-600 hover:bg-purple-700 disabled:opacity-50 text-white text-sm font-medium px-4 py-2 rounded-md transition-colors focus:outline-none focus:ring-2 focus:ring-purple-500 focus:ring-offset-2"
            >
              {submitting ? 'Saving…' : isEdit ? 'Save changes' : 'Add skill'}
            </button>
          </div>
        </div>
      </div>
    </>
  )
}
