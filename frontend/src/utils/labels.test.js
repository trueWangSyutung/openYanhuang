import {
  DEVICE_STATUS_COLORS,
  DEVICE_STATUS_LABELS,
  ENV_LABELS,
  VALUE_TYPE_LABELS,
  getErrorMessage,
} from './labels';

describe('getErrorMessage', () => {
  test('prefers backend error field', () => {
    expect(getErrorMessage({ response: { data: { error: 'permission denied' } } }, 'fallback')).toBe(
      'permission denied'
    );
  });

  test('falls back to error message', () => {
    expect(getErrorMessage(new Error('network down'), 'fallback')).toBe('network down');
  });

  test('falls back to provided fallback when error is empty', () => {
    expect(getErrorMessage(null, '请求失败')).toBe('请求失败');
    expect(getErrorMessage({}, '请求失败')).toBe('请求失败');
  });
});

describe('label mappings', () => {
  test('maps known environments and value types', () => {
    expect(ENV_LABELS.production).toBe('生产环境');
    expect(ENV_LABELS.dev).toBe('开发环境');
    expect(VALUE_TYPE_LABELS.boolean).toBe('布尔型');
    expect(DEVICE_STATUS_LABELS.registered).toBe('已注册');
    expect(DEVICE_STATUS_COLORS.disabled).toBe('red');
  });
});
