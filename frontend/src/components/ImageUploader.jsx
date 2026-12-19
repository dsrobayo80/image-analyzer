export const IMAGE_INPUT_ID = 'image-input'

export default function ImageUploader({ previewUrl, acceptedTypes, maxSizeMB, analyzing, onSelect }) {
  function handleChange(event) {
    const file = event.target.files[0]
    // Without this, choosing the same file twice does not trigger a change.
    event.target.value = ''
    if (file) onSelect(file)
  }

  return (
    <div className="uploader">
      <input
        id={IMAGE_INPUT_ID}
        className="visually-hidden"
        type="file"
        accept={acceptedTypes.join(',')}
        disabled={analyzing}
        onChange={handleChange}
      />
      <label htmlFor={IMAGE_INPUT_ID} className="photo">
        {previewUrl ? (
          <img src={previewUrl} alt="Vista previa de la imagen elegida" />
        ) : (
          <span>
            <strong>Elige una imagen</strong>
            JPEG, PNG o WEBP, hasta {maxSizeMB} MB
          </span>
        )}
        {analyzing && <div className="scan" />}
      </label>
    </div>
  )
}
