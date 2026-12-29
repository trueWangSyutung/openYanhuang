import React from 'react';
import { Card, Typography } from 'antd';
import { colors, spacing, shadows } from '../theme/tokens';

const { Text } = Typography;

export default function MetricCard({ title, value, suffix, trend, icon, tone = 'default', loading }) {
  const valueColor = {
    default: colors.textPrimary,
    success: colors.success,
    warning: colors.warning,
    danger: colors.danger,
    brand: colors.brand,
  }[tone] || colors.textPrimary;

  return (
    <Card
      loading={loading}
      style={{ boxShadow: shadows.card, height: '100%' }}
      styles={{ body: { padding: spacing.md } }}
    >
      <div style={{ display: 'flex', justifyContent: 'space-between', gap: spacing.sm }}>
        <div>
          <Text type="secondary" style={{ fontSize: 13 }}>{title}</Text>
          <div style={{ color: valueColor, fontSize: 30, lineHeight: 1.25, fontWeight: 600, marginTop: 4 }}>
            {value}
            {suffix && <span style={{ fontSize: 14, marginLeft: 4, color: colors.textSecondary }}>{suffix}</span>}
          </div>
          {trend && <Text style={{ color: colors.textSecondary, fontSize: 13 }}>{trend}</Text>}
        </div>
        {icon && <div style={{ color: valueColor, fontSize: 22, opacity: .85 }}>{icon}</div>}
      </div>
    </Card>
  );
}
