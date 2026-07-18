import { ResourceBrowser } from '../../components/ResourceBrowser'

const KINDS = [
  'pods',
  'deployments',
  'statefulsets',
  'daemonsets',
  'jobs',
  'cronjobs',
  'configmaps',
  'secrets',
  'services',
  'ingresses',
  'persistentvolumeclaims',
  'persistentvolumes',
  'storageclasses',
  'namespaces',
  'networkpolicies',
]

export default function ResourcesPage() {
  return <ResourceBrowser title="Resource Explorer" kinds={KINDS} defaultKind="pods" allowKindSelect />
}
