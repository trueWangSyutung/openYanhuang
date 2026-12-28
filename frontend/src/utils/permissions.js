export function hasPermission(user, resource, action) {
  if (!user) {
    return false;
  }
  return (user.roles || []).some((role) => {
    if (role.code === 'super_admin') {
      return true;
    }
    return (role.permissions || []).some(
      (p) => p.resource === '*' || (p.resource === resource && p.action === action)
    );
  });
}
