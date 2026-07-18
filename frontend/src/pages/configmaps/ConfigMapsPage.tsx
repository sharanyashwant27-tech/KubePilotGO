import { ResourceBrowser } from '../../components/ResourceBrowser'

export default function ConfigMapsPage() {
  return <ResourceBrowser title="ConfigMaps" kinds={['configmaps']} defaultKind="configmaps" />
}
