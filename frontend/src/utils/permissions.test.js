import { hasPermission } from './permissions';

describe('hasPermission', () => {
  const developer = {
    roles: [
      {
        code: 'developer',
        permissions: [{ resource: 'config_item', action: 'read' }],
      },
    ],
  };

  test('grants exact resource/action permission', () => {
    expect(hasPermission(developer, 'config_item', 'read')).toBe(true);
  });

  test('denies wrong action or resource', () => {
    expect(hasPermission(developer, 'config_item', 'delete')).toBe(false);
    expect(hasPermission(developer, 'project', 'read')).toBe(false);
  });

  test('denies missing user', () => {
    expect(hasPermission(null, 'config_item', 'read')).toBe(false);
    expect(hasPermission({}, 'config_item', 'read')).toBe(false);
  });

  test('super_admin bypasses permission lists', () => {
    expect(hasPermission({ roles: [{ code: 'super_admin' }] }, 'user', 'manage')).toBe(true);
  });

  test('wildcard resource matches any action', () => {
    const admin = { roles: [{ code: 'admin', permissions: [{ resource: '*', action: '*' }] }] };
    expect(hasPermission(admin, 'experiment', 'update')).toBe(true);
  });
});
