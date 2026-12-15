// The signed-in user, as reported by GET /api/auth/me. Permissions drive what
// the interface offers, but the server is the one that decides: a hidden button
// is a convenience, never a security boundary.

export const session = $state({ user: null, ready: false })

export function can(permiso) {
  return session.user?.permisos?.includes(permiso) ?? false
}

export function canAny(...permisos) {
  return permisos.some((p) => can(p))
}
