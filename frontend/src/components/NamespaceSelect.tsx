import { FormControl, InputLabel, MenuItem, Select } from '@mui/material'
import { useQuery } from '@tanstack/react-query'
import { fetchNamespaces } from '../api/cluster'

type Props = {
  value: string
  onChange: (ns: string) => void
  /** When true, includes an "All namespaces" option with value "all". */
  includeAll?: boolean
}

export function NamespaceSelect({ value, onChange, includeAll = false }: Props) {
  const { data } = useQuery({
    queryKey: ['namespaces'],
    queryFn: fetchNamespaces,
  })

  const namespaces = data ?? [{ name: 'default' }]

  return (
    <FormControl size="small" sx={{ minWidth: 200 }}>
      <InputLabel>Namespace</InputLabel>
      <Select label="Namespace" value={value} onChange={(e) => onChange(e.target.value)}>
        {includeAll && (
          <MenuItem value="all">
            All namespaces
          </MenuItem>
        )}
        {namespaces.map((ns) => (
          <MenuItem key={ns.name} value={ns.name}>
            {ns.name}
          </MenuItem>
        ))}
      </Select>
    </FormControl>
  )
}
