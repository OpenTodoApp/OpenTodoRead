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
      <FileButton
        className="ui-btn--secondary ui-btn--sm"
        label={`${choose}: ${label}`}
        accept={accept}
        disabled={disabled}
        multiple={multiple}
        onFiles={onFiles}
      >
        {choose}
      </FileButton>
    </div>
  )
}

/** A button that chooses files. */
export function FileButton({
  className,
  label,
  accept,
  disabled,
  multiple,
  onFiles,
  children,
}: {
  className: string
  /** Its name, when what it shows does not say enough. */
  label?: string
  accept: string
  disabled?: boolean
  multiple?: boolean
  onFiles: (files: File[]) => void
  children: string
}) {
  return (
    <label
      className={`ui-btn ${className} focus-within:ring-2 focus-within:ring-focus ${disabled ? 'opacity-50' : 'cursor-pointer'}`}
    >
      {children}
      <input
        type="file"
        accept={accept}
        aria-label={label ?? children}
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
  )
}
