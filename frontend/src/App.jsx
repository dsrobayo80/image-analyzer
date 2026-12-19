import { useState } from 'react'
import ErrorMessage from './components/ErrorMessage.jsx'
import ImageUploader, { IMAGE_INPUT_ID } from './components/ImageUploader.jsx'

const ACCEPTED_TYPES = ['image/jpeg', 'image/png', 'image/webp']
const MAX_SIZE_MB = 5

// Quick feedback for the user. The backend does the real validation.
function findProblem(file) {
  if (!ACCEPTED_TYPES.includes(file.type)) {
    return 'Formato no soportado. Usa JPEG, PNG o WEBP.'
  }
  if (file.size > MAX_SIZE_MB * 1024 * 1024) {
    return `La imagen supera el tamaño máximo de ${MAX_SIZE_MB} MB.`
  }
  return ''
}

export default function App() {
  const [image, setImage] = useState(null)
  const [error, setError] = useState('')

  function handleSelect(file) {
    if (image) URL.revokeObjectURL(image.previewUrl)

    const problem = findProblem(file)
    setError(problem)
    setImage(problem ? null : { file, previewUrl: URL.createObjectURL(file) })
  }

  return (
    <main>
      <header>
        <h1>¿Qué hay en tu imagen?</h1>
        <p>Sube una foto y la IA te dirá qué reconoce en ella.</p>
      </header>

      <ImageUploader
        previewUrl={image?.previewUrl}
        acceptedTypes={ACCEPTED_TYPES}
        onSelect={handleSelect}
      />

      <section>
        {image && (
          <label htmlFor={IMAGE_INPUT_ID} className="button secondary">
            Cambiar imagen
          </label>
        )}
        {error && <ErrorMessage message={error} />}
      </section>
    </main>
  )
}
