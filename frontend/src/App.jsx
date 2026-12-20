import { useState } from 'react'
import ErrorMessage from './components/ErrorMessage.jsx'
import ImageUploader, { IMAGE_INPUT_ID } from './components/ImageUploader.jsx'
import Loader from './components/Loader.jsx'
import ResultsView from './components/ResultsView.jsx'
import { analyzeImage } from './services/api.js'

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
  const [analyzing, setAnalyzing] = useState(false)
  const [tags, setTags] = useState(null)
  const [error, setError] = useState('')

  function handleSelect(file) {
    if (image) URL.revokeObjectURL(image.previewUrl)

    const problem = findProblem(file)
    setError(problem)
    setTags(null)
    setImage(problem ? null : { file, previewUrl: URL.createObjectURL(file) })
  }

  async function handleAnalyze() {
    if (analyzing) return

    setAnalyzing(true)
    setError('')
    setTags(null)
    try {
      setTags(await analyzeImage(image.file))
    } catch (problem) {
      setError(problem.message)
    } finally {
      setAnalyzing(false)
    }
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
        maxSizeMB={MAX_SIZE_MB}
        analyzing={analyzing}
        onSelect={handleSelect}
      />

      <section>
        <div className="actions">
          {/* Not disabled while analyzing: that would drop the keyboard focus. */}
          <button
            className="button"
            disabled={!image}
            aria-disabled={analyzing}
            onClick={handleAnalyze}
          >
            Analizar
          </button>
          {image && !analyzing && (
            <label htmlFor={IMAGE_INPUT_ID} className="button secondary">
              Cambiar imagen
            </label>
          )}
        </div>
        {error && <ErrorMessage message={error} />}
        {/* Always present, so screen readers announce what appears inside. */}
        <div aria-live="polite">
          {analyzing && <Loader />}
          {tags && <ResultsView tags={tags} />}
        </div>
      </section>
    </main>
  )
}
