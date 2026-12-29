import React from 'react';
import { Tag } from 'antd';
import { colors } from '../theme/tokens';

const tones = {
  active: colors.success,
  running: colors.success,
  approved: colors.success,
  completed: colors.success,
  applied: colors.success,
  pending: colors.warning,
  ready: colors.warning,
  paused: colors.warning,
  disabled: colors.textSecondary,
  draft: colors.textSecondary,
  archived: colors.textSecondary,
  rejected: colors.danger,
  terminated: colors.danger,
  failed: colors.danger,
  conflict: colors.danger,
  published: colors.brand,
  created: colors.brand,
  online: colors.success,
  offline: colors.textSecondary,
};

export default function StatusTag({ value, label, style }) {
  const normalized = String(value || '').toLowerCase();
  return (
    <Tag
      bordered={false}
      style={{
        margin: 0,
        color: tones[normalized] || colors.textSecondary,
        background: `${tones[normalized] || colors.textSecondary}15`,
        ...style,
      }}
    >
      <span style={{ display: 'inline-block', width: 6, height: 6, borderRadius: '50%', background: tones[normalized] || colors.textSecondary, marginRight: 6 }} />
      {label || value || '-'}
    </Tag>
  );
}
