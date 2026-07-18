import { ResourceBrowser } from '../../components/ResourceBrowser'

export default function NamespacesPage() {
  return <ResourceBrowser title="Namespaces" kinds={['namespaces']} defaultKind="namespaces" showNamespace={false} />
}
