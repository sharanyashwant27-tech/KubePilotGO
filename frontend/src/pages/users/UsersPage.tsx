import {
  Alert,
  Box,
  Button,
  Checkbox,
  Dialog,
  DialogActions,
  DialogContent,
  DialogTitle,
  FormControlLabel,
  FormGroup,
  MenuItem,
  Paper,
  Stack,
  Tab,
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableRow,
  Tabs,
  TextField,
  Typography,
} from '@mui/material'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { useMemo, useState } from 'react'
import {
  addGroupMember,
  createGroup,
  deleteGroup,
  listGroupMembers,
  listGroups,
  removeGroupMember,
  type Group,
} from '../../api/groups'
import { listAuditLogs } from '../../api/preferences'
import { createUser, deleteUser, listPermissions, listUsers, updateUser, type AppUser } from '../../api/users'
import { useAuth } from '../../hooks/useAuth'

function parsePermissions(raw: string | undefined): string[] {
  try {
    const parsed = JSON.parse(raw || '[]')
    return Array.isArray(parsed) ? parsed : []
  } catch {
    return []
  }
}

export default function UsersPage() {
  const { user } = useAuth()
  const [tab, setTab] = useState(0)
  const [open, setOpen] = useState(false)
  const [editUser, setEditUser] = useState<AppUser | null>(null)
  const [username, setUsername] = useState('')
  const [password, setPassword] = useState('')
  const [role, setRole] = useState('viewer')
  const [selectedPerms, setSelectedPerms] = useState<string[]>([])
  const [groupOpen, setGroupOpen] = useState(false)
  const [membersGroup, setMembersGroup] = useState<Group | null>(null)
  const [groupName, setGroupName] = useState('')
  const [groupDescription, setGroupDescription] = useState('')
  const [groupPerms, setGroupPerms] = useState<string[]>([])
  const [addMemberUserId, setAddMemberUserId] = useState<number | ''>('')
  const qc = useQueryClient()

  const users = useQuery({
    queryKey: ['users'],
    queryFn: listUsers,
    retry: false,
    enabled: tab === 0 || tab === 2,
  })
  const permissions = useQuery({ queryKey: ['rbac-permissions'], queryFn: listPermissions, retry: false })
  const audit = useQuery({
    queryKey: ['audit-logs'],
    queryFn: () => listAuditLogs(100),
    retry: false,
    enabled: tab === 1,
  })
  const groups = useQuery({
    queryKey: ['groups'],
    queryFn: listGroups,
    retry: false,
    enabled: tab === 2,
  })
  const groupMembers = useQuery({
    queryKey: ['group-members', membersGroup?.id],
    queryFn: () => listGroupMembers(membersGroup!.id),
    retry: false,
    enabled: !!membersGroup,
  })

  const createMut = useMutation({
    mutationFn: () => createUser({ username, password, role, permissions: selectedPerms }),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ['users'] })
      setOpen(false)
      resetForm()
    },
  })
  const updateMut = useMutation({
    mutationFn: () =>
      updateUser(editUser!.id, {
        role,
        permissions: selectedPerms,
        password: password || undefined,
      }),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ['users'] })
      setEditUser(null)
      resetForm()
    },
  })
  const deleteMut = useMutation({
    mutationFn: deleteUser,
    onSuccess: () => qc.invalidateQueries({ queryKey: ['users'] }),
  })
  const createGroupMut = useMutation({
    mutationFn: () =>
      createGroup({
        name: groupName,
        description: groupDescription || undefined,
        permissions: groupPerms,
      }),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ['groups'] })
      setGroupOpen(false)
      resetGroupForm()
    },
  })
  const deleteGroupMut = useMutation({
    mutationFn: deleteGroup,
    onSuccess: () => qc.invalidateQueries({ queryKey: ['groups'] }),
  })
  const addMemberMut = useMutation({
    mutationFn: () => addGroupMember(membersGroup!.id, addMemberUserId as number),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ['group-members', membersGroup?.id] })
      setAddMemberUserId('')
    },
  })
  const removeMemberMut = useMutation({
    mutationFn: (userId: number) => removeGroupMember(membersGroup!.id, userId),
    onSuccess: () => qc.invalidateQueries({ queryKey: ['group-members', membersGroup?.id] }),
  })

  const userById = useMemo(() => {
    const map = new Map<number, AppUser>()
    for (const u of users.data ?? []) {
      map.set(u.id, u)
    }
    return map
  }, [users.data])

  const existingMemberIds = useMemo(
    () => new Set((groupMembers.data ?? []).map((m) => m.userId)),
    [groupMembers.data],
  )

  const availableUsers = useMemo(
    () => (users.data ?? []).filter((u) => !existingMemberIds.has(u.id)),
    [users.data, existingMemberIds],
  )

  const resetForm = () => {
    setUsername('')
    setPassword('')
    setRole('viewer')
    setSelectedPerms([])
  }

  const resetGroupForm = () => {
    setGroupName('')
    setGroupDescription('')
    setGroupPerms([])
  }

  const openCreate = () => {
    resetForm()
    setOpen(true)
  }

  const openEdit = (u: AppUser) => {
    setEditUser(u)
    setUsername(u.username)
    setPassword('')
    setRole(u.role)
    setSelectedPerms(parsePermissions(u.permissions))
  }

  const openCreateGroup = () => {
    resetGroupForm()
    setGroupOpen(true)
  }

  const openMembers = (g: Group) => {
    setMembersGroup(g)
    setAddMemberUserId('')
  }

  const closeMembers = () => {
    setMembersGroup(null)
    setAddMemberUserId('')
  }

  const forbidden = useMemo(
    () => users.isError || audit.isError || groups.isError,
    [users.isError, audit.isError, groups.isError],
  )

  if (user?.role !== 'admin') {
    return (
      <Paper sx={{ p: 3 }}>
        <Typography variant="h5" sx={{ mb: 1 }}>
          Users & RBAC
        </Typography>
        <Alert severity="warning">
          Admin role required to manage users, groups, permissions, and audit logs.
        </Alert>
      </Paper>
    )
  }

  return (
    <Paper sx={{ p: 3 }}>
      <Stack direction="row" sx={{ justifyContent: 'space-between', alignItems: 'center', mb: 2 }}>
        <Typography variant="h5">Users & RBAC</Typography>
        {tab === 0 ? (
          <Button variant="contained" onClick={openCreate}>
            Add user
          </Button>
        ) : null}
        {tab === 2 ? (
          <Button variant="contained" onClick={openCreateGroup}>
            Add group
          </Button>
        ) : null}
      </Stack>
      <Tabs value={tab} onChange={(_, v) => setTab(v)} sx={{ mb: 2 }}>
        <Tab label="Users" />
        <Tab label="Audit log" />
        <Tab label="Groups" />
      </Tabs>

      {forbidden && (
        <Alert severity="warning" sx={{ mb: 2 }}>
          Unable to load admin data (permission denied or API error).
        </Alert>
      )}

      {tab === 0 && (
        <Table size="small">
          <TableHead>
            <TableRow>
              <TableCell>Username</TableCell>
              <TableCell>Role</TableCell>
              <TableCell>Permissions</TableCell>
              <TableCell />
            </TableRow>
          </TableHead>
          <TableBody>
            {(users.data ?? []).map((u) => (
              <TableRow key={u.id}>
                <TableCell>{u.username}</TableCell>
                <TableCell>{u.role}</TableCell>
                <TableCell>
                  {parsePermissions(u.permissions).join(', ') || (u.role === 'admin' ? '*' : '—')}
                </TableCell>
                <TableCell>
                  <Button size="small" onClick={() => openEdit(u)}>
                    Edit
                  </Button>
                  <Button
                    size="small"
                    color="error"
                    disabled={u.username === 'admin'}
                    onClick={() => deleteMut.mutate(u.id)}
                  >
                    Delete
                  </Button>
                </TableCell>
              </TableRow>
            ))}
          </TableBody>
        </Table>
      )}

      {tab === 1 && (
        <Table size="small">
          <TableHead>
            <TableRow>
              <TableCell>When</TableCell>
              <TableCell>User</TableCell>
              <TableCell>Action</TableCell>
              <TableCell>Resource</TableCell>
              <TableCell>Details</TableCell>
            </TableRow>
          </TableHead>
          <TableBody>
            {(audit.data ?? []).map((row) => (
              <TableRow key={row.id}>
                <TableCell>{new Date(row.createdAt).toLocaleString()}</TableCell>
                <TableCell>{row.userId ?? '—'}</TableCell>
                <TableCell>{row.action}</TableCell>
                <TableCell>{row.resource || '—'}</TableCell>
                <TableCell>{row.details || '—'}</TableCell>
              </TableRow>
            ))}
            {(audit.data ?? []).length === 0 && (
              <TableRow>
                <TableCell colSpan={5}>No audit events yet.</TableCell>
              </TableRow>
            )}
          </TableBody>
        </Table>
      )}

      {tab === 2 && (
        <Table size="small">
          <TableHead>
            <TableRow>
              <TableCell>Name</TableCell>
              <TableCell>Description</TableCell>
              <TableCell>Permissions</TableCell>
              <TableCell />
            </TableRow>
          </TableHead>
          <TableBody>
            {(groups.data ?? []).map((g) => (
              <TableRow key={g.id}>
                <TableCell>{g.name}</TableCell>
                <TableCell>{g.description || '—'}</TableCell>
                <TableCell>{parsePermissions(g.permissions).join(', ') || '—'}</TableCell>
                <TableCell>
                  <Button size="small" onClick={() => openMembers(g)}>
                    Members
                  </Button>
                  <Button
                    size="small"
                    color="error"
                    disabled={deleteGroupMut.isPending}
                    onClick={() => deleteGroupMut.mutate(g.id)}
                  >
                    Delete
                  </Button>
                </TableCell>
              </TableRow>
            ))}
            {(groups.data ?? []).length === 0 && (
              <TableRow>
                <TableCell colSpan={4}>No groups yet.</TableCell>
              </TableRow>
            )}
          </TableBody>
        </Table>
      )}

      <Dialog
        open={open || !!editUser}
        onClose={() => {
          setOpen(false)
          setEditUser(null)
        }}
        fullWidth
        maxWidth="sm"
      >
        <DialogTitle>{editUser ? `Edit ${editUser.username}` : 'Create user'}</DialogTitle>
        <DialogContent>
          <Box sx={{ display: 'grid', gap: 2, mt: 1 }}>
            {!editUser && (
              <TextField label="Username" value={username} onChange={(e) => setUsername(e.target.value)} />
            )}
            <TextField
              label={editUser ? 'New password (optional)' : 'Password'}
              type="password"
              value={password}
              onChange={(e) => setPassword(e.target.value)}
            />
            <TextField select label="Role" value={role} onChange={(e) => setRole(e.target.value)}>
              {['admin', 'operator', 'viewer'].map((r) => (
                <MenuItem key={r} value={r}>
                  {r}
                </MenuItem>
              ))}
            </TextField>
            <Typography variant="subtitle2">Permissions</Typography>
            <FormGroup>
              {(permissions.data ?? []).map((perm) => (
                <FormControlLabel
                  key={perm}
                  control={
                    <Checkbox
                      checked={selectedPerms.includes(perm)}
                      onChange={(e) =>
                        setSelectedPerms((prev) =>
                          e.target.checked ? [...prev, perm] : prev.filter((p) => p !== perm),
                        )
                      }
                    />
                  }
                  label={perm}
                />
              ))}
            </FormGroup>
          </Box>
        </DialogContent>
        <DialogActions>
          <Button
            onClick={() => {
              setOpen(false)
              setEditUser(null)
            }}
          >
            Cancel
          </Button>
          <Button
            variant="contained"
            onClick={() => (editUser ? updateMut.mutate() : createMut.mutate())}
            disabled={createMut.isPending || updateMut.isPending}
          >
            Save
          </Button>
        </DialogActions>
      </Dialog>

      <Dialog open={groupOpen} onClose={() => setGroupOpen(false)} fullWidth maxWidth="sm">
        <DialogTitle>Create group</DialogTitle>
        <DialogContent>
          <Box sx={{ display: 'grid', gap: 2, mt: 1 }}>
            <TextField label="Name" value={groupName} onChange={(e) => setGroupName(e.target.value)} />
            <TextField
              label="Description"
              value={groupDescription}
              onChange={(e) => setGroupDescription(e.target.value)}
            />
            <Typography variant="subtitle2">Permissions</Typography>
            <FormGroup>
              {(permissions.data ?? []).map((perm) => (
                <FormControlLabel
                  key={perm}
                  control={
                    <Checkbox
                      checked={groupPerms.includes(perm)}
                      onChange={(e) =>
                        setGroupPerms((prev) =>
                          e.target.checked ? [...prev, perm] : prev.filter((p) => p !== perm),
                        )
                      }
                    />
                  }
                  label={perm}
                />
              ))}
            </FormGroup>
          </Box>
        </DialogContent>
        <DialogActions>
          <Button onClick={() => setGroupOpen(false)}>Cancel</Button>
          <Button
            variant="contained"
            onClick={() => createGroupMut.mutate()}
            disabled={!groupName.trim() || createGroupMut.isPending}
          >
            Save
          </Button>
        </DialogActions>
      </Dialog>

      <Dialog open={!!membersGroup} onClose={closeMembers} fullWidth maxWidth="sm">
        <DialogTitle>{membersGroup ? `Members — ${membersGroup.name}` : 'Members'}</DialogTitle>
        <DialogContent>
          <Stack sx={{ gap: 2, mt: 1 }}>
            <Table size="small">
              <TableHead>
                <TableRow>
                  <TableCell>Username</TableCell>
                  <TableCell />
                </TableRow>
              </TableHead>
              <TableBody>
                {(groupMembers.data ?? []).map((m) => (
                  <TableRow key={m.id}>
                    <TableCell>{userById.get(m.userId)?.username ?? `User #${m.userId}`}</TableCell>
                    <TableCell>
                      <Button
                        size="small"
                        color="error"
                        disabled={removeMemberMut.isPending}
                        onClick={() => removeMemberMut.mutate(m.userId)}
                      >
                        Remove
                      </Button>
                    </TableCell>
                  </TableRow>
                ))}
                {(groupMembers.data ?? []).length === 0 && (
                  <TableRow>
                    <TableCell colSpan={2}>No members yet.</TableCell>
                  </TableRow>
                )}
              </TableBody>
            </Table>
            <Stack direction="row" sx={{ gap: 1, alignItems: 'center' }}>
              <TextField
                select
                label="Add member"
                value={addMemberUserId}
                onChange={(e) => setAddMemberUserId(Number(e.target.value))}
                sx={{ flexGrow: 1 }}
              >
                {availableUsers.map((u) => (
                  <MenuItem key={u.id} value={u.id}>
                    {u.username}
                  </MenuItem>
                ))}
              </TextField>
              <Button
                variant="contained"
                disabled={addMemberUserId === '' || addMemberMut.isPending || availableUsers.length === 0}
                onClick={() => addMemberMut.mutate()}
              >
                Add
              </Button>
            </Stack>
          </Stack>
        </DialogContent>
        <DialogActions>
          <Button onClick={closeMembers}>Close</Button>
        </DialogActions>
      </Dialog>
    </Paper>
  )
}
