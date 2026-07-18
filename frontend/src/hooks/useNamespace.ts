import { useEffect, useState } from 'react'
import { useSearchParams } from 'react-router-dom'

/** Reads `namespace` or `ns` from the URL when present, otherwise uses `initial`. */
export function useNamespace(initial = 'default') {
  const [params] = useSearchParams()
  const fromQuery = params.get('namespace') || params.get('ns')
  const [namespace, setNamespace] = useState(fromQuery || initial)

  useEffect(() => {
    const next = params.get('namespace') || params.get('ns')
    if (next) setNamespace(next)
  }, [params])

  return { namespace, setNamespace }
}
