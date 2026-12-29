import React from 'react';
import { Card, Space } from 'antd';
import { colors, spacing } from '../theme/tokens';

export default function FilterBar({ children, actions }) {
  return (
    <Card
      style={{ marginBottom: spacing.md, border: `1px solid ${colors.border}`, boxShadow: 'none' }}
      styles={{ body: { padding: '14px 16px' } }}
    >
      <div style={{ display: 'flex', alignItems: 'flex-end', justifyContent: 'space-between', gap: spacing.md, flexWrap: 'wrap' }}>
        <Space wrap size={12} style={{ alignItems: 'flex-end' }}>{children}</Space>
        {actions && <Space wrap>{actions}</Space>}
      </div>
    </Card>
  );
}
