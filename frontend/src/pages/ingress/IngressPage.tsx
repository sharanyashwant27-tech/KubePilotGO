import { ResourceBrowser } from '../../components/ResourceBrowser'

export default function IngressPage() {
  return <ResourceBrowser title="Ingress" kinds={['ingresses']} defaultKind="ingresses" />
}
