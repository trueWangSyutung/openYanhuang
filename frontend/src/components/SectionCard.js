import React from 'react';
import { Card } from 'antd';
import { spacing, shadows } from '../theme/tokens';

export default function SectionCard({ title, description, extra, children, bodyStyle, ...rest }) {
  return (
    <Card
      title={title}
      extra={extra}
      style={{ boxShadow: shadows.card, height: '100%' }}
      styles={{ body: { padding: spacing.md, ...bodyStyle } }}
      {...rest}
    >
      {description && <div style={{ color: '#667085', marginBottom: 12 }}>{description}</div>}
      {children}
    </Card>
  );
}
