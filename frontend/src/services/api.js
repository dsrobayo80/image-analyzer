const API_URL = import.meta.env.VITE_API_URL ?? 'http://localhost:8080'

// Returns the tags of an image or throws an Error with a message for the user.
export async function analyzeImage(file) {
  const body = new FormData()
  body.append('image', file)

  let response
  try {
    response = await fetch(`${API_URL}/api/analyze`, { method: 'POST', body })
  } catch {
    throw new Error('No pudimos conectar con el servidor. Inténtalo de nuevo en unos minutos.')
  }

  // A proxy or a wrong URL can answer with something that is not JSON.
  const data = await response.json().catch(() => ({}))
  if (!response.ok) {
    throw new Error(data.error ?? 'Ocurrió un error inesperado. Inténtalo de nuevo.')
  }
  return data.tags
}
