export default function ResultsView({ tags }) {
  if (tags.length === 0) {
    return <p>No encontramos etiquetas para esta imagen. Prueba con otra.</p>
  }

  return (
    <div className="results">
      <h2>Etiquetas encontradas</h2>
      <ul>
        {tags.map(({ label, confidence }) => {
          const percentage = `${Math.round(confidence * 100)}%`
          return (
            <li key={label}>
              <span lang="en">{label}</span>
              <span>{percentage}</span>
              <div className="bar" style={{ '--confidence': percentage }} />
            </li>
          )
        })}
      </ul>
    </div>
  )
}
