/** The end of a dialog that takes an address: what a file may bring in its place, and the button to choose it. */
export function FileRow({
  label,
  choose,
  accept,
  disabled,
  multiple,
  onFiles,
}: {
  label: string
  choose: string
  accept: string
  disabled?: boolean
  multiple?: boolean
  onFiles: (files: File[]) => void
}) {
  return (
    <div className="mt-5 flex flex-wrap items-center justify-between gap-x-4 gap-y-2 border-t border-default pt-4">
      <span className="text-body text-default">{label}</span>
      <label
        className={`ui-btn ui-btn--secondary ui-btn--sm focus-within:ring-2 focus-within:ring-focus ${disabled ? 'opacity-50' : 'cursor-pointer'}`}
      >
        {choose}
        <input
          type="file"
          accept={accept}
          aria-label={`${choose}: ${label}`}
          className="sr-only"
          disabled={disabled}
          multiple={multiple}
          onChange={(e) => {
            const files = [...(e.target.files ?? [])]
            if (files.length > 0) onFiles(files)
            e.target.value = '' // so that the same one can be chosen again
          }}
        />
      </label>
    </div>
  )
}
