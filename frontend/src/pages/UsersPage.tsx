import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { toast } from 'sonner'
import { usersApi, apiErrorMessage } from '../lib/api'
import { useAuth } from '../lib/auth'
import { formatDate, initials } from '../lib/utils'
import { RoleBadge } from '../components/Badge'
import { Card, Select } from '../components/ui'
import { PageSpinner } from '../components/Spinner'
import type { Role } from '../types'

export function UsersPage() {
  const { user: currentUser } = useAuth()
  const queryClient = useQueryClient()

  const { data: users, isLoading } = useQuery({
    queryKey: ['users'],
    queryFn: usersApi.list,
  })

  const mutation = useMutation({
    mutationFn: ({ id, role }: { id: string; role: Role }) => usersApi.updateRole(id, role),
    onSuccess: (_updated, variables) => {
      toast.success(`Role updated to ${variables.role}`)
      queryClient.invalidateQueries({ queryKey: ['users'] })
    },
    onError: (err) => toast.error(apiErrorMessage(err, 'Failed to update role')),
  })

  if (isLoading) return <PageSpinner />

  return (
    <div>
      <div className="mb-8">
        <h1 className="text-2xl font-bold text-navy-950">Users</h1>
        <p className="mt-1 text-sm text-slate-500">Manage team roles and permissions</p>
      </div>

      <Card className="overflow-hidden">
        <table className="w-full text-left text-sm">
          <thead className="border-b border-navy-100 bg-navy-50/50 text-xs uppercase tracking-wide text-slate-500">
            <tr>
              <th className="px-6 py-3 font-medium">User</th>
              <th className="px-6 py-3 font-medium">Joined</th>
              <th className="px-6 py-3 font-medium">Role</th>
            </tr>
          </thead>
          <tbody className="divide-y divide-navy-50">
            {users?.map((u) => (
              <tr key={u.id} className="hover:bg-navy-50/40">
                <td className="px-6 py-4">
                  <div className="flex items-center gap-3">
                    <div className="flex h-8 w-8 shrink-0 items-center justify-center rounded-full bg-navy-100 text-xs font-semibold text-navy-700">
                      {initials(u.name)}
                    </div>
                    <div className="min-w-0">
                      <p className="truncate font-medium text-navy-950">{u.name}</p>
                      <p className="truncate text-xs text-slate-500">{u.email}</p>
                    </div>
                  </div>
                </td>
                <td className="px-6 py-4 text-slate-500">{formatDate(u.createdAt)}</td>
                <td className="px-6 py-4">
                  {u.id === currentUser?.id ? (
                    <RoleBadge role={u.role} />
                  ) : (
                    <Select
                      className="w-32"
                      value={u.role}
                      disabled={mutation.isPending}
                      onChange={(e) =>
                        mutation.mutate({ id: u.id, role: e.target.value as Role })
                      }
                    >
                      <option value="user">User</option>
                      <option value="agent">Agent</option>
                      <option value="admin">Admin</option>
                    </Select>
                  )}
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </Card>
    </div>
  )
}
